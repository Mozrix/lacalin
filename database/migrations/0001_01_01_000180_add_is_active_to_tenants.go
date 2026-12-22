package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addIsActiveToTenants records whether a tenant may use the platform, so the
// super admin can suspend an account without deleting its data.
func addIsActiveToTenants(ctx context.Context) error {
	return schema.Alter(ctx, "tenants", func(table *schema.Blueprint) {
		table.Boolean("is_active").Default(true)
	})
}
