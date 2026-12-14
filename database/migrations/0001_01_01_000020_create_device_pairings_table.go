package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDevicePairingsTable(ctx context.Context) error {
	return schema.Create(ctx, "device_pairings", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("tenant_id").References("tenants").CascadeOnDelete()
		table.String("device_name").Length(120)
		table.String("pairing_code").Length(32).Unique()
		table.Text("token_hash")
		table.Boolean("is_revoked").Default(false)
		table.Timestamp("last_seen_at").Nullable()
		table.Timestamp("expires_at")
	})
}
