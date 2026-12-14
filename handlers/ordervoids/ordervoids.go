// Package ordervoids cancels a completed order and returns its ingredients to
// stock.
package ordervoids

import (
	"net/http"
	"uuid"

	"go.laravel.com/web"

	"app/actions"
	"app/handlers/authn"
)

func Store(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	orderID, err := uuid.Parse(r.PathValue("order"))
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	order, err := actions.Void(r, tenant.ID, orderID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(order)
}
