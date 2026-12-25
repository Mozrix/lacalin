package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createSecurityLogsTable holds failed sign-ins, PIN lockouts, rate-limit hits,
// and SQL-injection hints. It is an audit trail, not a traffic log: floods are
// meant to be absorbed in front of the app, not written here.
func createSecurityLogsTable(ctx context.Context) error {
	return schema.Create(ctx, "security_logs", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("event_type").Length(32)
		table.String("ip_address").Length(45).Nullable()
		table.String("identifier").Length(190).Nullable()
		table.Text("path").Nullable()
		table.Text("user_agent").Nullable()
		table.JSONB("detail").Nullable()
		table.Timestamp("created_at").UseCurrent()

		table.Check("security_logs_event_type_check", "event_type in ('LOGIN_FAILED', 'PIN_LOCKOUT', 'RATE_LIMITED', 'SQLI_SUSPECT')")
		table.Index("event_type", "created_at")
		table.Index("ip_address", "created_at")
	})
}
