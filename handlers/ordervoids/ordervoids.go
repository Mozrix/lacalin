// Package ordervoids cancels a completed order and returns its ingredients to
// stock.
package ordervoids

import (
	"errors"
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
	order, err, guard := voidOrder(r)
	if guard != nil {
		return guard
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(order)
}

// StorePage cancels an unpaid draft from the history page. A settled sale is
// refused on the order field so the page shows why instead of a server error.
func StorePage(r *web.Request) *web.Response {
	order, err, guard := voidOrder(r)
	if guard != nil {
		return guard
	}
	if err != nil {
		if isRefusal(err) {
			return web.Invalid("order", err.Error())
		}

		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Pesanan "+order.OrderNumber+" dibatalkan.")

	return web.Back()
}

func voidOrder(r *web.Request) (models.Order, error, *web.Response) {
	tenant := authn.CurrentTenant(r)

	orderID, err := uuid.Parse(r.PathValue("order"))
	if err != nil {
		return models.Order{}, nil, web.Abort(http.StatusNotFound)
	}

	order, err := actions.Void(r, tenant.ID, orderID)

	return order, err, nil
}

// isRefusal reports the domain refusals the history page shows on the order
// field instead of as a server error.
func isRefusal(err error) bool {
	var notCancellable actions.OrderNotCancellableError
	var already actions.AlreadyVoidedError

	return errors.As(err, &notCancellable) || errors.As(err, &already)
}
