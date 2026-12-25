package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createPaymentNotificationsTable keeps what the owner's Android listener
// reported, whether or not it matched an intent, so an unmatched notification
// can still be inspected. A Larisa subscription notification has no tenant.
func createPaymentNotificationsTable(ctx context.Context) error {
	return schema.Create(ctx, "payment_notifications", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("tenant_id").Nullable().References("tenants").CascadeOnDelete()
		table.String("source_app").Length(80)
		table.Text("raw_text")
		table.Decimal("parsed_amount", 12, 2).Nullable()
		table.ForeignUUID("matched_intent_id").Nullable().References("payment_intents").NullOnDelete()
		table.Timestamp("received_at").UseCurrent()

		table.Index("tenant_id", "received_at")
		table.Index("matched_intent_id")
	})
}
