// Package devicepairings issues one-time QR pairing codes that link an Android
// cashier phone with an INGEST_ONLY scoped token (Premium only).
package devicepairings

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/authn"
	"app/models"
	"app/support/scope"
	"app/support/token"
)

const pairingTTL = 5 * time.Minute

type StorePairing struct {
	DeviceName string `json:"device_name"`
}

func (f *StorePairing) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DeviceName, rule.Required, rule.Max(120)),
	)
}

// Index lists the tenant's paired devices.
func Index(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	pairings, err := model.Query[models.DevicePairing]().WhereEq("tenant_id", tenant.ID).Latest("expires_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(pairings)
}

// Store mints a pairing code and returns its plaintext ingest token once.
func Store(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	form, err := r.Validate[StorePairing]()
	if err != nil {
		return web.Fail(err)
	}

	code, err := token.Random(6)
	if err != nil {
		return web.Fail(err)
	}

	raw, err := token.Random(32)
	if err != nil {
		return web.Fail(err)
	}

	pairing := models.DevicePairing{
		TenantID:    tenant.ID,
		DeviceName:  form.DeviceName,
		PairingCode: code,
		TokenHash:   token.Hash(raw),
		ExpiresAt:   date.Now(r).Add(pairingTTL),
	}
	if err := model.Create(r, &pairing); err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]any{
		"pairing": pairing,
		"token":   raw,
		"scope":   models.ScopeIngestOnly,
	})
}

// Destroy revokes a paired device.
func Destroy(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	pairing, err := scope.Route[models.DevicePairing](r, tenant.ID, "id")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &pairing, db.Values{"is_revoked": true}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(pairing)
}
