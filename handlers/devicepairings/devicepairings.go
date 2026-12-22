// Package devicepairings issues one-time QR pairing codes that link an Android
// cashier phone with an INGEST_ONLY scoped token (Premium only).
package devicepairings

import (
	"net/http"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/authn"
	"app/models"
	"app/services"
	"app/support/token"
)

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

	pairings, err := services.Pairings(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(pairings)
}

// Store mints a pairing code and returns its plaintext ingest token once.
func Store(r *web.Request) *web.Response {
	pairing, guard := createPairing(r)
	if guard != nil {
		return guard
	}

	return web.Created(map[string]any{
		"pairing": pairing.Device,
		"token":   pairing.Token,
		"scope":   token.ScopeIngestOnly,
	})
}

// StorePage mints a pairing code from the premium settings form and flashes the
// one-time ingest token for the page to show.
func StorePage(r *web.Request) *web.Response {
	pairing, guard := createPairing(r)
	if guard != nil {
		return guard
	}

	inertia.Flash(r, "success", "Kode pairing "+pairing.Device.PairingCode+" siap dipindai.")
	inertia.Flash(r, "pairing_token", map[string]string{
		"device_name": pairing.Device.DeviceName,
		"token":       pairing.Token,
	})

	return web.Back()
}

func createPairing(r *web.Request) (actions.Pairing, *web.Response) {
	tenant := authn.CurrentTenant(r)

	form, err := r.Validate[StorePairing]()
	if err != nil {
		return actions.Pairing{}, web.Fail(err)
	}

	pairing, err := actions.CreatePairing(r, tenant.ID, form.DeviceName)
	if err != nil {
		return actions.Pairing{}, web.Fail(err)
	}

	return pairing, nil
}

// Destroy revokes a paired device.
func Destroy(r *web.Request) *web.Response {
	pairing, guard := revokePairing(r)
	if guard != nil {
		return guard
	}

	return web.JSON(pairing)
}

// DestroyPage revokes a paired device from the premium settings form.
func DestroyPage(r *web.Request) *web.Response {
	pairing, guard := revokePairing(r)
	if guard != nil {
		return guard
	}

	inertia.Flash(r, "success", "Perangkat "+pairing.DeviceName+" dicabut.")

	return web.Back()
}

func revokePairing(r *web.Request) (models.DevicePairing, *web.Response) {
	tenant := authn.CurrentTenant(r)

	pairing, guard := pairingFromRoute(r, tenant.ID)
	if guard != nil {
		return models.DevicePairing{}, guard
	}

	if err := actions.RevokePairing(r, &pairing); err != nil {
		return models.DevicePairing{}, web.Fail(err)
	}

	return pairing, nil
}

// pairingFromRoute loads the pairing named by the route inside the tenant,
// answering 404 for another tenant's device.
func pairingFromRoute(r *web.Request, tenantID uuid.UUID) (models.DevicePairing, *web.Response) {
	pairingID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return models.DevicePairing{}, web.Abort(http.StatusNotFound)
	}

	pairing, err := services.Pairing(r, tenantID, pairingID)
	if db.IsNotFound(err) {
		return models.DevicePairing{}, web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return models.DevicePairing{}, web.Fail(err)
	}

	return pairing, nil
}
