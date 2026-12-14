package models

import (
	"time"
	"uuid"

	"go.laravel.com/numeric"
)

type SubscriptionTier string

const (
	TierFree    SubscriptionTier = "FREE"
	TierPro     SubscriptionTier = "PRO"
	TierPremium SubscriptionTier = "PREMIUM"
)

// TierRank orders plans so a route can require a minimum tier.
func TierRank(tier SubscriptionTier) int {
	switch tier {
	case TierPremium:
		return 2
	case TierPro:
		return 1
	default:
		return 0
	}
}

type Tenant struct {
	ID                        uuid.UUID        `json:"id"`
	BusinessName              string           `json:"business_name"`
	SubscriptionTier          SubscriptionTier `json:"subscription_tier" db:",default"`
	TrialEndsAt               time.Time        `json:"trial_ends_at" db:",default"`
	SubscriptionExpiresAt     *time.Time       `json:"subscription_expires_at"`
	PB1TaxPct                 numeric.Decimal  `json:"pb1_tax_pct" db:"pb1_tax_pct,default"`
	PPHFinalPct               numeric.Decimal  `json:"pph_final_pct" db:"pph_final_pct,default"`
	GoFoodCommissionPct       numeric.Decimal  `json:"gofood_commission_pct" db:"gofood_commission_pct,default"`
	GrabFoodCommissionPct     numeric.Decimal  `json:"grabfood_commission_pct" db:"grabfood_commission_pct,default"`
	ShopeeFoodCommissionPct   numeric.Decimal  `json:"shopeefood_commission_pct" db:"shopeefood_commission_pct,default"`
	POSTerminalTokenHash      *string          `json:"-"`
	POSTerminalTokenUpdatedAt *time.Time       `json:"pos_terminal_token_updated_at"`
	CreatedAt                 time.Time        `json:"created_at" db:",default"`
}

func (Tenant) TableName() string {
	return "tenants"
}

func (t Tenant) IsPremium() bool {
	return t.SubscriptionTier == TierPremium
}

func (t Tenant) CommissionFor(channel Channel) numeric.Decimal {
	switch channel {
	case ChannelGoFood:
		return t.GoFoodCommissionPct
	case ChannelGrabFood:
		return t.GrabFoodCommissionPct
	case ChannelShopeeFood:
		return t.ShopeeFoodCommissionPct
	default:
		return numeric.FromInt(0)
	}
}
