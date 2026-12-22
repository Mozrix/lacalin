package actions

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/token"
)

// pairingTTL is how long a freshly issued pairing code stays usable.
const pairingTTL = 5 * time.Minute

// Pairing pairs a pending device with the ingest token that is shown once.
type Pairing struct {
	Device models.DevicePairing
	Token  string
}

// CreatePairing mints a one-time pairing code and an INGEST_ONLY token for a new
// cashier phone, storing only the token's hash.
func CreatePairing(ctx context.Context, tenantID uuid.UUID, deviceName string) (Pairing, error) {
	code, err := token.Random(6)
	if err != nil {
		return Pairing{}, fmt.Errorf("create pairing: code: %w", err)
	}

	raw, err := token.Random(32)
	if err != nil {
		return Pairing{}, fmt.Errorf("create pairing: token: %w", err)
	}

	pairing := models.DevicePairing{
		TenantID:    tenantID,
		DeviceName:  deviceName,
		PairingCode: code,
		TokenHash:   token.Hash(raw),
		ExpiresAt:   date.Now(ctx).Add(pairingTTL),
	}
	if err := model.Create(ctx, &pairing); err != nil {
		return Pairing{}, fmt.Errorf("create pairing: %w", err)
	}

	return Pairing{Device: pairing, Token: raw}, nil
}

// RevokePairing marks a paired device as revoked so its token stops working.
func RevokePairing(ctx context.Context, pairing *models.DevicePairing) error {
	if err := model.Update(ctx, pairing, db.Values{"is_revoked": true}); err != nil {
		return fmt.Errorf("revoke pairing: %w", err)
	}

	return nil
}
