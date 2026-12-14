// Package products manages the sellable menu, its manual HPP, and the derived
// ready-to-sell stock computed from each product's recipe.
package products

import (
	"context"
	"strings"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/authn"
	"app/models"
	"app/support/scope"
)

// stockQuery computes each product's available portions as the minimum over its
// recipe of stock / takaran, or NULL when the product has no recipe (unlimited).
const stockQuery = `select p.id, p.category, p.name, p.image_url, p.selling_price, p.hpp_amount,
       p.is_active, p.created_at,
       case when count(pr.raw_material_id) = 0 then null
            else floor(min(rm.current_stock / pr.quantity_required))::int
       end as available_stock
from products p
left join product_recipes pr on pr.product_id = p.id
left join raw_materials rm on rm.id = pr.raw_material_id
where p.tenant_id = ?
group by p.id
order by p.category, p.name`

const stockQueryOne = `select p.id, p.category, p.name, p.image_url, p.selling_price, p.hpp_amount,
       p.is_active, p.created_at,
       case when count(pr.raw_material_id) = 0 then null
            else floor(min(rm.current_stock / pr.quantity_required))::int
       end as available_stock
from products p
left join product_recipes pr on pr.product_id = p.id
left join raw_materials rm on rm.id = pr.raw_material_id
where p.tenant_id = ? and p.id = ?
group by p.id`

type Stock struct {
	ID             uuid.UUID       `json:"id"`
	Category       string          `json:"category"`
	Name           string          `json:"name"`
	ImageURL       *string         `json:"image_url"`
	SellingPrice   numeric.Decimal `json:"selling_price"`
	HPPAmount      numeric.Decimal `json:"hpp_amount"`
	IsActive       bool            `json:"is_active"`
	CreatedAt      time.Time       `json:"created_at"`
	AvailableStock *int            `json:"available_stock"`
}

type StoreProduct struct {
	Category     string          `json:"category"`
	Name         string          `json:"name"`
	ImageURL     string          `json:"image_url"`
	SellingPrice numeric.Decimal `json:"selling_price"`
	HPPAmount    numeric.Decimal `json:"hpp_amount"`
	IsActive     *bool           `json:"is_active"`
}

func (f *StoreProduct) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Category, rule.Max(60)),
		rule.Field(&f.Name, rule.Required, rule.Max(150)),
		rule.Field(&f.ImageURL, rule.Max(2_000_000)),
		rule.Field(&f.SellingPrice, rule.Required, rule.Min(0)),
		rule.Field(&f.HPPAmount, rule.Required, rule.Min(0)),
	)
}

type UpdateProduct struct {
	Category     validation.Sometimes[string]          `json:"category"`
	Name         validation.Sometimes[string]          `json:"name"`
	ImageURL     validation.Sometimes[string]          `json:"image_url"`
	SellingPrice validation.Sometimes[numeric.Decimal] `json:"selling_price"`
	HPPAmount    validation.Sometimes[numeric.Decimal] `json:"hpp_amount"`
	IsActive     validation.Sometimes[bool]            `json:"is_active"`
}

func (f *UpdateProduct) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Category, rule.Max(60)),
		rule.Field(&f.Name, rule.Max(150)),
		rule.Field(&f.ImageURL, rule.Max(2_000_000)),
		rule.Field(&f.SellingPrice, rule.Min(0)),
		rule.Field(&f.HPPAmount, rule.Min(0)),
	)
}

// List returns the tenant's products with their live derived stock.
func List(ctx context.Context, tenantID uuid.UUID) ([]Stock, error) {
	return db.Select[Stock](ctx, stockQuery, tenantID)
}

// Index lists the tenant's products with their live derived stock.
func Index(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	rows, err := List(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(rows)
}

// Show returns one product with its live stock and recipe lines.
func Show(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	product, err := scope.Route[models.Product](r, tenant.ID, "id")
	if err != nil {
		return web.Fail(err)
	}

	stock, err := db.SelectOne[Stock](r, stockQueryOne, tenant.ID, product.ID)
	if err != nil {
		return web.Fail(err)
	}

	recipes, err := db.Select[models.ProductRecipe](r,
		"select product_id, raw_material_id, quantity_required from product_recipes where product_id = ?",
		product.ID,
	)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"product":         product,
		"recipes":         recipes,
		"available_stock": stock.AvailableStock,
	})
}

// Store creates a product for the tenant.
func Store(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	form, err := r.Validate[StoreProduct]()
	if err != nil {
		return web.Fail(err)
	}

	product := models.Product{
		TenantID:     tenant.ID,
		Category:     form.Category,
		Name:         form.Name,
		ImageURL:     optionalString(form.ImageURL),
		SellingPrice: form.SellingPrice,
		HPPAmount:    form.HPPAmount,
		IsActive:     form.IsActive == nil || *form.IsActive,
	}
	if err := model.Create(r, &product); err != nil {
		return web.Fail(err)
	}

	return web.Created(product)
}

// Update edits a product; the historic HPP on past orders is untouched because
// order items keep their own snapshot.
func Update(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	product, err := scope.Route[models.Product](r, tenant.ID, "id")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateProduct]()
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{
		"category":      form.Category,
		"name":          form.Name,
		"image_url":     form.ImageURL,
		"selling_price": form.SellingPrice,
		"hpp_amount":    form.HPPAmount,
		"is_active":     form.IsActive,
	}
	if err := model.Update(r, &product, values); err != nil {
		return web.Fail(err)
	}

	return web.JSON(product)
}

// Destroy removes a product the tenant owns, unless past orders still reference it.
func Destroy(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	product, err := scope.Route[models.Product](r, tenant.ID, "id")
	if err != nil {
		return web.Fail(err)
	}

	err = model.Delete(r, &product)
	if db.FailureOf(err) == db.ForeignKeyViolation {
		return web.Abortf(409, "Produk tidak dapat dihapus karena sudah pernah terjual.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func optionalString(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}

	return &value
}
