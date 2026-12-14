package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOrderItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "order_items", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("order_id").References("orders").CascadeOnDelete()
		table.ForeignUUID("product_id").References("products").RestrictOnDelete()
		table.Integer("quantity")
		table.Decimal("unit_price_snapshot", 12, 2)
		table.Decimal("unit_hpp_snapshot", 12, 2)

		table.Check("order_items_quantity_check", "quantity > 0")
	})
}
