package authn

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// ShowLogin renders the owner sign-in page.
func ShowLogin(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login")
}

// StoreLogin signs an owner in with their email and password; a cashier holds no
// password and signs in at a terminal with a PIN instead.
func StoreLogin(r *web.Request) *web.Response {
	form, err := r.Validate[LoginForm]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return invalidCredentials()
	}
	if guard := passwordLoginGuard(user); guard != nil {
		return guard
	}

	tenant, err := model.Find[models.Tenant](r, user.TenantID)
	if err != nil {
		return web.Fail(err)
	}
	if suspended(&tenant, user) {
		return web.Invalid("email", suspendedMessage)
	}

	if err := auth.Login(r, user, false); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntended(homePath(user))
}

// ShowRegister renders the free-trial sign-up page.
func ShowRegister(r *web.Request) *web.Response {
	return inertia.Render("Auth/Register")
}

// StoreRegister creates a shop with its owner account and signs the owner in.
func StoreRegister(r *web.Request) *web.Response {
	form, err := r.Validate[RegisterForm]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	_, user, err := actions.RegisterTenant(r, actions.NewTenant{
		BusinessName: form.BusinessName,
		FullName:     form.FullName,
		Email:        form.Email,
		PasswordHash: hashed,
	})
	if db.IsUniqueViolation(err) {
		return web.Invalid("email", "Email sudah terdaftar.")
	}
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Akun berhasil dibuat. Uji coba Premium 14 hari sudah aktif.")

	return web.Redirect("/dashboard")
}

// DestroySession signs the current user out.
func DestroySession(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.Redirect("/login")
}

// StoreShift opens a cashier shift on a terminal: the shop's terminal token
// proves the device, the six-digit PIN proves the cashier, and the session keeps
// them signed in for the rest of the shift.
func StoreShift(r *web.Request) *web.Response {
	form, err := r.Validate[CashierPINLogin]()
	if err != nil {
		return web.Fail(err)
	}

	tenant, err := actions.TenantForTerminalToken(r, form.TerminalToken)
	if err != nil {
		var rejected actions.TerminalTokenRejected
		if errors.As(err, &rejected) {
			return web.Invalid("terminal_token", rejected.Error())
		}

		return web.Fail(err)
	}

	cashier, err := actions.AuthenticateCashierPIN(r, tenant.ID, form.CashierID, form.PIN)
	if err != nil {
		if pinRejected(err) {
			return web.Invalid("pin", err.Error())
		}

		return web.Fail(err)
	}
	if suspended(&tenant, &cashier) {
		return web.Invalid("terminal_token", suspendedMessage)
	}

	if err := auth.Login(r, &cashier, false); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Shift dibuka. Selamat bekerja, "+cashier.FullName+".")

	return web.Redirect("/cashier")
}

// pinRejected reports whether a sign-in failed because of the PIN itself, so the
// terminal shows the message on the PIN keypad instead of an error page.
func pinRejected(err error) bool {
	var rejected actions.CashierPINRejected
	if errors.As(err, &rejected) {
		return true
	}

	var locked actions.CashierLocked

	return errors.As(err, &locked)
}
