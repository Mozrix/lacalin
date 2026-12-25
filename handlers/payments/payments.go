// Package payments exposes the QRIS payment flow at the counter: open a charge,
// poll its status, and confirm it by hand when the listener misses a payment.
package payments

import (
	"errors"
	"net/http"
	"strings"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/authn"
	"app/models"
	"app/services"
	"app/support/api"
)

// storeForm is the cart total the cashier wants to charge.
type storeForm struct {
	Amount numeric.Decimal `json:"amount"`
}

func (f *storeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Amount, rule.Required, rule.Min(1)),
	)
}

// qrisCartForm is the counter cart the session route charges. There is no amount
// field: the total is recomputed from the catalogue, so a tampered total cannot
// open a cheaper QR.
type qrisCartForm struct {
	Channel           models.Channel `json:"channel"`
	ServiceIdentifier *string        `json:"service_identifier"`
	Items             []cartLine     `json:"items"`
}

type cartLine struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

func (f *qrisCartForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Channel, rule.Required, rule.In(
			models.ChannelDineIn, models.ChannelTakeaway,
			models.ChannelGoFood, models.ChannelGrabFood, models.ChannelShopeeFood,
		)),
		rule.Field(&f.Items, rule.List),
	)
}

// Current answers the POS with the tenant's static sticker, its auto-verify flag
// and the charge most recently opened, so a page reload keeps the QR on screen.
func Current(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	status, err := services.POSPaymentStatus(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	return api.OK(status)
}

// StoreQRIS converts the shop's static sticker into a dynamic payload for the
// cart total plus a unique code, and opens a pending charge for it.
func StoreQRIS(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	form, err := r.Validate[storeForm]()
	if err != nil {
		return web.Fail(err)
	}

	intent, err := actions.OpenIntent(r, tenant.ID, form.Amount)
	if err != nil {
		return web.Fail(err)
	}

	return api.Created(map[string]any{"intent": intent})
}

// Confirm settles a charge the cashier saw paid, the manual fallback when the
// owner's listener is offline or the auto-match missed the transfer.
func Confirm(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	intent, err := model.Query[models.PaymentIntent]().
		WhereEq("tenant_id", tenant.ID).
		WhereEq("type", models.IntentPOS).
		FromRoute(r, "id")
	if db.IsNotFound(err) {
		return api.NotFound("Tagihan QRIS tidak ditemukan.")
	}
	if err != nil {
		return web.Fail(err)
	}

	settled, err := actions.ConfirmIntent(r, tenant.ID, intent.ID)
	if errors.Is(err, actions.ErrIntentNotPending) {
		return api.Conflict(actions.ErrIntentNotPending.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	return api.OK(map[string]any{"intent": settled})
}

// CurrentStatus answers the POS polling loop on the session route, so the browser
// keeps its cookie and CSRF instead of reaching for the stateless API surface.
func CurrentStatus(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	status, err := services.POSPaymentStatus(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"status": "success", "data": status})
}

// OpenIntentPage charges the counter from the session route: the cart is priced
// from the database, written as a PENDING_PAYMENT draft, and a pending charge with
// its dynamic QRIS payload is opened for it. The cashier's own amount is ignored.
// It answers the Inertia visit with a redirect, so the refreshed page carries the
// new charge as its payment prop and the QR dialog opens on it.
func OpenIntentPage(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	form, err := r.Validate[qrisCartForm]()
	if err != nil {
		return web.Fail(err)
	}

	lines, buildErr := cartLines(form.Items)
	if buildErr != nil {
		return web.Invalid("items", buildErr.Error())
	}

	// Check the sticker before the draft order is written, so an unconfigured
	// shop gets a field error and never a stray PENDING_PAYMENT order.
	configured, err := actions.QRISConfigured(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}
	if !configured {
		return web.Invalid("items", actions.ErrPaymentConfigMissing.Error())
	}

	user := models.CurrentUser(r)

	draft, err := actions.OpenDraftOrder(r, tenant, actions.CheckoutInput{
		CashierID:         cashierID(user),
		Channel:           form.Channel,
		ServiceIdentifier: trimToNil(form.ServiceIdentifier),
		PaymentMethod:     models.PaymentQRIS,
		Lines:             lines,
	})
	if err != nil {
		if errors.Is(err, actions.ErrUniqueCodeExhausted) {
			return web.Invalid("items", err.Error())
		}

		return web.Fail(err)
	}

	intent, err := actions.OpenIntentForOrder(r, tenant.ID, draft.Order.ID, draft.BaseTotal)
	if errors.Is(err, actions.ErrPaymentConfigMissing) {
		return web.Invalid("items", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Tagihan QRIS "+draft.Order.OrderNumber+" sebesar "+intent.FinalAmount.String()+" dibuka.")

	return web.Redirect("/cashier")
}

// ConfirmPage settles the charge the cashier saw paid. A charge already settled
// by the listener is refused the same way a second confirm is, without cutting
// the stock a second time.
func ConfirmPage(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	intent, ok := intentFromRoute(r, tenant.ID)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	settled, err := actions.ConfirmIntent(r, tenant.ID, intent.ID)
	if errors.Is(err, actions.ErrIntentNotPending) {
		return web.Invalid("intent", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Pembayaran QRIS "+settled.FinalAmount.String()+" diterima.")

	return web.Redirect("/cashier")
}

// CancelPage closes a charge the buyer walked away from and cancels its draft
// order. Cancelling a settled charge is refused.
func CancelPage(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	intent, ok := intentFromRoute(r, tenant.ID)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	if _, err := actions.CancelIntent(r, tenant.ID, intent.ID); err != nil {
		if errors.Is(err, actions.ErrIntentNotPending) {
			return web.Invalid("intent", err.Error())
		}

		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Tagihan QRIS dibatalkan.")

	return web.Redirect("/cashier")
}

// intentFromRoute loads the charge named on the route inside the caller's tenant,
// so another shop's charge is a 404 rather than a leak.
func intentFromRoute(r *web.Request, tenantID uuid.UUID) (models.PaymentIntent, bool) {
	intent, err := model.Query[models.PaymentIntent]().
		WhereEq("tenant_id", tenantID).
		WhereEq("type", models.IntentPOS).
		FromRoute(r, "id")
	if db.IsNotFound(err) {
		return models.PaymentIntent{}, false
	}
	if err != nil {
		return models.PaymentIntent{}, false
	}

	return intent, true
}

// cartLines parses the posted cart into product lines, rejecting anything that is
// not a positive quantity of a real product id.
func cartLines(items []cartLine) ([]actions.Line, error) {
	if len(items) == 0 {
		return nil, actions.EmptyCartError{}
	}

	lines := make([]actions.Line, 0, len(items))
	for _, item := range items {
		productID, err := uuid.Parse(item.ProductID)
		if err != nil {
			return nil, errCartLineInvalid
		}
		if item.Quantity <= 0 {
			return nil, errCartQuantityInvalid
		}

		lines = append(lines, actions.Line{ProductID: productID, Quantity: item.Quantity})
	}

	return lines, nil
}

var (
	errCartLineInvalid     = errors.New("Item keranjang tidak valid.")
	errCartQuantityInvalid = errors.New("Jumlah item harus lebih dari 0.")
)

func cashierID(user *models.User) *uuid.UUID {
	if user == nil {
		return nil
	}

	return &user.ID
}

func trimToNil(value *string) *string {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil
	}

	return value
}
