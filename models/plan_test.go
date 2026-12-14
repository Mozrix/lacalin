package models_test

import (
	"testing"
	"time"

	"app/models"
)

func TestEffectiveTierTrialThenFree(t *testing.T) {
	now := time.Date(2026, 1, 20, 12, 0, 0, 0, time.UTC)
	tenant := models.Tenant{
		SubscriptionTier: models.TierPremium,
		CreatedAt:        now.AddDate(0, 0, -20),
		TrialEndsAt:      now.AddDate(0, 0, -6),
	}

	if got := tenant.EffectiveTier(now); got != models.TierFree {
		t.Fatalf("expired trial should fall to FREE, got %q", got)
	}
}

func TestEffectiveTierActiveTrialKeepsPremium(t *testing.T) {
	now := time.Date(2026, 1, 20, 12, 0, 0, 0, time.UTC)
	tenant := models.Tenant{
		SubscriptionTier: models.TierPremium,
		CreatedAt:        now.AddDate(0, 0, -3),
		TrialEndsAt:      now.AddDate(0, 0, 11),
	}

	plan := tenant.ResolvePlan(now)

	if plan.Tier != models.TierPremium || !plan.IsTrial {
		t.Fatalf("active trial should resolve to PREMIUM trial, got %+v", plan)
	}
	if plan.DaysLeft != 11 {
		t.Fatalf("expected 11 trial days left, got %d", plan.DaysLeft)
	}
	if plan.AccountAgeDays != 3 {
		t.Fatalf("expected account age 3 days, got %d", plan.AccountAgeDays)
	}
	if !plan.ManageProducts || !plan.OjolSync {
		t.Fatalf("trial should unlock all features, got %+v", plan)
	}
}

func TestEffectiveTierPaidPlanOutlivesTrial(t *testing.T) {
	now := time.Date(2026, 1, 20, 12, 0, 0, 0, time.UTC)
	expires := now.AddDate(0, 0, 20)
	tenant := models.Tenant{
		SubscriptionTier:      models.TierPro,
		CreatedAt:             now.AddDate(0, 0, -40),
		TrialEndsAt:           now.AddDate(0, 0, -26),
		SubscriptionExpiresAt: &expires,
	}

	plan := tenant.ResolvePlan(now)

	if plan.Tier != models.TierPro || plan.IsTrial {
		t.Fatalf("paid Pro should stay PRO and not be a trial, got %+v", plan)
	}
	if !plan.ManageStock || plan.OjolSync {
		t.Fatalf("Pro unlocks back-office but not Ojol sync, got %+v", plan)
	}
}

func TestFreePlanOnlyAllowsPOS(t *testing.T) {
	now := time.Date(2026, 1, 20, 12, 0, 0, 0, time.UTC)
	tenant := models.Tenant{
		SubscriptionTier: models.TierPremium,
		CreatedAt:        now.AddDate(0, 0, -30),
		TrialEndsAt:      now.AddDate(0, 0, -16),
	}

	plan := tenant.ResolvePlan(now)

	if !plan.POS {
		t.Fatal("FREE must keep POS access")
	}
	if plan.ManageProducts || plan.ManageStock || plan.ViewFinance || plan.Settings || plan.OjolSync || plan.DevicePairing {
		t.Fatalf("FREE must lock everything except POS, got %+v", plan)
	}
}

func TestTrialWindowIsCappedAtFourteenAccountDays(t *testing.T) {
	now := time.Date(2026, 1, 20, 12, 0, 0, 0, time.UTC)
	tenant := models.Tenant{
		SubscriptionTier: models.TierPremium,
		CreatedAt:        now.AddDate(0, 0, -20),
		TrialEndsAt:      now.AddDate(0, 0, 5),
	}

	if got := tenant.EffectiveTier(now); got != models.TierFree {
		t.Fatalf("an account older than 14 days must fall to FREE, got %q", got)
	}

	plan := tenant.ResolvePlan(now)

	if plan.IsTrial || plan.DaysLeft != 0 || plan.ManageProducts {
		t.Fatalf("expired trial must lock the back-office, got %+v", plan)
	}
	if plan.AccountAgeDays != 20 {
		t.Fatalf("expected account age 20 days, got %d", plan.AccountAgeDays)
	}
}

func TestCashierPlanKeepsOnlyPOS(t *testing.T) {
	now := time.Date(2026, 1, 20, 12, 0, 0, 0, time.UTC)
	tenant := models.Tenant{
		SubscriptionTier: models.TierPremium,
		CreatedAt:        now.AddDate(0, 0, -3),
		TrialEndsAt:      now.AddDate(0, 0, 11),
	}

	plan := tenant.ResolvePlan(now).ForRole(models.RoleCashier)

	if plan.Role != models.RoleCashier {
		t.Fatalf("expected CASHIER role, got %q", plan.Role)
	}
	if !plan.POS {
		t.Fatal("a cashier must keep POS access")
	}
	if plan.ManageProducts || plan.ManageStock || plan.ViewFinance || plan.Settings || plan.OjolSync || plan.DevicePairing {
		t.Fatalf("a cashier must be locked to POS only, got %+v", plan)
	}
}

func TestSuperAdminPlanUnlocksEverything(t *testing.T) {
	now := time.Date(2026, 1, 20, 12, 0, 0, 0, time.UTC)
	tenant := models.Tenant{
		SubscriptionTier: models.TierFree,
		CreatedAt:        now.AddDate(0, 0, -40),
		TrialEndsAt:      now.AddDate(0, 0, -26),
	}

	plan := tenant.ResolvePlan(now).ForRole(models.RoleSuperAdmin)

	if plan.Role != models.RoleSuperAdmin || !plan.Active {
		t.Fatalf("expected an active super admin plan, got %+v", plan)
	}
	if !plan.ManageProducts || !plan.ManageStock || !plan.ViewFinance || !plan.Settings || !plan.OjolSync || !plan.DevicePairing {
		t.Fatalf("a super admin must unlock every capability, got %+v", plan)
	}
}
