package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createTenantPaymentConfigsTable stores each shop's static QRIS sticker. The
// one row without a tenant belongs to Larisa itself and collects the owners'
// subscription payments, so tenant_id is nullable and each shop keeps its own
// unique sticker row.
func createTenantPaymentConfigsTable(ctx context.Context) error {
	return schema.Create(ctx, "tenant_payment_configs", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("tenant_id").Nullable().References("tenants").CascadeOnDelete()
		table.Text("qris_raw_string")
		table.String("merchant_name").Length(120).Nullable()
		table.Text("listener_token_hash").Nullable()
		table.Boolean("is_auto_verify_enabled").Default(false)
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()

		table.Index("listener_token_hash")
	})
}
