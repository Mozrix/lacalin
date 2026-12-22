// Package authn authenticates API requests with stateless JWT bearer tokens and
// gates routes by the caller's tenant subscription tier and user role.
package authn

import (
	"context"
	"net/http"
	"time"
	"uuid"

	larauth "go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support/api"
	"app/support/token"
)

const (
	sessionTTL        = 12 * time.Hour
	cashierSessionTTL = 10 * time.Hour

	suspendedMessage = "Akun toko ini sedang ditangguhkan."
)

type tenantKey struct{}

// Authenticate resolves the bearer token into a user and tenant, or answers 401.
type Authenticate struct{}

func (Authenticate) Handle(r *web.Request, next web.Next) *web.Response {
	raw := r.BearerToken()
	if raw == "" {
		return api.Unauthorized("Sesi tidak valid atau sudah berakhir.")
	}

	claims, err := token.Verify(signingKey(r), raw)
	if err != nil || claims.Expired(date.Now(r)) {
		return api.Unauthorized("Sesi tidak valid atau sudah berakhir.")
	}
	if claims.IngestOnly() {
		return api.Unauthorized("Token ini hanya untuk ingest pesanan.")
	}

	user, err := model.Find[models.User](r, claims.Subject)
	if db.IsNotFound(err) {
		return api.Unauthorized("Sesi tidak valid atau sudah berakhir.")
	}
	if err != nil {
		return web.Fail(err)
	}
	if !user.IsActive || user.TenantID != claims.Tenant {
		return api.Unauthorized("Sesi tidak valid atau sudah berakhir.")
	}

	ctx, err := withTenant(r.Context(), user.TenantID)
	if err != nil {
		return web.Fail(err)
	}
	if suspended(CurrentTenant(ctx), &user) {
		return api.Forbidden(suspendedMessage)
	}

	return next(r.WithContext(larauth.WithUser(ctx, &user)))
}

// RequireTier forbids callers whose effective plan is below Min. A super admin
// bypasses the check. The 14-day trial resolves to the top tier, so a trial
// account keeps full access until it lapses; an expired trial falls to FREE.
type RequireTier struct {
	Min models.SubscriptionTier
}

func (m RequireTier) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user != nil && user.IsSuperAdmin() {
		return next(r)
	}

	tenant := CurrentTenant(r)
	if tenant == nil {
		return web.Fail(larauth.ErrUnauthenticated)
	}

	if models.TierRank(tenant.EffectiveTier(date.Now(r))) < models.TierRank(m.Min) {
		return api.Forbidden(planRequired{min: m.Min}.Error())
	}

	return next(r)
}

// Role forbids callers whose role isn't Name; a super admin passes everywhere.
type Role struct {
	Name models.Role
}

func (m Role) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || !user.Allows(m.Name) {
		return web.Abortf(http.StatusForbidden, "%s", roleForbidden(m.Name))
	}

	return next(r)
}

// roleForbidden explains which role a gated route accepts, so an owner hitting a
// cashier-only screen (or the reverse) reads a message that fits the route.
func roleForbidden(role models.Role) string {
	if role == models.RoleCashier {
		return "Fitur ini hanya dapat diakses oleh akun kasir."
	}

	return "Hanya Pemilik Usaha yang dapat mengakses fitur ini."
}

type planRequired struct {
	min models.SubscriptionTier
}

func (p planRequired) Error() string {
	switch p.min {
	case models.TierPremium:
		return "Fitur ini hanya tersedia pada Paket Premium."
	case models.TierPro:
		return "Fitur ini hanya tersedia pada Paket Pro atau Premium."
	default:
		return "Fitur ini belum tersedia pada paket Anda."
	}
}

// CurrentTenant returns the authenticated request's tenant, or nil for a guest.
func CurrentTenant(ctx context.Context) *models.Tenant {
	tenant, _ := ctx.Value(tenantKey{}).(*models.Tenant)

	return tenant
}

// WebTenant resolves the session's user into the tenant every page handler and
// gate reads, so web routes share the API's tenant accessors.
type WebTenant struct{}

func (WebTenant) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Fail(larauth.ErrUnauthenticated)
	}

	ctx, err := withTenant(r.Context(), user.TenantID)
	if err != nil {
		return web.Fail(err)
	}
	if suspended(CurrentTenant(ctx), user) {
		return web.Abortf(http.StatusForbidden, "%s", suspendedMessage)
	}

	return next(r.WithContext(ctx))
}

// suspended reports whether the tenant is blocked from trading; the super admin
// stays in so the console can restore the account.
func suspended(tenant *models.Tenant, user *models.User) bool {
	return tenant != nil && !tenant.IsActive && !user.IsSuperAdmin()
}

func withTenant(ctx context.Context, id uuid.UUID) (context.Context, error) {
	tenant, err := model.Find[models.Tenant](ctx, id)
	if err != nil {
		return ctx, err
	}

	return context.WithValue(ctx, tenantKey{}, &tenant), nil
}

// Issue returns a signed bearer token for the user's current session.
func Issue(ctx context.Context, user *models.User, tenant *models.Tenant, scope string) (string, error) {
	return IssueFor(ctx, user, tenant, scope, sessionTTL)
}

// IssueFor returns a signed bearer token whose lifetime the caller chooses, so
// a cashier's shift token can expire sooner than an owner's session.
func IssueFor(ctx context.Context, user *models.User, tenant *models.Tenant, scope string, ttl time.Duration) (string, error) {
	return token.Issue(signingKey(ctx), token.Claims{
		Subject:          user.ID,
		Tenant:           tenant.ID,
		Role:             string(user.Role),
		SubscriptionTier: string(tenant.SubscriptionTier),
		Scope:            scope,
	}, date.Now(ctx), ttl)
}

func signingKey(ctx context.Context) []byte {
	return []byte(config.From(ctx).App.Key)
}
