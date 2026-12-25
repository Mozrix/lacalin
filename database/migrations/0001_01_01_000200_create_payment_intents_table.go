package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createPaymentIntentsTable stores every QRIS charge, both a POS sale and an
// owner's Larisa subscription invoice. A subscription intent carries no tenant
// because it is a payment to Larisa itself, not to the shop.
func createPaymentIntentsTable(ctx context.Context) error {
	return schema.Create(ctx, "payment_intents", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("tenant_id").Nullable().References("tenants").CascadeOnDelete()
		table.ForeignUUID("order_id").Nullable().References("orders").NullOnDelete()
		table.String("type").Length(16).Default("POS")
		table.Decimal("base_amount", 12, 2)
		table.Integer("unique_code").Default(0)
		table.Decimal("final_amount", 12, 2)
		table.Text("dynamic_qris_string").Nullable()
		table.String("status").Length(16).Default("PENDING")
		table.String("verified_by").Length(16).Nullable()
		table.Timestamp("expires_at").UseCurrent()
		table.Timestamp("paid_at").Nullable()
		table.Timestamp("created_at").UseCurrent()

		table.Check("payment_intents_type_check", "type in ('POS', 'SUBSCRIPTION')")
		table.Check("payment_intents_status_check", "status in ('PENDING', 'PAID', 'EXPIRED')")
		table.Check("payment_intents_verified_by_check", "verified_by is null or verified_by in ('WEBHOOK', 'MANUAL')")
		table.Check("payment_intents_unique_code_check", "unique_code between 0 and 999")
		table.Index("tenant_id", "status")
		table.Index("status", "expires_at")
	})
}
