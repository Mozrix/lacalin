// Package paymentconfigs lets an owner save their shop's static QRIS sticker and
// manage the listener token their Android phone signs webhooks with.
package paymentconfigs

import (
	"errors"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/authn"
	"app/support/api"
)

type storeQRISForm struct {
	QRISRawString       string `json:"qris_raw_string"`
	IsAutoVerifyEnabled bool   `json:"is_auto_verify_enabled"`
}

func (f *storeQRISForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.QRISRawString, rule.Required, rule.Max(2000)),
		rule.Field(&f.IsAutoVerifyEnabled),
	)
}

type toggleForm struct {
	IsAutoVerifyEnabled bool `json:"is_auto_verify_enabled"`
}

func (f *toggleForm) Rules() validation.Rules {
	// Required rejects a false bool, which would make switching the toggle off
	// impossible; Present only demands the field be sent.
	return validation.For(f, rule.Field(&f.IsAutoVerifyEnabled, rule.Present))
}

// rotateTokenRequested reads the API's rotate_token flag. It is optional, so it
// is decoded by hand instead of failing the whole body when a client omits it.
func rotateTokenRequested(r *web.Request) bool {
	var input struct {
		RotateToken bool `json:"rotate_token"`
	}
	if err := r.BindInto(&input); err != nil {
		return false
	}

	return input.RotateToken
}

// Show answers what the settings page needs to render: the sticker's merchant
// name, the auto-verify flag, and whether a listener token is already stored.
// The token itself is never returned, because only its hash was kept.
func Show(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	config, err := actions.QRISConfig(r, tenant.ID)
	if errors.Is(err, actions.ErrPaymentConfigMissing) {
		return api.OK(map[string]any{"configured": false, "has_listener": false, "is_auto_verify_enabled": false})
	}
	if err != nil {
		return web.Fail(err)
	}

	return api.OK(map[string]any{
		"configured":             true,
		"merchant_name":          config.MerchantName,
		"has_listener":           config.HasListener(),
		"is_auto_verify_enabled": config.IsAutoVerifyEnabled,
		"updated_at":             config.UpdatedAt,
	})
}

// StoreQRIS validates and saves the shop's QRIS sticker. The listener token is
// echoed exactly once in the response, when it is first minted or rotated; the
// rotate_token flag keeps the API's behaviour of asking for a fresh token.
func StoreQRIS(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	form, err := r.Validate[storeQRISForm]()
	if err != nil {
		return web.Fail(err)
	}

	result, err := actions.SavePaymentConfig(r, tenant.ID, actions.PaymentConfigInput{
		QRISRawString:       form.QRISRawString,
		IsAutoVerifyEnabled: form.IsAutoVerifyEnabled,
	}, rotateTokenRequested(r))
	if err != nil {
		return web.Fail(err)
	}

	return api.OK(map[string]any{
		"configured":             true,
		"merchant_name":          result.Config.MerchantName,
		"is_auto_verify_enabled": result.Config.IsAutoVerifyEnabled,
		"listener_token":         result.ListenerToken,
	})
}

// StoreQRISPage saves the sticker from the settings form and flashes the listener
// token once, so the raw secret never lands in the page props.
func StoreQRISPage(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)
	if tenant == nil {
		return web.Fail(errTenantMissing)
	}

	form, err := r.Validate[storeQRISForm]()
	if err != nil {
		return web.Fail(err)
	}

	result, err := actions.SavePaymentConfig(r, tenant.ID, actions.PaymentConfigInput{
		QRISRawString:       form.QRISRawString,
		IsAutoVerifyEnabled: form.IsAutoVerifyEnabled,
	}, false)
	if err != nil {
		return web.Fail(err)
	}

	if result.ListenerToken != "" {
		inertia.Flash(r, "listener_token", result.ListenerToken)
	}
	inertia.Flash(r, "success", "QRIS toko disimpan.")

	return web.Back()
}

// RotateListenerTokenPage mints a new listener token and flashes it once. The
// old token stops working the moment it is stored, so the listener phone must be
// updated right away; the sticker and the toggle are left untouched.
//
// A shop with no sticker is redirected back with a flash error instead of an
// error response: the card is an Inertia visit, and a redirect keeps the page on
// screen with the reason rather than swapping in the error page.
func RotateListenerTokenPage(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)
	if tenant == nil {
		return web.Fail(errTenantMissing)
	}

	raw, err := actions.RotateListenerToken(r, tenant.ID)
	if errors.Is(err, actions.ErrQRISNotConfigured) {
		inertia.Flash(r, "error", "Simpan QRIS statis toko terlebih dahulu sebelum memutar token listener.")

		return web.Back()
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "listener_token", raw)
	inertia.Flash(r, "success", "Token listener berhasil diputar. Perbarui token pada perangkat listener.")

	return web.Back()
}

// AutoVerifyPage flips listener matching from the settings toggle sent as a
// form. It shares UpdateAutoVerify with the POST route, so both surfaces write
// the same single column and refuse a shop with no sticker.
func AutoVerifyPage(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)
	if tenant == nil {
		return web.Fail(errTenantMissing)
	}

	form, err := r.Validate[toggleForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdateAutoVerify(r, tenant.ID, form.IsAutoVerifyEnabled); err != nil {
		if errors.Is(err, actions.ErrQRISNotConfigured) {
			return web.Invalid("is_auto_verify_enabled", "Simpan QRIS statis toko terlebih dahulu.")
		}

		return web.Fail(err)
	}

	if form.IsAutoVerifyEnabled {
		inertia.Flash(r, "success", "Verifikasi otomatis QRIS diaktifkan.")
	} else {
		inertia.Flash(r, "success", "Verifikasi otomatis QRIS dinonaktifkan.")
	}

	return web.Back()
}

// UpdateAutoVerifyPage flips listener matching from the settings toggle. A shop
// with no sticker yet is refused, because matching has nothing to match against.
func UpdateAutoVerifyPage(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)
	if tenant == nil {
		return web.Fail(errTenantMissing)
	}

	form, err := r.Validate[toggleForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdateAutoVerify(r, tenant.ID, form.IsAutoVerifyEnabled); err != nil {
		if errors.Is(err, actions.ErrQRISNotConfigured) {
			return web.Invalid("is_auto_verify_enabled", "Simpan QRIS statis toko terlebih dahulu.")
		}

		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Pengaturan verifikasi otomatis diperbarui.")

	return web.Back()
}

// AutoVerify flips listener matching on or off without touching the sticker.
func AutoVerify(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)
	if tenant == nil {
		return web.Fail(errTenantMissing)
	}

	form, err := r.Validate[toggleForm]()
	if err != nil {
		return web.Fail(err)
	}

	config, err := actions.SetAutoVerify(r, tenant.ID, form.IsAutoVerifyEnabled)
	if err != nil {
		return web.Fail(err)
	}

	return api.OK(map[string]any{
		"is_auto_verify_enabled": config.IsAutoVerifyEnabled,
	})
}

var (
	// errTenantMissing fails closed on a request that reached a handler without a
	// resolved tenant, instead of dereferencing a nil pointer.
	errTenantMissing = web.Errorf(http.StatusUnauthorized, "Sesi toko tidak ditemukan. Masuk ulang untuk melanjutkan.")
)
