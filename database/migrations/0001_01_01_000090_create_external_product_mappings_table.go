package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createExternalProductMappingsTable(ctx context.Context) error {
	return schema.Create(ctx, "external_product_mappings", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("tenant_id").References("tenants").CascadeOnDelete()
		table.String("channel").Length(24)
		table.String("external_item_name").Length(200)
		table.ForeignUUID("product_id").References("products").CascadeOnDelete()

		table.Unique("tenant_id", "channel", "external_item_name")
		table.Check("external_product_mappings_channel_check", "channel in ('GOFOOD', 'GRABFOOD', 'SHOPEEFOOD')")
	})
}
