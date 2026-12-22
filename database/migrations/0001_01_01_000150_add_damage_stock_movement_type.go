package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addDamageStockMovementType lets the cashier ledger record spoilage and spills
// (Rusak / Tumpah) beside sales, voids, restocks, and opnames.
func addDamageStockMovementType(ctx context.Context) error {
	return schema.Alter(ctx, "stock_movements", func(table *schema.Blueprint) {
		table.DropCheck("stock_movements_reference_type_check")
		table.Check("stock_movements_reference_type_check",
			"reference_type in ('ORDER_SALE', 'ORDER_VOID', 'RESTOCK', 'OPNAME', 'DAMAGE')")
	})
}
