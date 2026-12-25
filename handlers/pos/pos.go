// Package pos renders the cashier's point of sale and its shift lock screen.
package pos

import (
	"errors"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/authn"
	"app/models"
	"app/services"
)

// shiftLockKey marks the session as locked: the cashier is signed in but the
// POS stays shut until their own PIN is entered again.
const shiftLockKey = "shift_locked"

// receiptSeenKey remembers the settled order whose receipt the POS page has
// already handed over, so the popup never reopens on a later visit.
const receiptSeenKey = "pos_receipt_seen"

// Page renders the POS with the tenant's menu, its live derived stock, and the
// QRIS payment panel's state so a reload keeps the charge on screen.
func Page(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	products, err := services.ProductsWithStock(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	payment, err := services.POSPaymentStatus(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	qrisConfigured, err := actions.QRISConfigured(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	// The receipt belongs to the sale that just settled: hand it over once in
	// the flash and keep it out of the persistent prop, so a reload, leaving
	// for another screen, or browser history never reopens it.
	if payment.Receipt != nil {
		orderID := payment.Receipt.Order.ID.String()
		seen, _ := r.Session().Value[string](receiptSeenKey)
		if seen != orderID {
			inertia.Flash(r, "receipt", payment.Receipt)
			r.Session().Put(receiptSeenKey, orderID)
		}
		payment.Receipt = nil
	}

	return inertia.Render("Cashier/Pos", inertia.Props{
		"products":        products,
		"payment":         payment,
		"qris_configured": qrisConfigured,
	})
}

// Lock renders the shift lock screen and marks the session as locked, so typing
// a cashier URL while locked sends the browser back here. An owner never locks
// the terminal: there is no PIN to unlock with and the POS stays open for them.
func Lock(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || user.Role != models.RoleCashier {
		return web.Redirect("/cashier")
	}

	if r.HasSession() {
		r.Session().Put(shiftLockKey, true)
	}

	return inertia.Render("Cashier/Lock")
}

// ShiftLocked keeps a locked shift off the cashier screens: the session is
// still signed in, so only the PIN screen may be reached until Unlock clears it.
// Owners skip the lock entirely, since they hold no PIN.
type ShiftLocked struct{}

func (ShiftLocked) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || user.Role != models.RoleCashier {
		return next(r)
	}

	if r.HasSession() {
		if locked, ok := r.Session().Value[bool](shiftLockKey); ok && locked {
			return web.Redirect("/cashier/lock")
		}
	}

	return next(r)
}

type unlockForm struct {
	PIN string `json:"pin"`
}

func (f *unlockForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PIN, rule.Required, rule.Regex(`^\d{6}$`)),
	)
}

// Unlock re-checks the signed-in cashier's own PIN before the POS opens again,
// so a locked screen is not reopened by any six digits. A wrong PIN answers on
// the pin field and counts toward the same lockout as the terminal sign-in.
func Unlock(r *web.Request) *web.Response {
	form, err := r.Validate[unlockForm]()
	if err != nil {
		return web.Fail(err)
	}

	cashier := models.CurrentUser(r)
	tenant := authn.CurrentTenant(r)
	if cashier == nil || tenant == nil {
		return web.Abort(http.StatusUnauthorized)
	}
	if cashier.Role != models.RoleCashier {
		return web.Abortf(http.StatusForbidden, "Hanya akun kasir yang membuka kunci terminal dengan PIN.")
	}

	_, err = actions.AuthenticateCashierPIN(r, tenant.ID, cashier.ID, form.PIN)
	if err != nil {
		var rejected actions.CashierPINRejected
		var locked actions.CashierLocked
		if errors.As(err, &rejected) || errors.As(err, &locked) {
			return web.Invalid("pin", err.Error())
		}

		return web.Fail(err)
	}

	if r.HasSession() {
		r.Session().Forget(shiftLockKey)
	}

	return web.Redirect("/cashier")
}
