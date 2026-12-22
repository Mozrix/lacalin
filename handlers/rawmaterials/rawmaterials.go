// Package rawmaterials manages the physical stock of ingredients (the single
// source of truth) and the batch recipe mapper that links one material to many
// products at once.
package rawmaterials

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/authn"
	"app/models"
	"app/services"
)

type RecipeGroup struct {
	ProductIDs       []uuid.UUID     `json:"product_ids"`
	QuantityRequired numeric.Decimal `json:"quantity_required"`
}

type StoreMaterial struct {
	Name          string          `json:"name"`
	SKU           string          `json:"sku"`
	Category      string          `json:"category"`
	BaseUnit      models.BaseUnit `json:"base_unit"`
	CurrentStock  numeric.Decimal `json:"current_stock"`
	MinStockAlert numeric.Decimal `json:"min_stock_alert"`
	Recipes       []RecipeGroup   `json:"recipes"`
}

func (f *StoreMaterial) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.SKU, rule.Max(32)),
		rule.Field(&f.Category, rule.Max(60)),
		rule.Field(&f.BaseUnit, rule.Required, rule.In(models.UnitGram, models.UnitML, models.UnitPCS)),
		rule.Field(&f.CurrentStock, rule.Required, rule.Min(0)),
		rule.Field(&f.MinStockAlert, rule.Required, rule.Min(0)),
	)
}

type UpdateMaterial struct {
	Name          validation.Sometimes[string]          `json:"name"`
	SKU           validation.Sometimes[string]          `json:"sku"`
	Category      validation.Sometimes[string]          `json:"category"`
	MinStockAlert validation.Sometimes[numeric.Decimal] `json:"min_stock_alert"`
}

func (f *UpdateMaterial) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Max(120)),
		rule.Field(&f.SKU, rule.Max(32)),
		rule.Field(&f.Category, rule.Max(60)),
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

	materials, err := services.Materials(r, tenant.ID, services.MaterialFilters{Q: filters.Q})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(materials)
}

// Show returns one raw material.
func Show(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	material, guard := materialFromRoute(r, tenant.ID)
	if guard != nil {
		return guard
	}

	return web.JSON(material)
}

// Movements returns the stock ledger for one raw material.
func Movements(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	material, guard := materialFromRoute(r, tenant.ID)
	if guard != nil {
		return guard
	}

	movements, err := services.Movements(r, tenant.ID, material.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(movements)
}

// Store creates a raw material and maps it to many products in one call.
func Store(r *web.Request) *web.Response {
	material, guard := storeMaterial(r)
	if guard != nil {
		return guard
	}

	return web.Created(material)
}

// StorePage creates a raw material from the warehouse form.
func StorePage(r *web.Request) *web.Response {
	material, guard := storeMaterial(r)
	if guard != nil {
		return guard
	}

	inertia.Flash(r, "success", "Bahan "+material.Name+" ditambahkan ke gudang.")

	return web.Back()
}

// storeMaterial validates and creates the warehouse form's material, returning
// the response that explains a rejection instead of a material.
func storeMaterial(r *web.Request) (models.RawMaterial, *web.Response) {
	tenant := authn.CurrentTenant(r)

	form, err := r.Validate[StoreMaterial]()
	if err != nil {
		return models.RawMaterial{}, web.Fail(err)
	}

	productIDs, invalid := recipeTargets(form.Recipes)
	if len(invalid) > 0 {
		return models.RawMaterial{}, web.InvalidErrors(invalid)
	}

	ownershipErrors, err := missingProducts(r, tenant.ID, productIDs)
	if err != nil {
		return models.RawMaterial{}, web.Fail(err)
	}
	if len(ownershipErrors) > 0 {
		return models.RawMaterial{}, web.InvalidErrors(ownershipErrors)
	}

	material, err := actions.CreateMaterial(r, tenant.ID, actions.MaterialInput{
		Name:          form.Name,
		SKU:           form.SKU,
		Category:      form.Category,
		BaseUnit:      form.BaseUnit,
		CurrentStock:  form.CurrentStock,
		MinStockAlert: form.MinStockAlert,
		Recipes:       materialRecipes(form.Recipes),
	})
	if db.IsUniqueViolation(err) {
		return models.RawMaterial{}, web.Invalid("name", "Nama bahan baku sudah ada.")
	}
	if err != nil {
		return models.RawMaterial{}, web.Fail(err)
	}

	return material, nil
}

// Update edits a raw material's name and minimum stock alert.
func Update(r *web.Request) *web.Response {
	material, guard := updateMaterial(r)
	if guard != nil {
		return guard
	}

	return web.JSON(material)
}

// UpdatePage edits a raw material from the warehouse form.
func UpdatePage(r *web.Request) *web.Response {
	material, guard := updateMaterial(r)
	if guard != nil {
		return guard
	}

	inertia.Flash(r, "success", "Bahan "+material.Name+" diperbarui.")

	return web.Back()
}

func updateMaterial(r *web.Request) (models.RawMaterial, *web.Response) {
	tenant := authn.CurrentTenant(r)

	material, guard := materialFromRoute(r, tenant.ID)
	if guard != nil {
		return models.RawMaterial{}, guard
	}

	form, err := r.Validate[UpdateMaterial]()
	if err != nil {
		return models.RawMaterial{}, web.Fail(err)
	}

	update := actions.MaterialUpdate{}
	if value, ok := form.Name.Get(); ok {
		update.Name = &value
	}
	if value, ok := form.SKU.Get(); ok {
		update.SKU = &value
	}
	if value, ok := form.Category.Get(); ok {
		update.Category = &value
	}
	if value, ok := form.MinStockAlert.Get(); ok {
		update.MinStockAlert = &value
	}

	err = actions.UpdateMaterial(r, &material, update)
	if db.IsUniqueViolation(err) {
		return models.RawMaterial{}, web.Invalid("name", "Nama bahan baku sudah ada.")
	}
	if err != nil {
		return models.RawMaterial{}, web.Fail(err)
	}

	return material, nil
}

// Page renders the warehouse with its stock and the menu its recipes feed.
func Page(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	materials, err := services.Materials(r, tenant.ID, services.MaterialFilters{})
	if err != nil {
		return web.Fail(err)
	}

	products, err := services.ProductsWithStock(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	requests, err := services.PendingRestockRequests(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Owner/Gudang", inertia.Props{
		"materials":        materials,
		"products":         products,
		"restock_requests": requests,
	})
}

// materialFromRoute loads the raw material named by the route inside the tenant,
// answering 404 for another tenant's material.
func materialFromRoute(r *web.Request, tenantID uuid.UUID) (models.RawMaterial, *web.Response) {
	materialID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return models.RawMaterial{}, web.Abort(http.StatusNotFound)
	}

	material, err := services.Material(r, tenantID, materialID)
	if db.IsNotFound(err) {
		return models.RawMaterial{}, web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return models.RawMaterial{}, web.Fail(err)
	}

	return material, nil
}

func materialRecipes(groups []RecipeGroup) []actions.MaterialRecipe {
	recipes := make([]actions.MaterialRecipe, 0, len(groups))
	for _, group := range groups {
		recipes = append(recipes, actions.MaterialRecipe{
			ProductIDs:       group.ProductIDs,
			QuantityRequired: group.QuantityRequired,
		})
	}

	return recipes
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
