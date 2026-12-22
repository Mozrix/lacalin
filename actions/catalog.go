package actions

import (
	"context"
	"fmt"
	"strings"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

// ProductInput is the validated catalog form of a new product.
type ProductInput struct {
	Category     string
	Name         string
	ImageURL     string
	SellingPrice numeric.Decimal
	HPPAmount    numeric.Decimal
	IsActive     *bool
}

// ProductUpdate carries only the product fields the caller sent.
type ProductUpdate struct {
	Category     *string
	Name         *string
	ImageURL     *string
	SellingPrice *numeric.Decimal
	HPPAmount    *numeric.Decimal
	IsActive     *bool
}

// RecipeLine is one takaran of a product's recipe.
type RecipeLine struct {
	RawMaterialID    uuid.UUID
	QuantityRequired numeric.Decimal
}

// CreateProduct adds a product to the tenant's menu, active unless told
// otherwise.
func CreateProduct(ctx context.Context, tenantID uuid.UUID, input ProductInput) (models.Product, error) {
	product := models.Product{
		TenantID:     tenantID,
		Category:     input.Category,
		Name:         input.Name,
		ImageURL:     optionalImage(input.ImageURL),
		SellingPrice: input.SellingPrice,
		HPPAmount:    input.HPPAmount,
		IsActive:     input.IsActive == nil || *input.IsActive,
	}
	if err := model.Create(ctx, &product); err != nil {
		return models.Product{}, fmt.Errorf("create product: %w", err)
	}

	return product, nil
}

// UpdateProduct edits the sent product fields; the historic HPP on past orders
// is untouched because order items keep their own snapshot.
func UpdateProduct(ctx context.Context, product *models.Product, update ProductUpdate) error {
	values := db.Values{}
	if update.Category != nil {
		values["category"] = *update.Category
	}
	if update.Name != nil {
		values["name"] = *update.Name
	}
	if update.ImageURL != nil {
		values["image_url"] = optionalImage(*update.ImageURL)
	}
	if update.SellingPrice != nil {
		values["selling_price"] = *update.SellingPrice
	}
	if update.HPPAmount != nil {
		values["hpp_amount"] = *update.HPPAmount
	}
	if update.IsActive != nil {
		values["is_active"] = *update.IsActive
	}
	if len(values) == 0 {
		return nil
	}

	if err := model.Update(ctx, product, values); err != nil {
		return fmt.Errorf("update product: %w", err)
	}

	return nil
}

// DeleteProduct removes a product the tenant owns. The caller reports a foreign
// key violation when past orders still reference it.
func DeleteProduct(ctx context.Context, product *models.Product) error {
	if err := model.Delete(ctx, product); err != nil {
		return fmt.Errorf("delete product: %w", err)
	}

	return nil
}

// ReplaceRecipes swaps every recipe line of a product in one transaction.
func ReplaceRecipes(ctx context.Context, productID uuid.UUID, lines []RecipeLine) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, "delete from product_recipes where product_id = ?", productID); err != nil {
			return err
		}

		for _, line := range lines {
			if _, err := db.Exec(ctx,
				"insert into product_recipes (product_id, raw_material_id, quantity_required) values (?, ?, ?)",
				productID, line.RawMaterialID, line.QuantityRequired,
			); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("replace recipes: %w", err)
	}

	return nil
}

func optionalImage(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}

	return &value
}
