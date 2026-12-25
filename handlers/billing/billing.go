// Package billing lets an owner pay for a Larisa plan: opening a QRIS invoice
// whose unique three-digit code settles the subscription once it is matched.
package billing

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/authn"
	"app/models"
	"app/services"
	"app/support/api"
)

type subscribeForm struct {
	Plan string `json:"plan"`
}

func (f *subscribeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Plan, rule.Required, rule.In(string(models.TierPro), string(models.TierPremium))),
	)
}

// Show answers the settings page with the tenant's plan, its expiry, and the
// recent invoices with any still payable.
func Show(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	overview, err := services.Overview(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	return api.OK(map[string]any{
		"tier":       tenant.SubscriptionTier,
		"expires_at": tenant.SubscriptionExpiresAt,
		"invoices":   overview.Invoices,
	})
}

// Subscribe opens a QRIS invoice for the chosen plan. The price carries a unique
// three-digit code, and the plan upgrades only once the listener matches it.
func Subscribe(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	form, err := r.Validate[subscribeForm]()
	if err != nil {
		return web.Fail(err)
	}

	invoice, err := actions.Subscribe(r, *tenant, models.SubscriptionTier(form.Plan))
	if err != nil {
		return web.Fail(err)
	}

	return api.Created(map[string]any{
		"intent":       invoice.Intent,
		"plan":         invoice.Plan,
		"price":        invoice.Price,
		"merchant":     invoice.Merchant,
		"dynamic_qris": invoice.DynamicQRIS,
	})
}
