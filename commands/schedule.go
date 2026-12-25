package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/actions"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()

	// A QRIS charge the buyer never paid holds a unique code until it lapses, so
	// the sweep retires expired charges every minute and frees the code again.
	s.Call("expire-payment-intents", expirePaymentIntents).EveryMinute().WithoutOverlapping()
}

// expirePaymentIntents flips every pending charge past its window to EXPIRED.
func expirePaymentIntents(ctx context.Context) error {
	_, err := actions.ExpireIntents(ctx)

	return err
}
