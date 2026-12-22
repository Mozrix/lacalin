package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addRememberTokenToUsers adds the token the session guard rotates on login and
// logout, which ends a user's remembered sessions on every device.
func addRememberTokenToUsers(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.RememberToken()
	})
}
