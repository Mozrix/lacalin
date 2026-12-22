// Package productrecipes replaces a product's recipe (the takaran of each raw
// material used per portion).
package productrecipes

import (
	"context"
	"fmt"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/authn"
	"app/models"
	"app/support/scope"
)

type Item struct {
	RawMaterialID    uuid.UUID       `json:"raw_material_id"`
	QuantityRequired numeric.Decimal `json:"quantity_required"`
}

type SyncRecipes struct {
	Items []Item `json:"items"`
}

// Update replaces every recipe line for the product in one transaction.
func Update(r *web.Request) *web.Response {
	product, items, guard := replaceRecipes(r)
	if guard != nil {
		return guard
	}

	return web.JSON(map[string]any{"product_id": product.ID, "items": items})
}

// UpdatePage replaces a product's recipe from the catalog form.
func UpdatePage(r *web.Request) *web.Response {
	product, _, guard := replaceRecipes(r)
	if guard != nil {
		return guard
	}

	inertia.Flash(r, "success", "Resep "+product.Name+" disimpan.")

	return web.Back()
}

func replaceRecipes(r *web.Request) (models.Product, []Item, *web.Response) {
	tenant := authn.CurrentTenant(r)

	product, err := scope.Route[models.Product](r, tenant.ID, "id")
	if err != nil {
		return models.Product{}, nil, web.Fail(err)
	}

	form, err := r.Validate[SyncRecipes]()
	if err != nil {
		return models.Product{}, nil, web.Fail(err)
	}

	invalid := validateItems(form.Items)
	if len(invalid) > 0 {
		return models.Product{}, nil, web.InvalidErrors(invalid)
	}

	materialErrors, err := unownedMaterials(r, tenant.ID, form.Items)
	if err != nil {
		return models.Product{}, nil, web.Fail(err)
	}
	if len(materialErrors) > 0 {
		return models.Product{}, nil, web.InvalidErrors(materialErrors)
	}

	if err := actions.ReplaceRecipes(r, product.ID, recipeLines(form.Items)); err != nil {
		return models.Product{}, nil, web.Fail(err)
	}

	return product, form.Items, nil
}

func recipeLines(items []Item) []actions.RecipeLine {
	lines := make([]actions.RecipeLine, 0, len(items))
	for _, item := range items {
		lines = append(lines, actions.RecipeLine{
			RawMaterialID:    item.RawMaterialID,
			QuantityRequired: item.QuantityRequired,
		})
	}

	return lines
}

func validateItems(items []Item) validation.Errors {
	var invalid validation.Errors
	seen := map[uuid.UUID]struct{}{}

	for i, item := range items {
		if item.QuantityRequired.Sign() <= 0 {
			invalid.Add(fmt.Sprintf("items.%d.quantity_required", i), "Takaran harus lebih dari 0.")
		}
		if _, ok := seen[item.RawMaterialID]; ok {
			invalid.Add(fmt.Sprintf("items.%d.raw_material_id", i), "Bahan baku tidak boleh dipilih lebih dari sekali.")
			continue
		}
		seen[item.RawMaterialID] = struct{}{}
	}

	return invalid
}

func unownedMaterials(ctx context.Context, tenantID uuid.UUID, items []Item) (validation.Errors, error) {
	if len(items) == 0 {
		return nil, nil
	}

	ids := make([]uuid.UUID, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.RawMaterialID)
	}

	owned, err := db.Select[uuid.UUID](ctx, "select id from raw_materials where tenant_id = ? and id in (?)", tenantID, db.In(ids))
	if err != nil {
		return nil, err
	}

	have := map[uuid.UUID]struct{}{}
	for _, id := range owned {
		have[id] = struct{}{}
	}

	var invalid validation.Errors
	for _, id := range ids {
		if _, ok := have[id]; !ok {
			invalid.Add("items", "Bahan baku tidak ditemukan.")
			break
		}
	}

	return invalid, nil
}
