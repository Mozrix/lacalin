package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRawNotificationLogsTable(ctx context.Context) error {
	return schema.Create(ctx, "raw_notification_logs", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("tenant_id").References("tenants").CascadeOnDelete()
		table.String("client_event_id").Length(64)
		table.String("platform").Length(24)
		table.Text("raw_title")
		table.Text("raw_body")
		table.String("parse_status").Length(24).Default("PENDING")
		table.ForeignUUID("linked_order_id").Nullable().References("orders").NullOnDelete()
		table.Timestamp("received_at").UseCurrent()

		table.Unique("tenant_id", "client_event_id")
		table.Check("raw_notification_logs_platform_check", "platform in ('GOFOOD', 'GRABFOOD', 'SHOPEEFOOD')")
		table.Check("raw_notification_logs_parse_status_check", "parse_status in ('PENDING', 'PARSED', 'IGNORED', 'FAILED')")
	})
}
