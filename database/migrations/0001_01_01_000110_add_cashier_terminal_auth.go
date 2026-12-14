package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// addCashierTerminalAuth adds the two-layer POS sign-in: an owner-held terminal
// token per tenant, and a six-digit PIN per cashier, plus the order attribution
// that lets the owner see a cashier's activity.
func addCashierTerminalAuth(ctx context.Context) error {
	if _, err := db.Exec(ctx, "alter table users alter column email drop not null"); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, "alter table users alter column password_hash drop not null"); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "tenants", func(table *schema.Blueprint) {
		table.Text("pos_terminal_token_hash").Nullable().Unique()
		table.Timestamp("pos_terminal_token_updated_at").Nullable()
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("cashier_code").Length(16).Nullable()
		table.Text("pin_hash").Nullable()
		table.Integer("pin_failed_attempts").Default(0)
		table.Timestamp("pin_locked_until").Nullable()
		table.Unique("tenant_id", "cashier_code")
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "orders", func(table *schema.Blueprint) {
		table.ForeignUUID("cashier_id").Nullable().References("users").NullOnDelete()
		table.Index("tenant_id", "cashier_id", "ordered_at")
	})
}
