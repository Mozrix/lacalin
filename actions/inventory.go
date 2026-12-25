// Package actions holds multi-step domain operations shared by handlers, jobs,
// and commands.
package actions

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

// RecordMovement appends a row to the stock ledger.
func RecordMovement(ctx context.Context, tenantID, materialID uuid.UUID, refType models.MovementType, refID uuid.UUID, delta, balance numeric.Decimal, note *string) error {
	movement := models.StockMovement{
		TenantID:      tenantID,
		RawMaterialID: materialID,
		ReferenceType: refType,
		ReferenceID:   refID,
		DeltaQty:      delta,
		BalanceAfter:  balance,
		Note:          note,
	}

	return model.Create(ctx, &movement)
}

// Restock locks a material row, adds purchased quantity, and records the movement.
func Restock(ctx context.Context, tenantID, materialID uuid.UUID, quantity numeric.Decimal, note *string) (models.RawMaterial, error) {
	return adjust(ctx, tenantID, materialID, models.MovementRestock, materialID, func(current numeric.Decimal) numeric.Decimal {
		return current.Add(quantity)
	}, note)
}

// Opname sets a material's stock to the counted physical quantity and records the
// signed difference as an OPNAME movement.
func Opname(ctx context.Context, tenantID, materialID uuid.UUID, actual numeric.Decimal, note *string) (models.RawMaterial, error) {
	return adjust(ctx, tenantID, materialID, models.MovementOpname, materialID, func(numeric.Decimal) numeric.Decimal {
		return actual
	}, note)
}

// MaterialInput is the validated warehouse form of a new raw material, mapped to
// the products whose recipes use it.
type MaterialInput struct {
	Name          string
	SKU           string
	Category      string
	BaseUnit      models.BaseUnit
	CurrentStock  numeric.Decimal
	MinStockAlert numeric.Decimal
	Recipes       []MaterialRecipe
}

// MaterialRecipe maps one takaran of a material to many products at once.
type MaterialRecipe struct {
	ProductIDs       []uuid.UUID
	QuantityRequired numeric.Decimal
}

// MaterialUpdate carries only the material fields the caller sent.
type MaterialUpdate struct {
	Name          *string
	SKU           *string
	Category      *string
	MinStockAlert *numeric.Decimal
}

// CreateMaterial adds a raw material, maps its recipes, and records the opening
// stock as a RESTOCK movement in one transaction.
func CreateMaterial(ctx context.Context, tenantID uuid.UUID, input MaterialInput) (models.RawMaterial, error) {
	var material models.RawMaterial

	err := db.Transaction(ctx, func(ctx context.Context) error {
		sku := strings.TrimSpace(input.SKU)
		if sku == "" {
			generated, err := nextMaterialSKU(ctx, tenantID)
			if err != nil {
				return err
			}
			sku = generated
		}

		category := strings.TrimSpace(input.Category)
		if category == "" {
			category = "Umum"
		}

		material = models.RawMaterial{
			TenantID:      tenantID,
			Name:          input.Name,
			SKU:           &sku,
			Category:      category,
			BaseUnit:      input.BaseUnit,
			CurrentStock:  input.CurrentStock,
			MinStockAlert: input.MinStockAlert,
		}
		if err := model.Create(ctx, &material); err != nil {
			return err
		}

		for _, group := range input.Recipes {
			for _, productID := range group.ProductIDs {
				if _, err := db.Exec(ctx,
					"insert into product_recipes (product_id, raw_material_id, quantity_required) values (?, ?, ?)",
					productID, material.ID, group.QuantityRequired,
				); err != nil {
					return err
				}
			}
		}

		if input.CurrentStock.Sign() > 0 {
			note := "Stok awal"
			if err := RecordMovement(ctx, tenantID, material.ID, models.MovementRestock, material.ID, input.CurrentStock, input.CurrentStock, &note); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return models.RawMaterial{}, fmt.Errorf("create material: %w", err)
	}

	return material, nil
}

// UpdateMaterial edits a raw material's name and minimum stock alert.
func UpdateMaterial(ctx context.Context, material *models.RawMaterial, update MaterialUpdate) error {
	values := db.Values{}
	if update.Name != nil {
		values["name"] = *update.Name
	}
	if update.SKU != nil {
		values["sku"] = optionalText(*update.SKU)
	}
	if update.Category != nil {
		values["category"] = *update.Category
	}
	if update.MinStockAlert != nil {
		values["min_stock_alert"] = *update.MinStockAlert
	}
	if len(values) == 0 {
		return nil
	}

	if err := model.Update(ctx, material, values); err != nil {
		return fmt.Errorf("update material: %w", err)
	}

	return nil
}

func adjust(
	ctx context.Context,
	tenantID, materialID uuid.UUID,
	refType models.MovementType,
	refID uuid.UUID,
	apply func(current numeric.Decimal) numeric.Decimal,
	note *string,
) (models.RawMaterial, error) {
	var material models.RawMaterial

	err := db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := db.SelectOne[models.RawMaterial](ctx,
			"select * from raw_materials where id = ? and tenant_id = ? for update",
			materialID, tenantID,
		)
		if err != nil {
			return err
		}

		next := apply(locked.CurrentStock)
		if next.Sign() < 0 {
			return InsufficientMaterialStockError{Name: locked.Name}
		}
		delta := next.Sub(locked.CurrentStock)

		if _, err := db.Exec(ctx,
			"update raw_materials set current_stock = ?, updated_at = ? where id = ?",
			next, date.Now(ctx), materialID,
		); err != nil {
			return err
		}

		if err := RecordMovement(ctx, tenantID, materialID, refType, refID, delta, next, note); err != nil {
			return err
		}

		locked.CurrentStock = next
		material = locked

		return nil
	})

	return material, err
}

