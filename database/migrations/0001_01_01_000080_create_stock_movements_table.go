package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createStockMovementsTable(ctx context.Context) error {
	return schema.Create(ctx, "stock_movements", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("tenant_id").References("tenants").CascadeOnDelete()
		table.ForeignUUID("raw_material_id").References("raw_materials").CascadeOnDelete()
		table.String("reference_type").Length(24)
		table.UUID("reference_id")
		table.Decimal("delta_qty", 12, 2)
		table.Decimal("balance_after", 12, 2)
		table.String("note").Length(255).Nullable()
		table.Timestamp("created_at").UseCurrent()

		table.Check("stock_movements_reference_type_check", "reference_type in ('ORDER_SALE', 'ORDER_VOID', 'RESTOCK', 'OPNAME')")
		table.Index("tenant_id", "raw_material_id", "created_at")
	})
}
