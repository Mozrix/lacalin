package models

import (
	"time"

	"go.laravel.com/numeric"
	"uuid"
)

// PaymentIntentType separates a sale at the counter from an owner paying for
// their Larisa plan, which is why only the latter has no tenant.
type PaymentIntentType string

const (
	IntentPOS          PaymentIntentType = "POS"
	IntentSubscription PaymentIntentType = "SUBSCRIPTION"
)

type PaymentIntentStatus string

const (
	IntentPending PaymentIntentStatus = "PENDING"
	IntentPaid    PaymentIntentStatus = "PAID"
	IntentExpired PaymentIntentStatus = "EXPIRED"
)

// VerifiedBy records how an intent was settled: matched by the owner phone's
// listener, or confirmed by the cashier at the counter.
type VerifiedBy string

const (
	VerifiedWebhook VerifiedBy = "WEBHOOK"
	VerifiedManual  VerifiedBy = "MANUAL"
)

// PaymentIntent is one QRIS charge with a final amount a buyer must pay to the
// cent, so listener notifications can be matched back to it.
type PaymentIntent struct {
	ID                uuid.UUID           `json:"id"`
	TenantID          *uuid.UUID          `json:"tenant_id"`
	OrderID           *uuid.UUID          `json:"order_id"`
	Type              PaymentIntentType   `json:"type" db:",default"`
	BaseAmount        numeric.Decimal     `json:"base_amount"`
	UniqueCode        int                 `json:"unique_code" db:",default"`
	FinalAmount       numeric.Decimal     `json:"final_amount"`
	DynamicQRISString *string             `json:"dynamic_qris_string"`
	Status            PaymentIntentStatus `json:"status" db:",default"`
	VerifiedBy        *VerifiedBy         `json:"verified_by"`
	// StockShortAt marks a charge that was settled while the shelf was dry: the
	// money arrived, the order completed, and the owner has a shortage to fix.
	StockShortAt *time.Time `json:"stock_short_at"`
	ExpiresAt    time.Time  `json:"expires_at"`
	PaidAt       *time.Time `json:"paid_at"`
	CreatedAt    time.Time  `json:"created_at" db:",default"`
}

func (PaymentIntent) TableName() string {
	return "payment_intents"
}

// Pending reports whether the intent can still be paid or matched.
func (p PaymentIntent) Pending(now time.Time) bool {
	return p.Status == IntentPending && now.Before(p.ExpiresAt)
}

// IsSubscription scopes the intent to a payment from the owner for their plan.
func (p PaymentIntent) IsSubscription() bool {
	return p.Type == IntentSubscription
}
