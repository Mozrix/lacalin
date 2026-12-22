package models

import (
	"math"
	"time"
)

// trialDays is the length of the free Premium trial granted to a new account.
const trialDays = 14

// Plan is the resolved subscription view for a tenant at a point in time: the
// stored tier, the role the caller holds, whether the trial is still running,
// how many days are left, and which capabilities the plan unlocks.
type Plan struct {
	Tier           SubscriptionTier `json:"tier"`
	Role           Role             `json:"role"`
	Label          string           `json:"label"`
	IsTrial        bool             `json:"is_trial"`
	Active         bool             `json:"active"`
	TrialEndsAt    time.Time        `json:"trial_ends_at"`
	DaysLeft       int              `json:"days_left"`
	AccountAgeDays int              `json:"account_age_days"`

	POS            bool `json:"pos"`
	ManageProducts bool `json:"manage_products"`
	ManageStock    bool `json:"manage_stock"`
	ViewFinance    bool `json:"view_finance"`
	Settings       bool `json:"settings"`
	OjolSync       bool `json:"ojol_sync"`
	DevicePairing  bool `json:"device_pairing"`
}

// EffectiveTier resolves the tier in force now. A paid plan stays while its
// subscription is unexpired; otherwise the 14-day trial—counted from the day
// the account was created—keeps the stored tier, and any account older than the
// trial window falls back to FREE.
func (t Tenant) EffectiveTier(now time.Time) SubscriptionTier {
	if t.SubscriptionExpiresAt != nil && now.Before(*t.SubscriptionExpiresAt) && t.SubscriptionTier != TierFree {
		return t.SubscriptionTier
	}
	if TierRank(t.SubscriptionTier) > 0 && now.Before(t.trialEndsAt()) {
		return t.SubscriptionTier
	}

	return TierFree
}

func (t Tenant) ResolvePlan(now time.Time) Plan {
	tier := t.EffectiveTier(now)
	paidActive := t.SubscriptionExpiresAt != nil && now.Before(*t.SubscriptionExpiresAt)
	trialEnd := t.trialEndsAt()
	isTrial := !paidActive && tier == TierPremium && now.Before(trialEnd)

	daysLeft := 0
	if now.Before(trialEnd) {
		daysLeft = int(math.Ceil(trialEnd.Sub(now).Hours() / 24))
	}

	ageDays := 0
	if !t.CreatedAt.IsZero() {
		ageDays = int(now.Sub(t.CreatedAt).Hours() / 24)
	}

	rank := TierRank(tier)
	premium := rank >= TierRank(TierPremium)
	pro := rank >= TierRank(TierPro)

	return Plan{
		Tier:           tier,
		Role:           RoleOwner,
		Label:          planLabel(tier, isTrial),
		IsTrial:        isTrial,
		Active:         tier != TierFree,
		TrialEndsAt:    trialEnd,
		DaysLeft:       daysLeft,
		AccountAgeDays: ageDays,
		POS:            true,
		ManageProducts: pro,
		ManageStock:    pro,
		ViewFinance:    pro,
		Settings:       pro,
		OjolSync:       premium,
		DevicePairing:  premium,
	}
}

// ForRole narrows the plan to the access its role is allowed so the resolved
// view drives RBAC everywhere. A cashier keeps only the kasir (POS) capability;
// an owner keeps the tier-based capabilities; a super admin unlocks everything.
func (p Plan) ForRole(role Role) Plan {
	p.Role = role

	switch role {
	case RoleSuperAdmin:
		p.Tier = TierPremium
		p.Label = "Super Admin"
		p.Active = true
		p.ManageProducts = true
		p.ManageStock = true
		p.ViewFinance = true
		p.Settings = true
		p.OjolSync = true
		p.DevicePairing = true
	case RoleCashier:
		p.Label = "Akses Kasir Saja"
		p.ManageProducts = false
		p.ManageStock = false
		p.ViewFinance = false
		p.Settings = false
		p.OjolSync = false
		p.DevicePairing = false
	}

	return p
}

// HomePath is the page the plan's holder lands on: the POS for a cashier, the
// dashboard for an owner who may read the books, and cashier access otherwise.
func (p Plan) HomePath() string {
	if p.Role == RoleCashier {
		return "/cashier"
	}
	if p.ViewFinance {
		return "/dashboard"
	}

	return "/pengaturan/kasir"
}

// trialEndsAt is the earlier of the stored trial end and 14 days after the
// account was created, so an account is never trialed past its 14th day.
func (t Tenant) trialEndsAt() time.Time {
	if t.CreatedAt.IsZero() {
		return t.TrialEndsAt
	}

	fromCreated := t.CreatedAt.AddDate(0, 0, trialDays)
	if t.TrialEndsAt.IsZero() || fromCreated.Before(t.TrialEndsAt) {
		return fromCreated
	}

	return t.TrialEndsAt
}

func planLabel(tier SubscriptionTier, isTrial bool) string {
	if isTrial {
		return "Uji Coba Premium"
	}

	switch tier {
	case TierPremium:
		return "Paket Premium"
	case TierPro:
		return "Paket Pro"
	default:
		return "Gratis (Kasir Saja)"
	}
}
