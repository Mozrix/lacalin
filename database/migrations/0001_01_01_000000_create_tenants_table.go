package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createTenantsTable(ctx context.Context) error {
	return schema.Create(ctx, "tenants", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("business_name").Length(150)
		table.String("subscription_tier").Length(16).Default("PREMIUM")
		table.Timestamp("trial_ends_at").Default(db.Raw("(now() + interval '14 days')"))
		table.Timestamp("subscription_expires_at").Nullable()
		table.Decimal("pb1_tax_pct", 5, 2).Default(0)
		table.Decimal("pph_final_pct", 5, 2).Default(0.5)
		table.Decimal("gofood_commission_pct", 5, 2).Default(20)
		table.Decimal("grabfood_commission_pct", 5, 2).Default(20)
		table.Decimal("shopeefood_commission_pct", 5, 2).Default(20)
		table.Timestamp("created_at").UseCurrent()

		table.Check("tenants_subscription_tier_check", "subscription_tier in ('FREE', 'PRO', 'PREMIUM')")
	})
}
