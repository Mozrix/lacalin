package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRawMaterialsTable(ctx context.Context) error {
	return schema.Create(ctx, "raw_materials", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("tenant_id").References("tenants").CascadeOnDelete()
		table.String("name").Length(120)
		table.String("base_unit").Length(16)
		table.Decimal("current_stock", 12, 2).Default(0)
		table.Decimal("min_stock_alert", 12, 2).Default(0)
		table.Timestamp("updated_at").UseCurrent()

		table.Unique("tenant_id", "name")
		table.Check("raw_materials_base_unit_check", "base_unit in ('gram', 'ml', 'pcs')")
		table.Index("tenant_id", "id")
	})
}
