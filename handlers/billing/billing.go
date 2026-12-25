// Package billing lets an owner pay for a Larisa plan: opening a QRIS invoice
// whose unique three-digit code settles the subscription once it is matched.
package billing

import (
	"errors"

	"go.laravel.com/inertia"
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

// Subscribe opens a QRIS invoice for the chosen plan on the stateless API. The
// price is the plan's own server-side price and the plan upgrades only once the
// listener matches the transfer.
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

// SubscribePage opens a subscription invoice from the browser session, so the
// owner pays with the cookie and CSRF the page already carries instead of the
// stateless bearer API. The plan price comes from the server, the QR is the
// platform's admin sticker, and the redirect lands on the billing page where
// the QR panel polls the invoice until the listener matches it.
func SubscribePage(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	form, err := r.Validate[subscribeForm]()
	if err != nil {
		return web.Fail(err)
	}

	invoice, err := actions.Subscribe(r, *tenant, models.SubscriptionTier(form.Plan))
	if errors.Is(err, actions.ErrPlanNotBillable) || errors.Is(err, actions.ErrBillingQRISMissing) {
		return web.Invalid("plan", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Tagihan langganan "+string(invoice.Plan)+" sebesar "+invoice.Price.String()+" dibuka.")
	// The invoice id rides the redirect so the panel opens on this visit only:
	// navigating away and back never reopens a stale QR.
	inertia.Flash(r, "billing_intent", invoice.Intent.ID.String())

	return web.Redirect("/langganan")
}

// StatusPage answers the billing panel's polling on the session route, so the
// browser keeps its cookie and CSRF while waiting for the invoice to settle.
func StatusPage(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	intent, err := services.PendingSubscription(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"status": "success", "data": map[string]any{"intent": intent}})
}
