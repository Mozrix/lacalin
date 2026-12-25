// Package settings manages the shop profile, taxes, and ojol commission rates.
package settings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/authn"
	"app/services"
)

type UpdateSettings struct {
	BusinessName            validation.Sometimes[string]          `json:"business_name"`
	PB1TaxPct               validation.Sometimes[numeric.Decimal] `json:"pb1_tax_pct"`
	PPHFinalPct             validation.Sometimes[numeric.Decimal] `json:"pph_final_pct"`
	GoFoodCommissionPct     validation.Sometimes[numeric.Decimal] `json:"gofood_commission_pct"`
	GrabFoodCommissionPct   validation.Sometimes[numeric.Decimal] `json:"grabfood_commission_pct"`
	ShopeeFoodCommissionPct validation.Sometimes[numeric.Decimal] `json:"shopeefood_commission_pct"`
}

func (f *UpdateSettings) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.BusinessName, rule.Max(150)),
		rule.Field(&f.PB1TaxPct, rule.Min(0), rule.Max(100)),
		rule.Field(&f.PPHFinalPct, rule.Min(0), rule.Max(100)),
		rule.Field(&f.GoFoodCommissionPct, rule.Min(0), rule.Max(100)),
		rule.Field(&f.GrabFoodCommissionPct, rule.Min(0), rule.Max(100)),
		rule.Field(&f.ShopeeFoodCommissionPct, rule.Min(0), rule.Max(100)),
	)
}

// Show returns the current tenant's settings and subscription status.
func Show(r *web.Request) *web.Response {
	return web.JSON(authn.CurrentTenant(r))
}

// Update edits tax and commission rates; historic orders keep their own amounts.
func Update(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	form, err := r.Validate[UpdateSettings]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdateShopSettings(r, tenant, shopSettings(form)); err != nil {
		return web.Fail(err)
	}

	return web.JSON(tenant)
}

func shopSettings(form UpdateSettings) actions.ShopSettings {
	update := actions.ShopSettings{}
	if value, ok := form.BusinessName.Get(); ok {
		update.BusinessName = &value
	}
	if value, ok := form.PB1TaxPct.Get(); ok {
		update.PB1TaxPct = &value
	}
	if value, ok := form.PPHFinalPct.Get(); ok {
		update.PPHFinalPct = &value
	}
	if value, ok := form.GoFoodCommissionPct.Get(); ok {
		update.GoFoodCommissionPct = &value
	}
	if value, ok := form.GrabFoodCommissionPct.Get(); ok {
		update.GrabFoodCommissionPct = &value
	}
	if value, ok := form.ShopeeFoodCommissionPct.Get(); ok {
		update.ShopeeFoodCommissionPct = &value
	}

	return update
}

// Page renders the shop profile, its taxes, its subscription state, and the
// QRIS payment card, which needs the merchant name and listener state but never
// the listener token itself.
func Page(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	qris, err := services.ReadPaymentConfig(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	billing, err := services.PendingSubscription(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Owner/Pengaturan", inertia.Props{
		"tenant":      tenant,
		"qris_config": qris,
		"billing":     map[string]any{"intent": billing},
	})
}

// LanggananPage renders the shop's own billing screen: the current plan and the
// QRIS invoice that extends it. The pending invoice rides along so the redirect
// after opening one lands on the page with the QR panel ready to poll.
func LanggananPage(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	intent, err := services.PendingSubscription(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Owner/Langganan", inertia.Props{
		"tenant":  tenant,
		"billing": map[string]any{"intent": intent},
	})
}

// PremiumPage renders the paired cashier phones the Premium plan unlocks.
func PremiumPage(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	pairings, err := services.Pairings(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Owner/PengaturanPremium", inertia.Props{
		"tenant":   tenant,
		"pairings": pairings,
	})
}

// UpdatePage edits the shop profile from the settings form.
func UpdatePage(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	form, err := r.Validate[UpdateSettings]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdateShopSettings(r, tenant, shopSettings(form)); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Pengaturan toko disimpan.")

	return web.Back()
}
