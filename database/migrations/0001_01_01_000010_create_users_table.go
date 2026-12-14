package migrations

import (
	"context"

	"go.laravel.com/schema"
	"go.laravel.com/session"
)

func createUsersTable(ctx context.Context) error {
	err := schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("tenant_id").References("tenants").CascadeOnDelete()
		table.String("full_name").Length(120)
		table.String("email").Length(150).Unique()
		table.Text("password_hash")
		table.String("role").Length(16).Default("OWNER")
		table.Boolean("is_active").Default(true)
		table.Timestamp("created_at").UseCurrent()

		table.Check("users_role_check", "role in ('SUPER_ADMIN', 'OWNER', 'CASHIER')")
	})
	if err != nil {
		return err
	}

	return session.CreateTable(ctx)
}
