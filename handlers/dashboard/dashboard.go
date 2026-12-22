// Package dashboard renders the owner's business overview: the period's profit,
// the materials that need restocking, and the newest orders.
package dashboard

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/authn"
	"app/models"
	"app/services"
)

const (
	alertLimit = 3
	orderLimit = 3
)

// Page renders the dashboard. A holder whose plan lacks the finance capability
// is sent to the page their plan unlocks instead of a dead end.
func Page(r *web.Request) *web.Response {
	account := services.AccountFor(r, models.CurrentUser(r), authn.CurrentTenant(r))
	if !account.Plan.ViewFinance {
		return web.Redirect(account.Plan.HomePath())
	}

	start, end, err := services.ParseRange(date.Now(r), "", "")
	if err != nil {
		return web.Fail(err)
	}

	finance, err := services.BuildFinanceReport(r, account.Tenant.ID, account.Tenant.PPHFinalPct, start, end)
	if err != nil {
		return web.Fail(err)
	}

	alerts, err := services.MaterialsBelowAlert(r, account.Tenant.ID, alertLimit)
	if err != nil {
		return web.Fail(err)
	}

	orders, err := services.RecentOrders(r, account.Tenant.ID, orderLimit)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Owner/Dashboard", inertia.Props{
		"finance": finance,
		"alerts":  alerts,
		"orders":  orders,
	})
}
