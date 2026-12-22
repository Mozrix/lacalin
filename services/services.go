// Package services holds the read models, queries, and resolved views shared by
// the JSON API handlers and the Inertia page handlers, so one business rule has
// one home. Multi-step writes live in package actions.
package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct{}

func New(env *config.Env, app *laravel.App) Services {
	return Services{}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
