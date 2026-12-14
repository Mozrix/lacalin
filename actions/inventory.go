// Package actions holds multi-step domain operations shared by handlers, jobs,
// and commands.
package actions

import (
	"context"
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
