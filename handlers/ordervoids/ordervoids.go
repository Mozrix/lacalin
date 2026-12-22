// Package ordervoids cancels a completed order and returns its ingredients to
// stock.
package ordervoids

import (
	"net/http"
	"uuid"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/authn"
	"app/models"
)

// Store cancels the order and answers with its cancelled state.
func Store(r *web.Request) *web.Response {
	order, guard := voidOrder(r)
	if guard != nil {
		return guard
	}

	return web.JSON(order)
}

// StorePage cancels the order from the history page.
func StorePage(r *web.Request) *web.Response {
	order, guard := voidOrder(r)
	if guard != nil {
		return guard
	}

	inertia.Flash(r, "success", "Pesanan "+order.OrderNumber+" dibatalkan dan stok bahan dikembalikan.")

	return web.Back()
}

func voidOrder(r *web.Request) (models.Order, *web.Response) {
	tenant := authn.CurrentTenant(r)

	orderID, err := uuid.Parse(r.PathValue("order"))
	if err != nil {
		return models.Order{}, web.Abort(http.StatusNotFound)
	}

	order, err := actions.Void(r, tenant.ID, orderID)
	if err != nil {
		return models.Order{}, web.Fail(err)
	}

	return order, nil
}
