// Package rawmaterials manages the physical stock of ingredients (the single
// source of truth) and the batch recipe mapper that links one material to many
// products at once.
package rawmaterials

import (
	"context"
	"fmt"
	"slices"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/authn"
	"app/models"
	"app/support/scope"
)

type RecipeGroup struct {
	ProductIDs       []uuid.UUID     `json:"product_ids"`
	QuantityRequired numeric.Decimal `json:"quantity_required"`
}

type StoreMaterial struct {
	Name          string          `json:"name"`
	BaseUnit      models.BaseUnit `json:"base_unit"`
	CurrentStock  numeric.Decimal `json:"current_stock"`
	MinStockAlert numeric.Decimal `json:"min_stock_alert"`
	Recipes       []RecipeGroup   `json:"recipes"`
}

func (f *StoreMaterial) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.BaseUnit, rule.Required, rule.In(models.UnitGram, models.UnitML, models.UnitPCS)),
		rule.Field(&f.CurrentStock, rule.Required, rule.Min(0)),
		rule.Field(&f.MinStockAlert, rule.Required, rule.Min(0)),
	)
}

type UpdateMaterial struct {
	Name          validation.Sometimes[string]          `json:"name"`
	MinStockAlert validation.Sometimes[numeric.Decimal] `json:"min_stock_alert"`
}

func (f *UpdateMaterial) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Max(120)),
		rule.Field(&f.MinStockAlert, rule.Min(0)),
	)
}

// Index lists the tenant's raw materials.
func Index(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	var filters struct {
		Q string `json:"q"`
	}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.RawMaterial]().WhereEq("tenant_id", tenant.ID)
	if filters.Q != "" {
		query = query.WhereLike("name", "%"+filters.Q+"%", false)
	}

	materials, err := query.OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(materials)
}

// Show returns one raw material.
func Show(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	material, err := scope.Route[models.RawMaterial](r, tenant.ID, "id")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(material)
}

// Movements returns the stock ledger for one raw material.
func Movements(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	material, err := scope.Route[models.RawMaterial](r, tenant.ID, "id")
	if err != nil {
		return web.Fail(err)
	}

	movements, err := db.Select[models.StockMovement](r,
		"select * from stock_movements where tenant_id = ? and raw_material_id = ? order by created_at desc limit 100",
		tenant.ID, material.ID,
	)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(movements)
}

// Store creates a raw material and maps it to many products in one call.
func Store(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	form, err := r.Validate[StoreMaterial]()
	if err != nil {
		return web.Fail(err)
	}

	productIDs, invalid := recipeTargets(form.Recipes)
	if len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	ownershipErrors, err := missingProducts(r, tenant.ID, productIDs)
	if err != nil {
		return web.Fail(err)
	}
	if len(ownershipErrors) > 0 {
		return web.InvalidErrors(ownershipErrors)
	}

	var material models.RawMaterial

	err = db.Transaction(r, func(ctx context.Context) error {
		material = models.RawMaterial{
			TenantID:      tenant.ID,
			Name:          form.Name,
			BaseUnit:      form.BaseUnit,
			CurrentStock:  form.CurrentStock,
			MinStockAlert: form.MinStockAlert,
		}
		if err := model.Create(ctx, &material); err != nil {
			return err
		}

		for _, group := range form.Recipes {
			for _, productID := range group.ProductIDs {
				if _, err := db.Exec(ctx,
					"insert into product_recipes (product_id, raw_material_id, quantity_required) values (?, ?, ?)",
					productID, material.ID, group.QuantityRequired,
				); err != nil {
					return err
				}
			}
		}

		if form.CurrentStock.Sign() > 0 {
			note := "Stok awal"
			if err := actions.RecordMovement(ctx, tenant.ID, material.ID, models.MovementRestock, material.ID, form.CurrentStock, form.CurrentStock, &note); err != nil {
				return err
			}
		}

		return nil
	})
	if db.IsUniqueViolation(err) {
		return web.Invalid("name", "Nama bahan baku sudah ada.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(material)
}

// Update edits a raw material's name and minimum stock alert.
func Update(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	material, err := scope.Route[models.RawMaterial](r, tenant.ID, "id")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateMaterial]()
	if err != nil {
		return web.Fail(err)
	}

	err = model.Update(r, &material, db.Values{
		"name":            form.Name,
		"min_stock_alert": form.MinStockAlert,
	})
	if db.IsUniqueViolation(err) {
		return web.Invalid("name", "Nama bahan baku sudah ada.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(material)
}

func recipeTargets(groups []RecipeGroup) ([]uuid.UUID, validation.Errors) {
	var invalid validation.Errors
	seen := map[uuid.UUID]struct{}{}
	var ids []uuid.UUID

	for i, group := range groups {
		if len(group.ProductIDs) == 0 {
			invalid.Add(fmt.Sprintf("recipes.%d.product_ids", i), "Pilih minimal satu produk.")
		}
		if group.QuantityRequired.Sign() <= 0 {
			invalid.Add(fmt.Sprintf("recipes.%d.quantity_required", i), "Takaran harus lebih dari 0.")
		}
		for _, productID := range group.ProductIDs {
			if _, ok := seen[productID]; ok {
				invalid.Add(fmt.Sprintf("recipes.%d.product_ids", i), "Produk tidak boleh dipilih lebih dari sekali.")
				continue
			}
			seen[productID] = struct{}{}
			ids = append(ids, productID)
		}
	}

	slices.SortFunc(ids, func(a, b uuid.UUID) int { return a.Compare(b) })

	return ids, invalid
}

func missingProducts(ctx context.Context, tenantID uuid.UUID, productIDs []uuid.UUID) (validation.Errors, error) {
	if len(productIDs) == 0 {
		return nil, nil
	}

	owned, err := db.Select[uuid.UUID](ctx, "select id from products where tenant_id = ? and id in (?)", tenantID, db.In(productIDs))
	if err != nil {
		return nil, err
	}

	have := map[uuid.UUID]struct{}{}
	for _, id := range owned {
		have[id] = struct{}{}
	}

	var invalid validation.Errors
	for _, id := range productIDs {
		if _, ok := have[id]; !ok {
			invalid.Add("recipes", "Produk tidak ditemukan.")
			break
		}
	}

	return invalid, nil
}
