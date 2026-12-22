package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addPaymentMethodToOrders records how a sale was settled, so the cashier's shift
// summary can split the drawer cash from QRIS, debit, and transfer takings.
func addPaymentMethodToOrders(ctx context.Context) error {
	return schema.Alter(ctx, "orders", func(table *schema.Blueprint) {
		table.String("payment_method").Length(16).Default("CASH")
		table.Decimal("cash_received", 12, 2).Nullable()
		table.Check("orders_payment_method_check", "payment_method in ('CASH', 'QRIS', 'DEBIT', 'TRANSFER', 'OTHER')")
	})
}