// AdjustmentKind is the cashier's physical stock correction type.
type AdjustmentKind string

const (
	AdjustmentIn     AdjustmentKind = "IN"
	AdjustmentDamage AdjustmentKind = "DAMAGE"
	AdjustmentOpname AdjustmentKind = "OPNAME"
)

// InsufficientMaterialStockError reports a damage entry that exceeds the stock on
// hand, so a spill never pushes a material below zero.
type InsufficientMaterialStockError struct {
	Name string
}

func (e InsufficientMaterialStockError) Error() string {
	return "Stok " + e.Name + " tidak cukup untuk dicatat sebagai rusak."
}

func (InsufficientMaterialStockError) StatusCode() int {
	return http.StatusUnprocessableEntity
}

// AdjustStock applies the cashier's physical stock correction: barang masuk adds,
// rusak / tumpah subtracts, and koreksi opname sets the counted quantity. Each
// write locks the material row and appends to the stock ledger.
func AdjustStock(ctx context.Context, tenantID, materialID uuid.UUID, kind AdjustmentKind, quantity numeric.Decimal, note string) (models.RawMaterial, error) {
	notePtr := &note
	refID := materialID

	switch kind {
	case AdjustmentIn:
		return adjust(ctx, tenantID, materialID, models.MovementRestock, refID, func(current numeric.Decimal) numeric.Decimal {
			return current.Add(quantity)
		}, notePtr)
	case AdjustmentDamage:
		return adjust(ctx, tenantID, materialID, models.MovementDamage, refID, func(current numeric.Decimal) numeric.Decimal {
			return current.Sub(quantity)
		}, notePtr)
	case AdjustmentOpname:
		return adjust(ctx, tenantID, materialID, models.MovementOpname, refID, func(numeric.Decimal) numeric.Decimal {
			return quantity
		}, notePtr)
	default:
		return models.RawMaterial{}, fmt.Errorf("adjust stock: unknown kind %q", kind)
	}
}

// RestockRequestInput is the cashier's restock request for one material.
type RestockRequestInput struct {
	RawMaterialID uuid.UUID
	RequestedBy   uuid.UUID
	Quantity      numeric.Decimal
	Urgency       models.RestockUrgency
	Note          *string
}

// RequestRestock records a cashier's restock request, tying it to the tenant's
// material so the owner's warehouse report lists it before approving a purchase.
func RequestRestock(ctx context.Context, tenantID uuid.UUID, input RestockRequestInput) (models.RestockRequest, error) {
	var request models.RestockRequest

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.SelectOne[uuid.UUID](ctx,
			"select id from raw_materials where id = ? and tenant_id = ?",
			input.RawMaterialID, tenantID,
		); err != nil {
			return err
		}

		requestedBy := input.RequestedBy
		request = models.RestockRequest{
			TenantID:      tenantID,
			RawMaterialID: input.RawMaterialID,
			RequestedBy:   &requestedBy,
			RequestedQty:  input.Quantity,
			Urgency:       input.Urgency,
			Note:          input.Note,
			Status:        models.RestockPending,
		}

		return model.Create(ctx, &request)
	})
	if err != nil {
		return models.RestockRequest{}, fmt.Errorf("request restock: %w", err)
	}

	return request, nil
}

// FulfilRestockRequest marks one of the tenant's restock requests as handled.
// Only PENDING leaves its status, so a repeated call is a safe no-op and stock
// stays untouched: the purchase is recorded separately through Restock.
func FulfilRestockRequest(ctx context.Context, tenantID, requestID uuid.UUID) (models.RestockRequest, error) {
	request, err := model.Query[models.RestockRequest]().
		WhereEq("tenant_id", tenantID).
		Find(ctx, requestID)
	if err != nil {
		return models.RestockRequest{}, fmt.Errorf("fulfil restock request: %w", err)
	}

	if request.Status != models.RestockPending {
		return request, nil
	}

	if _, err := db.Exec(ctx,
		"update restock_requests set status = ? where id = ? and tenant_id = ? and status = ?",
		models.RestockFulfilled, request.ID, tenantID, models.RestockPending,
	); err != nil {
		return models.RestockRequest{}, fmt.Errorf("fulfil restock request: %w", err)
	}

	request.Status = models.RestockFulfilled

	return request, nil
}

// nextMaterialSKU returns the tenant's next free BHN-nnn warehouse code.
func nextMaterialSKU(ctx context.Context, tenantID uuid.UUID) (string, error) {
	highest, err := db.SelectOne[int64](ctx, `select coalesce(max(nullif(regexp_replace(sku, '^BHN-', ''), '')::int), 0)
from raw_materials
where tenant_id = ? and sku ~ '^BHN-[0-9]+$'`, tenantID)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("BHN-%03d", highest+1), nil
}

func optionalText(value string) *string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}

	return &trimmed
}
