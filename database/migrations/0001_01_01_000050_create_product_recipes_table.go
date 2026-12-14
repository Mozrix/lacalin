package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProductRecipesTable(ctx context.Context) error {
	return schema.Create(ctx, "product_recipes", func(table *schema.Blueprint) {
		table.ForeignUUID("product_id").References("products").CascadeOnDelete()
		table.ForeignUUID("raw_material_id").References("raw_materials").RestrictOnDelete()
		table.Decimal("quantity_required", 12, 2)

		table.Primary("product_id", "raw_material_id")
		table.Check("product_recipes_quantity_required_check", "quantity_required > 0")
	})
}
