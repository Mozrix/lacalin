package services

import (
	"context"

	"go.laravel.com/date"

	"app/models"
)

// Account is the signed-in view every page shares: the user, the shop, and the
// plan their role unlocks.
type Account struct {
	User   *models.User   `json:"user"`
	Tenant *models.Tenant `json:"tenant"`
	Plan   models.Plan    `json:"plan"`
}

// PlanFor resolves the tenant's tier together with the caller's role so every
// surface shows the same capabilities.
func PlanFor(ctx context.Context, user *models.User, tenant *models.Tenant) models.Plan {
	plan := tenant.ResolvePlan(date.Now(ctx))
	if user == nil {
		return plan
	}

	return plan.ForRole(user.Role)
}

// AccountFor composes the signed-in view for a request that already loaded its
// user and tenant.
func AccountFor(ctx context.Context, user *models.User, tenant *models.Tenant) Account {
	return Account{User: user, Tenant: tenant, Plan: PlanFor(ctx, user, tenant)}
}
