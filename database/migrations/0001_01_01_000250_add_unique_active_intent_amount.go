package migrations

import (
	"context"

	"go.laravel.com/db"
)

// addUniqueActiveIntentAmount stops two open charges of the same shop from
// asking for the exact same rupiah amount. Two buyers paying the same figure at
// the same time would be indistinguishable to the notification listener, so the
// database refuses the second row and the allocator retries with the next code.
//
// The index is created only when absent, so running it twice is harmless.
func addUniqueActiveIntentAmount(ctx context.Context) error {
	if _, err := db.Exec(ctx, `create unique index if not exists payment_intents_active_amount_unique
on payment_intents (tenant_id, final_amount)
where type = 'POS' and status = 'PENDING'`); err != nil {
		return err
	}

	return nil
}
