package models

import (
	"time"

	"uuid"
)

// TenantPaymentConfig holds a shop's own static QRIS string and the hash of the
// token its owner's Android listener signs webhooks with. Only the hash is
// stored, so a database leak cannot be replayed as a listener. The row without
// a tenant belongs to Larisa itself and collects subscription payments.
type TenantPaymentConfig struct {
	ID                  uuid.UUID  `json:"id"`
	TenantID            *uuid.UUID `json:"tenant_id"`
	QRISRawString       string     `json:"qris_raw_string"`
	MerchantName        *string    `json:"merchant_name"`
	ListenerTokenHash   *string    `json:"-"`
	IsAutoVerifyEnabled bool       `json:"is_auto_verify_enabled" db:",default"`
	CreatedAt           time.Time  `json:"created_at" db:",default"`
	UpdatedAt           time.Time  `json:"updated_at" db:",default"`
}

func (TenantPaymentConfig) TableName() string {
	return "tenant_payment_configs"
}

// HasListener reports whether a listener token has been issued for the shop.
func (c TenantPaymentConfig) HasListener() bool {
	return c.ListenerTokenHash != nil && *c.ListenerTokenHash != ""
}
