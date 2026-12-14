// Package settings manages the shop profile, taxes, and ojol commission rates.
package settings

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/authn"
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

	err = model.Update(r, tenant, db.Values{
		"business_name":             form.BusinessName,
		"pb1_tax_pct":               form.PB1TaxPct,
		"pph_final_pct":             form.PPHFinalPct,
		"gofood_commission_pct":     form.GoFoodCommissionPct,
		"grabfood_commission_pct":   form.GrabFoodCommissionPct,
		"shopeefood_commission_pct": form.ShopeeFoodCommissionPct,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(tenant)
}
