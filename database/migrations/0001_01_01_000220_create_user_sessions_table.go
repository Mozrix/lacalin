package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createUserSessionsTable records every successful sign-in so a SUPER_ADMIN can
// list active sessions and force-logout one of them.
func createUserSessionsTable(ctx context.Context) error {
	return schema.Create(ctx, "user_sessions", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("user_id").References("users").CascadeOnDelete()
		table.ForeignUUID("tenant_id").Nullable().References("tenants").CascadeOnDelete()
		table.String("role").Length(24)
		table.String("ip_address").Length(45).Nullable()
		table.Text("user_agent").Nullable()
		table.Timestamp("last_active_at").UseCurrent()
		table.Timestamp("expires_at").UseCurrent()
		table.Timestamp("revoked_at").Nullable()
		table.Timestamp("created_at").UseCurrent()

		table.Index("user_id", "revoked_at")
		table.Index("revoked_at", "expires_at")
	})
}
