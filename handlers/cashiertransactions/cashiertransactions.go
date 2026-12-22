// Package cashiertransactions is the cashier's own shift history: it lists only
// the receipts the signed-in cashier recorded, split into the drawer cash and
// the cashless takings, and carries the lines the receipt panel reprints.
package cashiertransactions

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/authn"
	"app/models"
	"app/services"
)

// Page renders the cashier's shift summary and their own transactions with the
// receipt lines the preview panel prints.
func Page(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(http.StatusUnauthorized)
	}

	transactions, err := services.CashierTransactions(r, tenant.ID, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	summary, err := services.CashierShiftSummaryOf(r, tenant.ID, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Cashier/TransactionHistory", inertia.Props{
		"shift":        summary,
		"transactions": transactions,
	})
}
