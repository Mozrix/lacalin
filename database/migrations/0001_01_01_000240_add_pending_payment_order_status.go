package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// addPendingPaymentOrderStatus lets a QRIS counter sale exist as a draft before
// the buyer pays. The draft carries no revenue and no stock movement; settling
// the charge flips it to COMPLETED, cancelling it flips it to CANCELLED.
//
// It also adds stock_short_at to payment_intents: a charge the listener settled
// while the shelf had run dry stays PAID (the money arrived) but records the
// moment the shortage was noticed so the owner can reconcile it.
func addPendingPaymentOrderStatus(ctx context.Context) error {
	if _, err := db.Exec(ctx, "alter table orders drop constraint if exists orders_status_check"); err != nil {
		return err
	}
	if _, err := db.Exec(ctx,
		"alter table orders add constraint orders_status_check check (status in ('COMPLETED', 'CANCELLED', 'NEEDS_MAPPING', 'PENDING_PAYMENT'))",
	); err != nil {
		return err
	}

	return schema.Alter(ctx, "payment_intents", func(table *schema.Blueprint) {
		table.Timestamp("stock_short_at").Nullable()
	})
}
