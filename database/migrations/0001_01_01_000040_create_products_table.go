package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProductsTable(ctx context.Context) error {
	return schema.Create(ctx, "products", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("tenant_id").References("tenants").CascadeOnDelete()
		table.String("category").Length(60).Default("Umum")
		table.String("name").Length(150)
		table.Text("image_url").Nullable()
		table.Decimal("selling_price", 12, 2)
		table.Decimal("hpp_amount", 12, 2)
		table.Boolean("is_active").Default(true)
		table.Timestamp("created_at").UseCurrent()

		table.Check("products_selling_price_check", "selling_price >= 0")
		table.Check("products_hpp_amount_check", "hpp_amount >= 0")
		table.Index("tenant_id", "is_active", "category")
	})
}
