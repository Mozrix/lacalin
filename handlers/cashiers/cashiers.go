// Package cashiers lets an owner manage the shop's cashier accounts, each of
// which signs in at the POS with a six-digit PIN.
package cashiers

import (
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/authn"
	"app/models"
	"app/support/api"
)

type StoreCashier struct {
	FullName    string `json:"full_name"`
	CashierCode string `json:"cashier_code"`
	PIN         string `json:"pin"`
}

func (f *StoreCashier) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.FullName, rule.Required, rule.Max(120)),
		rule.Field(&f.CashierCode, rule.Required, rule.Regex(`^[A-Za-z0-9_-]{1,16}$`)),
		rule.Field(&f.PIN, rule.Required, rule.Regex(`^\d{6}$`)),
	)
}

type UpdateCashier struct {
	FullName    validation.Sometimes[string] `json:"full_name"`
	CashierCode validation.Sometimes[string] `json:"cashier_code"`
	IsActive    validation.Sometimes[bool]   `json:"is_active"`
	PIN         validation.Sometimes[string] `json:"pin"`
}

func (f *UpdateCashier) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.FullName, rule.Required, rule.Max(120)),
		rule.Field(&f.CashierCode, rule.Required, rule.Regex(`^[A-Za-z0-9_-]{1,16}$`)),
		rule.Field(&f.PIN, rule.Regex(`^\d{6}$`)),
	)
}

// Index lists the tenant's cashiers with today's transaction count and PIN
// lock state.
func Index(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	summaries, err := actions.ListCashiers(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	return api.OK(map[string]any{"cashiers": summaries})
}

// Store adds a cashier who can immediately sign in with the given PIN.
func Store(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	form, err := r.Validate[StoreCashier]()
	if err != nil {
		return web.Fail(err)
	}

	cashier, err := actions.CreateCashier(r, tenant.ID, actions.CashierInput{
		FullName:    form.FullName,
		CashierCode: form.CashierCode,
		PIN:         form.PIN,
	})
	if db.IsUniqueViolation(err) {
		return web.Invalid("cashier_code", "Kode kasir sudah dipakai.")
	}
	if err != nil {
		return web.Fail(err)
	}

	summary, err := actions.Summarize(r, cashier)
	if err != nil {
		return web.Fail(err)
	}

	return api.Created(summary)
}

// Update edits a cashier's profile, active flag, or PIN inside the owner's
// tenant only.
func Update(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	form, err := r.Validate[UpdateCashier]()
	if err != nil {
		return web.Fail(err)
	}

	cashier, err := scoped(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	update := actions.CashierUpdate{}
	if value, ok := form.FullName.Get(); ok {
		update.FullName = &value
	}
	if value, ok := form.CashierCode.Get(); ok {
		update.CashierCode = &value
	}
	if value, ok := form.IsActive.Get(); ok {
		update.IsActive = &value
	}
	if value, ok := form.PIN.Get(); ok && value != "" {
		update.PIN = &value
	}

	if err := actions.UpdateCashier(r, &cashier, update); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("cashier_code", "Kode kasir sudah dipakai.")
		}

		return web.Fail(err)
	}

	summary, err := actions.Summarize(r, cashier)
	if err != nil {
		return web.Fail(err)
	}

	return api.OK(summary)
}

// Destroy removes a cashier who never recorded a sale, or deactivates one who
// did so the order history keeps its attribution.
func Destroy(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	cashier, err := scoped(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	deactivated, err := actions.DeleteCashier(r, &cashier)
	if err != nil {
		return web.Fail(err)
	}

	return api.OK(map[string]any{
		"id":          cashier.ID,
		"deactivated": deactivated,
	})
}

func scoped(r *web.Request, tenantID uuid.UUID) (models.User, error) {
	cashier, err := model.Query[models.User]().
		WhereEq("tenant_id", tenantID).
		WhereEq("role", models.RoleCashier).
		FromRoute(r, "id")
	if err != nil {
		return models.User{}, err
	}

	return cashier, nil
}
