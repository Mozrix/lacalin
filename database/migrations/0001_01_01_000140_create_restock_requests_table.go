package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createRestockRequestsTable stores a cashier's restock request so the owner
// sees it in the warehouse report before approving a purchase.
func createRestockRequestsTable(ctx context.Context) error {
	return schema.Create(ctx, "restock_requests", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("tenant_id").References("tenants").CascadeOnDelete()
		table.ForeignUUID("raw_material_id").References("raw_materials").CascadeOnDelete()
		table.ForeignUUID("requested_by").Nullable().References("users").NullOnDelete()
		table.Decimal("requested_qty", 12, 2)
		table.String("urgency").Length(16).Default("NORMAL")
		table.String("note").Length(255).Nullable()
		table.String("status").Length(16).Default("PENDING")
		table.Timestamp("created_at").UseCurrent()

		table.Check("restock_requests_urgency_check", "urgency in ('LOW', 'NORMAL', 'HIGH', 'URGENT')")
		table.Check("restock_requests_status_check", "status in ('PENDING', 'FULFILLED', 'REJECTED')")
		table.Index("tenant_id", "status", "created_at")
	})
}
