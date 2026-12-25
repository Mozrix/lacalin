package authn

import (
	"uuid"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/support/api"
)

type CashierPINLogin struct {
	TerminalToken string    `json:"terminal_token"`
	CashierID     uuid.UUID `json:"cashier_id"`
	PIN           string    `json:"pin"`
}

func (f *CashierPINLogin) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.TerminalToken, rule.Required),
		rule.Field(&f.CashierID, rule.Required),
		rule.Field(&f.PIN, rule.Required, rule.Regex(`^\d{6}$`)),
	)
}

// CashierPIN exchanges a shop's terminal token and a cashier's six-digit PIN for
// a shift token that expires after ten hours.
func CashierPIN(r *web.Request) *web.Response {
	form, err := r.Validate[CashierPINLogin]()
	if err != nil {
		return web.Fail(err)
	}

	tenant, err := actions.TenantForTerminalToken(r, form.TerminalToken)
	if err != nil {
		return web.Fail(err)
	}

	cashier, err := actions.AuthenticateCashierPIN(r, tenant.ID, form.CashierID, form.PIN)
	if err != nil {
		notePINRejected(r, err)

		return web.Fail(err)
	}
	if suspended(&tenant, &cashier) {
		return api.Forbidden(suspendedMessage)
	}

	signed, err := sessionToken(r, &cashier, &tenant, cashierSessionTTL)
	if err != nil {
		return web.Fail(err)
	}

	return api.OK(sessionResponse{
		Token:  signed,
		User:   cashier,
		Tenant: tenant,
		Plan:   resolvePlan(r, &cashier, &tenant),
	})
}
