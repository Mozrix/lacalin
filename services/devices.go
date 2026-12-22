package services

import (
	"context"
	"fmt"
	"uuid"

	"go.laravel.com/model"

	"app/models"
)

// Pairing reads one tenant pairing, or a not-found error.
func Pairing(ctx context.Context, tenantID, pairingID uuid.UUID) (models.DevicePairing, error) {
	return model.Query[models.DevicePairing]().WhereEq("tenant_id", tenantID).Find(ctx, pairingID)
}

// Pairings lists the tenant's paired cashier devices, newest expiry first.
func Pairings(ctx context.Context, tenantID uuid.UUID) ([]models.DevicePairing, error) {
	pairings, err := model.Query[models.DevicePairing]().WhereEq("tenant_id", tenantID).Latest("expires_at").Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("list device pairings: %w", err)
	}

	return pairings, nil
}
