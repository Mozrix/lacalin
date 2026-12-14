// Package terminalinfo boots a POS terminal from its terminal token: the shop
// name and the active cashiers who may sign in with a PIN.
package terminalinfo

import (
	"uuid"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/api"
)

type cashierOption struct {
	ID          uuid.UUID `json:"id"`
	FullName    string    `json:"full_name"`
	CashierCode *string   `json:"cashier_code"`
}

// Show resolves the X-Terminal-Token header and lists the shop's active
// cashiers without any PIN material.
func Show(r *web.Request) *web.Response {
	tenant, err := actions.TenantForTerminalToken(r, r.Header.Get("X-Terminal-Token"))
	if err != nil {
		return web.Fail(err)
	}

	rows, err := model.Query[models.User]().
		WhereEq("tenant_id", tenant.ID).
		WhereEq("role", models.RoleCashier).
		WhereEq("is_active", true).
		OrderBy("full_name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	cashiers := make([]cashierOption, 0, len(rows))
	for _, cashier := range rows {
		cashiers = append(cashiers, cashierOption{
			ID:          cashier.ID,
			FullName:    cashier.FullName,
			CashierCode: cashier.CashierCode,
		})
	}

	return api.OK(map[string]any{
		"business_name": tenant.BusinessName,
		"cashiers":      cashiers,
	})
}
