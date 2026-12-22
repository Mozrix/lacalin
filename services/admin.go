package services

import (
	"context"
	"fmt"
	"strings"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

const (
	proMRR           = 30000
	premiumMRR       = 80000
	recentTenants    = 5
	followUpLimit    = 5
	adminTenantLimit = 200
)

// AdminTenant is one shop as the super admin console sees it. The queries pick
// these columns explicitly, so password and token hashes never leave the server.
type AdminTenant struct {
	ID                    uuid.UUID               `json:"id"`
	BusinessName          string                  `json:"business_name"`
	OwnerName             *string                 `json:"owner_name"`
	SubscriptionTier      models.SubscriptionTier `json:"subscription_tier"`
	Status                models.TenantStatus     `json:"status"`
	TrialEndsAt           time.Time               `json:"trial_ends_at"`
	SubscriptionExpiresAt *time.Time              `json:"subscription_expires_at"`
	CreatedAt             time.Time               `json:"created_at"`
}

// AdminTenantFilters narrows the tenant list from the console's query string.
type AdminTenantFilters struct {
	Q      string `json:"q"`
	Tier   string `json:"tier"`
	Status string `json:"status"`
}

// TierCounts is the active tenant split by stored plan.
type TierCounts struct {
	Pro     int `json:"pro"`
	Premium int `json:"premium"`
	Free    int `json:"free"`
}

// MonthlyGrowth is one month of the platform's cumulative active tenant split
// between the two paid plans.
type MonthlyGrowth struct {
	Month   string `json:"month"`
	Pro     int    `json:"pro"`
	Premium int    `json:"premium"`
}

// AdminDashboard is the platform summary the super admin lands on.
type AdminDashboard struct {
	TotalTenants     int             `json:"total_tenants"`
	ActiveTenants    int             `json:"active_tenants"`
	TierCounts       TierCounts      `json:"tier_counts"`
	MRR              int             `json:"mrr"`
	TrialTenants     int             `json:"trial_tenants"`
	TrialEndingSoon  int             `json:"trial_ending_soon"`
	SuspendedTenants int             `json:"suspended_tenants"`
	FollowUps        []AdminTenant   `json:"follow_ups"`
	MonthlyGrowth    []MonthlyGrowth `json:"monthly_growth"`
	RecentTenants    []AdminTenant   `json:"recent_tenants"`
}

type adminDashboardCounts struct {
	TotalTenants    int `json:"total_tenants"`
	ActiveTenants   int `json:"active_tenants"`
	Pro             int `json:"pro"`
	Premium         int `json:"premium"`
	Free            int `json:"free"`
	TrialTenants    int `json:"trial_tenants"`
	TrialEndingSoon int `json:"trial_ending_soon"`
	PaidPro         int `json:"paid_pro"`
	PaidPremium     int `json:"paid_premium"`
}

const adminTenantColumns = `select t.id, t.business_name,
       (select u.full_name
        from users u
        where u.tenant_id = t.id and u.role = 'OWNER'
        order by u.created_at
        limit 1) as owner_name,
       t.subscription_tier,
       case when t.is_active then 'ACTIVE' else 'SUSPENDED' end as status,
       t.trial_ends_at, t.subscription_expires_at, t.created_at
from tenants t`

const adminDashboardCountsQuery = `with tenant_trials as (
    select is_active, subscription_tier,
           least(created_at + interval '14 days', trial_ends_at) as trial_end
    from tenants
)
select count(*) as total_tenants,
       count(*) filter (where is_active) as active_tenants,
       count(*) filter (where is_active and subscription_tier = 'PRO') as pro,
       count(*) filter (where is_active and subscription_tier = 'PREMIUM') as premium,
       count(*) filter (where is_active and subscription_tier = 'FREE') as free,
       count(*) filter (where is_active and subscription_tier <> 'FREE'
                          and ? < trial_end) as trial_tenants,
       count(*) filter (where is_active and subscription_tier <> 'FREE'
                          and ? < trial_end and trial_end <= cast(? as timestamp) + interval '3 days') as trial_ending_soon,
       count(*) filter (where is_active and subscription_tier = 'PRO' and ? >= trial_end) as paid_pro,
       count(*) filter (where is_active and subscription_tier = 'PREMIUM' and ? >= trial_end) as paid_premium
from tenant_trials`

const adminMonthlyTenantsQuery = `select to_char(date_trunc('month', created_at), 'YYYY-MM') as month,
       count(*) filter (where subscription_tier = 'PRO') as pro,
       count(*) filter (where subscription_tier = 'PREMIUM') as premium
from tenants
where is_active
group by 1
order by 1`

const adminFollowUpsQuery = adminTenantColumns + ` where t.is_active and t.subscription_tier <> 'FREE'
  and ? < least(t.created_at + interval '14 days', t.trial_ends_at)
  and least(t.created_at + interval '14 days', t.trial_ends_at) <= cast(? as timestamp) + interval '3 days'
order by least(t.created_at + interval '14 days', t.trial_ends_at)
limit ?`

type monthCount struct {
	Month   string `json:"month"`
	Pro     int    `json:"pro"`
	Premium int    `json:"premium"`
}

// AdminDashboardFor summarises the platform: tenant counts, the plan split, an
// MRR estimate for active tenants whose trial has ended, trial follow-ups, the
// six-month paid tenant growth, and the newest shops.
func AdminDashboardFor(ctx context.Context) (AdminDashboard, error) {
	now := date.Now(ctx)

	counts, err := db.SelectOne[adminDashboardCounts](ctx, adminDashboardCountsQuery, now, now, now, now, now)
	if err != nil {
		return AdminDashboard{}, fmt.Errorf("summarise tenants: %w", err)
	}

	recent, err := db.Select[AdminTenant](ctx, adminTenantColumns+" order by t.created_at desc limit ?", recentTenants)
	if err != nil {
		return AdminDashboard{}, fmt.Errorf("list recent tenants: %w", err)
	}

	followUps, err := db.Select[AdminTenant](ctx, adminFollowUpsQuery, now, now, followUpLimit)
	if err != nil {
		return AdminDashboard{}, fmt.Errorf("list trial follow-ups: %w", err)
	}

	growth, err := adminMonthlyGrowth(ctx)
	if err != nil {
		return AdminDashboard{}, err
	}

	return AdminDashboard{
		TotalTenants:     counts.TotalTenants,
		ActiveTenants:    counts.ActiveTenants,
		TierCounts:       TierCounts{Pro: counts.Pro, Premium: counts.Premium, Free: counts.Free},
		MRR:              counts.PaidPro*proMRR + counts.PaidPremium*premiumMRR,
		TrialTenants:     counts.TrialTenants,
		TrialEndingSoon:  counts.TrialEndingSoon,
		SuspendedTenants: counts.TotalTenants - counts.ActiveTenants,
		FollowUps:        adminTenantsOrEmpty(followUps),
		MonthlyGrowth:    growth,
		RecentTenants:    adminTenantsOrEmpty(recent),
	}, nil
}

// adminMonthlyGrowth fills the last six calendar months with cumulative active
// tenant counts per paid plan, so the chart never has gaps.
func adminMonthlyGrowth(ctx context.Context) ([]MonthlyGrowth, error) {
	rows, err := db.Select[monthCount](ctx, adminMonthlyTenantsQuery)
	if err != nil {
		return nil, fmt.Errorf("summarise tenant growth: %w", err)
	}

	now := date.Now(ctx)
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	growth := make([]MonthlyGrowth, 0, 6)
	pro, premium := 0, 0
	next := 0
	for offset := 5; offset >= 0; offset-- {
		month := monthStart.AddDate(0, -offset, 0)
		key := month.Format("2006-01")
		for next < len(rows) && rows[next].Month <= key {
			pro += rows[next].Pro
			premium += rows[next].Premium
			next++
		}
		growth = append(growth, MonthlyGrowth{Month: key, Pro: pro, Premium: premium})
	}

	return growth, nil
}

func adminTenantsOrEmpty(tenants []AdminTenant) []AdminTenant {
	if tenants == nil {
		return []AdminTenant{}
	}

	return tenants
}

// AdminTenants lists the platform's shops, newest first, filtered by the search
// term and the plan and status selectors.
func AdminTenants(ctx context.Context, filters AdminTenantFilters) ([]AdminTenant, error) {
	query := adminTenantColumns
	conditions := make([]string, 0, 3)
	args := make([]any, 0, 4)

	if term := strings.TrimSpace(filters.Q); term != "" {
		pattern := "%" + escapeLike(term) + "%"
		conditions = append(conditions, `(t.business_name ilike ? or exists (
			select 1 from users u
			where u.tenant_id = t.id and u.role = 'OWNER' and u.full_name ilike ?))`)
		args = append(args, pattern, pattern)
	}
	switch filters.Tier {
	case string(models.TierPro), string(models.TierPremium):
		conditions = append(conditions, "t.subscription_tier = ?")
		args = append(args, filters.Tier)
	}
	switch models.TenantStatus(filters.Status) {
	case models.TenantActive:
		conditions = append(conditions, "t.is_active")
	case models.TenantSuspended:
		conditions = append(conditions, "not t.is_active")
	}
	if len(conditions) > 0 {
		query += " where " + strings.Join(conditions, " and ")
	}
	query += " order by t.created_at desc limit ?"
	args = append(args, adminTenantLimit)

	tenants, err := db.Select[AdminTenant](ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list tenants: %w", err)
	}

	return adminTenantsOrEmpty(tenants), nil
}

// AdminTenantByID loads one shop for the console, preserving the database's
// not-found error when the id matches no tenant.
func AdminTenantByID(ctx context.Context, tenantID uuid.UUID) (AdminTenant, error) {
	tenant, err := db.SelectOne[AdminTenant](ctx, adminTenantColumns+" where t.id = ?", tenantID)
	if err != nil {
		return AdminTenant{}, fmt.Errorf("find tenant: %w", err)
	}

	return tenant, nil
}

// TenantSubscriptionUpdate carries the fields the super admin changes; a nil
// field stays as it is.
type TenantSubscriptionUpdate struct {
	Tier   *models.SubscriptionTier
	Status *models.TenantStatus
}

// UpdateTenantSubscription stores a tenant's new plan and/or active status and
// returns the updated row for the console.
func UpdateTenantSubscription(ctx context.Context, tenantID uuid.UUID, update TenantSubscriptionUpdate) (AdminTenant, error) {
	values := db.Values{}
	if update.Tier != nil {
		values["subscription_tier"] = *update.Tier
	}
	if update.Status != nil {
		values["is_active"] = *update.Status == models.TenantActive
	}
	if len(values) > 0 {
		if _, err := db.Table("tenants").WhereEq("id", tenantID).Update(ctx, values); err != nil {
			return AdminTenant{}, fmt.Errorf("update tenant subscription: %w", err)
		}
	}

	return AdminTenantByID(ctx, tenantID)
}

func escapeLike(term string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(term)
}
