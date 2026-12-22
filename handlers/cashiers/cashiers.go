// Package cashiers lets an owner manage the shop's cashier accounts, each of
// which signs in at the POS with a six-digit PIN.
package cashiers

import (
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/authn"
	"app/models"
	"app/services"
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

	summaries, err := services.Cashiers(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	return api.OK(map[string]any{"cashiers": summaries})
}

// Page renders the cashier accounts with today's activity.
func Page(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	cashiers, err := services.Cashiers(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Owner/AksesKasir", inertia.Props{"cashiers": cashiers})
}

// Store adds a cashier who can immediately sign in with the given PIN.
func Store(r *web.Request) *web.Response {
	summary, guard := storeCashier(r)
	if guard != nil {
		return guard
	}

	return api.Created(summary)
}

// StorePage adds a cashier from the owner's form.
func StorePage(r *web.Request) *web.Response {
	summary, guard := storeCashier(r)
	if guard != nil {
		return guard
	}

	inertia.Flash(r, "success", "Kasir "+summary.FullName+" ditambahkan.")

	return web.Back()
}

func storeCashier(r *web.Request) (services.CashierSummary, *web.Response) {
	tenant := authn.CurrentTenant(r)

	form, err := r.Validate[StoreCashier]()
	if err != nil {
		return services.CashierSummary{}, web.Fail(err)
	}

	cashier, err := actions.CreateCashier(r, tenant.ID, actions.CashierInput{
		FullName:    form.FullName,
		CashierCode: form.CashierCode,
		PIN:         form.PIN,
	})
	if db.IsUniqueViolation(err) {
		return services.CashierSummary{}, web.Invalid("cashier_code", "Kode kasir sudah dipakai.")
	}
	if err != nil {
		return services.CashierSummary{}, web.Fail(err)
	}

	summary, err := services.CashierSummaryOf(r, cashier)
	if err != nil {
		return services.CashierSummary{}, web.Fail(err)
	}

	return summary, nil
}

// Update edits a cashier's profile, active flag, or PIN inside the owner's
// tenant only.
func Update(r *web.Request) *web.Response {
	summary, guard := updateCashier(r)
	if guard != nil {
		return guard
	}

	return api.OK(summary)
}

// UpdatePage edits a cashier from the owner's form.
func UpdatePage(r *web.Request) *web.Response {
	summary, guard := updateCashier(r)
	if guard != nil {
		return guard
	}

	inertia.Flash(r, "success", "Data kasir "+summary.FullName+" disimpan.")

	return web.Back()
}

func updateCashier(r *web.Request) (services.CashierSummary, *web.Response) {
	tenant := authn.CurrentTenant(r)

	form, err := r.Validate[UpdateCashier]()
	if err != nil {
		return services.CashierSummary{}, web.Fail(err)
	}

	cashier, err := scoped(r, tenant.ID)
	if err != nil {
		return services.CashierSummary{}, web.Fail(err)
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
			return services.CashierSummary{}, web.Invalid("cashier_code", "Kode kasir sudah dipakai.")
		}

		return services.CashierSummary{}, web.Fail(err)
	}

	summary, err := services.CashierSummaryOf(r, cashier)
	if err != nil {
		return services.CashierSummary{}, web.Fail(err)
	}

	return summary, nil
}

// Destroy removes a cashier who never recorded a sale, or deactivates one who
// did so the order history keeps its attribution.
func Destroy(r *web.Request) *web.Response {
	cashier, deactivated, guard := destroyCashier(r)
	if guard != nil {
		return guard
	}

	return api.OK(map[string]any{
		"id":          cashier.ID,
		"deactivated": deactivated,
	})
}

// DestroyPage removes or deactivates a cashier from the owner's form.
func DestroyPage(r *web.Request) *web.Response {
	cashier, deactivated, guard := destroyCashier(r)
	if guard != nil {
		return guard
	}

	message := "Kasir " + cashier.FullName + " dihapus."
	if deactivated {
		message = "Kasir " + cashier.FullName + " dinonaktifkan agar riwayat penjualannya tetap tercatat."
	}

	inertia.Flash(r, "success", message)

	return web.Back()
}

func destroyCashier(r *web.Request) (models.User, bool, *web.Response) {
	tenant := authn.CurrentTenant(r)

	cashier, err := scoped(r, tenant.ID)
	if err != nil {
		return models.User{}, false, web.Fail(err)
	}

	deactivated, err := actions.DeleteCashier(r, &cashier)
	if err != nil {
		return models.User{}, false, web.Fail(err)
	}

	return cashier, deactivated, nil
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
