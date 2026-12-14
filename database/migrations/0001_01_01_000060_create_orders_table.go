package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOrdersTable(ctx context.Context) error {
	return schema.Create(ctx, "orders", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("tenant_id").References("tenants").CascadeOnDelete()
		table.String("order_number").Length(32)
		table.String("channel").Length(24).Default("DINE_IN")
		table.String("external_order_id").Length(100).Nullable()
		table.String("service_identifier").Length(32).Nullable()
		table.String("status").Length(24).Default("COMPLETED")
		table.Decimal("gross_amount", 12, 2)
		table.Decimal("tax_amount", 12, 2).Default(0)
		table.Decimal("platform_commission", 12, 2).Default(0)
		table.Decimal("promo_subsidy", 12, 2).Default(0)
		table.Decimal("net_payout", 12, 2)
		table.Timestamp("ordered_at").UseCurrent()

		table.Unique("tenant_id", "channel", "external_order_id")
		table.Check("orders_channel_check", "channel in ('DINE_IN', 'TAKEAWAY', 'GOFOOD', 'GRABFOOD', 'SHOPEEFOOD')")
		table.Check("orders_status_check", "status in ('COMPLETED', 'CANCELLED', 'NEEDS_MAPPING')")
		table.Index("tenant_id", "ordered_at")
	})
}
