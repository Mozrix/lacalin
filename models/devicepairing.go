package models

import (
	"time"
	"uuid"
)

// ScopeIngestOnly marks a pairing token that may only push order notifications.
const ScopeIngestOnly = "INGEST_ONLY"

type DevicePairing struct {
	ID          uuid.UUID  `json:"id"`
	TenantID    uuid.UUID  `json:"tenant_id"`
	DeviceName  string     `json:"device_name"`
	PairingCode string     `json:"pairing_code"`
	TokenHash   string     `json:"-"`
	IsRevoked   bool       `json:"is_revoked" db:",default"`
	LastSeenAt  *time.Time `json:"last_seen_at"`
	ExpiresAt   time.Time  `json:"expires_at"`
}

func (DevicePairing) TableName() string {
	return "device_pairings"
}

func (d DevicePairing) IsExpired(now time.Time) bool {
	return now.After(d.ExpiresAt)
}
