// Package authn authenticates API requests with stateless JWT bearer tokens and
// gates routes by the caller's tenant subscription tier and user role.
package authn

import (
	"context"
	"net/http"
	"time"
	"uuid"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services/security"
	"app/support/api"
	"app/support/token"
)

const (
	sessionTTL        = 12 * time.Hour
	cashierSessionTTL = 10 * time.Hour

	suspendedMessage = "Akun toko ini sedang ditangguhkan."
)

type tenantKey struct{}

type sessionKey struct{}

// sessionRejected is the message a caller sees when Force Logout ended their
// session or the session row ran out of time.
const sessionRejected = "Sesi Anda telah berakhir. Silakan masuk kembali."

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

	// A token minted with a session id is refused the moment the admin console
	// force-logs that session out, or the session row expires.
	if claims.Session != uuid.Nil() {
		alive, err := security.SessionAlive(r, claims.Session)
		if err != nil {
			return web.Fail(err)
		}
		if !alive {
			return api.Unauthorized(sessionRejected)
		}
	}

	ctx, err := withTenant(r.Context(), user.TenantID)
	if err != nil {
		return web.Fail(err)
	}
	if suspended(CurrentTenant(ctx), &user) {
		return api.Forbidden(suspendedMessage)
	}

	ctx = auth.WithUser(ctx, &user)
	if claims.Session != uuid.Nil() {
		ctx = context.WithValue(ctx, sessionKey{}, claims.Session)
	}

	return next(r.WithContext(ctx))
}

// SessionID returns the session row the request's token belongs to, or
// uuid.Nil() when the token carries none.
func SessionID(ctx context.Context) uuid.UUID {
	id, _ := ctx.Value(sessionKey{}).(uuid.UUID)

	return id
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
		return web.Fail(auth.ErrUnauthenticated)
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
// gate reads, so web routes share the API's tenant accessors. It also refuses a
// browser session whose user_sessions row was force-logged-out or has expired.
type WebTenant struct{}

func (WebTenant) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Fail(auth.ErrUnauthenticated)
	}

	if guard := sessionGuard(r); guard != nil {
		return guard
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

// sessionGuard refuses a browser request whose recorded session was revoked or
// has expired, ending the cookie session so the user lands on the login page.
// A session that predates the audit trail (no stamp in the framework session)
// is left alone: signing everyone out on deploy would be a worse trade than
// listing only the sessions that were recorded.
func sessionGuard(r *web.Request) *web.Response {
	stamp := sessionStamp(r)
	if stamp == uuid.Nil() {
		return nil
	}

	alive, err := security.SessionAlive(r, stamp)
	if err != nil {
		return web.Fail(err)
	}
	if alive {
		return nil
	}

	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/login")
}

// sessionStampKey names the framework-session slot holding the user_sessions id
// a browser sign-in was recorded under.
const sessionStampKey = "user_session_id"

// stampWebSession stores the recorded session id in the framework session so
// every later request can check it against user_sessions.
func stampWebSession(r *web.Request, id uuid.UUID) {
	if id == uuid.Nil() {
		return
	}

	r.Session().Put(sessionStampKey, id.String())
}

// sessionStamp reads back the recorded session id, or uuid.Nil when the browser
// session predates the audit trail.
func sessionStamp(r *web.Request) uuid.UUID {
	raw, ok := r.Session().Value[string](sessionStampKey)
	if !ok {
		return uuid.Nil()
	}

	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil()
	}

	return id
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
	return issueFor(ctx, user, tenant, scope, sessionTTL, uuid.Nil())
}

// IssueFor returns a signed bearer token whose lifetime the caller chooses, so
// a cashier's shift token can expire sooner than an owner's session.
func IssueFor(ctx context.Context, user *models.User, tenant *models.Tenant, scope string, ttl time.Duration) (string, error) {
	return issueFor(ctx, user, tenant, scope, ttl, uuid.Nil())
}

// IssueSession returns a bearer token bound to a recorded user_sessions row, so
// the admin console's Force Logout can end it.
func IssueSession(ctx context.Context, user *models.User, tenant *models.Tenant, sessionID uuid.UUID, ttl time.Duration) (string, error) {
	return issueFor(ctx, user, tenant, "", ttl, sessionID)
}

func issueFor(ctx context.Context, user *models.User, tenant *models.Tenant, scope string, ttl time.Duration, sessionID uuid.UUID) (string, error) {
	return token.Issue(signingKey(ctx), token.Claims{
		Subject:          user.ID,
		Tenant:           tenant.ID,
		Role:             string(user.Role),
		SubscriptionTier: string(tenant.SubscriptionTier),
		Scope:            scope,
		Session:          sessionID,
	}, date.Now(ctx), ttl)
}

func signingKey(ctx context.Context) []byte {
	return []byte(config.From(ctx).App.Key)
}
