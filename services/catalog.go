package services

import (
	"context"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

// productStockQuery computes each product's available portions as the minimum
// over its recipe of stock / takaran, or NULL when the product has no recipe
// (unlimited).
const productStockQuery = `select p.id, p.category, p.name, p.image_url, p.selling_price, p.hpp_amount,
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

const productStockOneQuery = `select p.id, p.category, p.name, p.image_url, p.selling_price, p.hpp_amount,
       p.is_active, p.created_at,
       case when count(pr.raw_material_id) = 0 then null
            else floor(min(rm.current_stock / pr.quantity_required))::int
       end as available_stock
from products p
left join product_recipes pr on pr.product_id = p.id
left join raw_materials rm on rm.id = pr.raw_material_id
where p.tenant_id = ? and p.id = ?
group by p.id`

// ProductStock is one menu card with its live derived stock.
type ProductStock struct {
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

// POSProduct is the cashier's menu card: the sellable facts only, without the
// cost so the counter never learns the margin.
type POSProduct struct {
	ID             uuid.UUID       `json:"id"`
	Category       string          `json:"category"`
	Name           string          `json:"name"`
	ImageURL       *string         `json:"image_url"`
	SellingPrice   numeric.Decimal `json:"selling_price"`
	IsActive       bool            `json:"is_active"`
	CreatedAt      time.Time       `json:"created_at"`
	AvailableStock *int            `json:"available_stock"`
}

// WithoutCost narrows a menu card to its sellable fields for a cashier.
func (p ProductStock) WithoutCost() POSProduct {
	return POSProduct{
		ID:             p.ID,
		Category:       p.Category,
		Name:           p.Name,
		ImageURL:       p.ImageURL,
		SellingPrice:   p.SellingPrice,
		IsActive:       p.IsActive,
		CreatedAt:      p.CreatedAt,
		AvailableStock: p.AvailableStock,
	}
}

// POSProducts narrows a list of menu cards to the cashier view.
func POSProducts(products []ProductStock) []POSProduct {
	rows := make([]POSProduct, 0, len(products))
	for _, product := range products {
		rows = append(rows, product.WithoutCost())
	}

	return rows
}

// ProductsWithStock lists the tenant's products with their live derived stock.
func ProductsWithStock(ctx context.Context, tenantID uuid.UUID) ([]ProductStock, error) {
	return db.Select[ProductStock](ctx, productStockQuery, tenantID)
}

// ProductWithStock reads one tenant product with its live derived stock.
func ProductWithStock(ctx context.Context, tenantID, productID uuid.UUID) (ProductStock, error) {
	return db.SelectOne[ProductStock](ctx, productStockOneQuery, tenantID, productID)
}

// Product reads one tenant product, or a not-found error.
func Product(ctx context.Context, tenantID, productID uuid.UUID) (models.Product, error) {
	return model.Query[models.Product]().WhereEq("tenant_id", tenantID).Find(ctx, productID)
}

// RecipeLines lists one product's recipe lines.
func RecipeLines(ctx context.Context, productID uuid.UUID) ([]models.ProductRecipe, error) {
	return db.Select[models.ProductRecipe](ctx,
		"select product_id, raw_material_id, quantity_required from product_recipes where product_id = ?",
		productID,
	)
}

// ProductRecipes lists every recipe line of the tenant's products, so a catalog
// page renders all takaran without one query per product.
func ProductRecipes(ctx context.Context, tenantID uuid.UUID) ([]models.ProductRecipe, error) {
	return db.Select[models.ProductRecipe](ctx, `select pr.product_id, pr.raw_material_id, pr.quantity_required
from product_recipes pr
join products p on p.id = pr.product_id
where p.tenant_id = ?
order by pr.product_id`, tenantID)
}
