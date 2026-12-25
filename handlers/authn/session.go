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
	"app/services/security"
	"app/support/clientip"
)

// webSessionTTL is how long a browser sign-in stays listed as active before the
// console stops showing it. It matches the owner session lifetime the API uses.
const webSessionTTL = sessionTTL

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
		noteLoginFailed(r, form.Email)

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
	openWebSession(r, user, &tenant)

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

	tenant, user, err := actions.RegisterTenant(r, actions.NewTenant{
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
	openWebSession(r, &user, &tenant)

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
		notePINRejected(r, err)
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
	openWebSession(r, &cashier, &tenant)

	inertia.Flash(r, "success", "Shift dibuka. Selamat bekerja, "+cashier.FullName+".")

	return web.Redirect("/cashier")
}

// openWebSession records a browser sign-in so the admin console can list it and
// force-log it out. The session row is best effort: a failed write is reported
// but the sign-in still stands, because the browser session cookie is the
// credential here and it is already set.
func openWebSession(r *web.Request, user *models.User, tenant *models.Tenant) {
	id, err := security.OpenSession(r, security.NewSession{
		UserID:    user.ID,
		TenantID:  &tenant.ID,
		Role:      string(user.Role),
		IPAddress: clientip.FromRequest(r),
		UserAgent: userAgent(r),
		TTL:       webSessionTTL,
	})
	if err != nil {
		r.Report(err)

		return
	}

	stampWebSession(r, id)
}

// noteLoginFailed records a wrong email or password in the security trail.
func noteLoginFailed(r *web.Request, email string) {
	reportEvent(r, security.Event{
		Type:       models.SecurityLoginFailed,
		IPAddress:  clientip.FromRequest(r),
		Identifier: email,
		Path:       r.URL.Path,
		UserAgent:  userAgent(r),
	})
}

// notePINRejected records a failed or locked-out terminal PIN, so a run of
// guesses at one kiosk shows up as a suspicious source in the console.
func notePINRejected(r *web.Request, err error) {
	eventType := models.SecurityLoginFailed

	var locked actions.CashierLocked
	if errors.As(err, &locked) {
		eventType = models.SecurityPINLockout
	}

	reportEvent(r, security.Event{
		Type:      eventType,
		IPAddress: clientip.FromRequest(r),
		Path:      r.URL.Path,
		UserAgent: userAgent(r),
	})
}

// reportEvent writes a security event and reports the error rather than failing
// the request: an audit trail that cannot be written must never break a sign-in.
func reportEvent(r *web.Request, event security.Event) {
	if err := security.RecordEvent(r, event); err != nil {
		r.Report(err)
	}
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
