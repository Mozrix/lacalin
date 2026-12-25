// Package admin is the super admin console: platform-wide SaaS metrics and the
// tenant subscription management the console's forms submit.
//
// Access is gated on the route group by authn.Role{Name: models.RoleSuperAdmin}
// (see routes/web.go). There is no self-service admin sign-up or session
// bootstrap yet: a super admin account is seeded out of band, and no console
// JSON API exists beyond the Inertia forms below. Any future /admin/* API route
// must be added to that same console group so the role gate keeps applying.
package admin

import (
	"net/http"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
	"app/support/api"
)

type UpdateTenantSubscription struct {
	SubscriptionTier validation.Sometimes[models.SubscriptionTier] `json:"subscription_tier"`
	Status           validation.Sometimes[models.TenantStatus]     `json:"status"`
}

func (f *UpdateTenantSubscription) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SubscriptionTier, rule.In(models.TierPro, models.TierPremium)),
		rule.Field(&f.Status, rule.In(models.TenantActive, models.TenantSuspended)),
	)
}

// Dashboard renders the platform summary: tenant counts, plan distribution,
// estimated MRR, and the newest shops.
func Dashboard(r *web.Request) *web.Response {
	if guard := superAdminOnly(r); guard != nil {
		return guard
	}

	summary, err := services.AdminDashboardFor(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Dashboard", inertia.Props{
		"dashboard": summary,
	})
}

// Tenants renders the tenant management table with its search and selectors.
func Tenants(r *web.Request) *web.Response {
	if guard := superAdminOnly(r); guard != nil {
		return guard
	}

	var filters services.AdminTenantFilters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	tenants, err := services.AdminTenants(r, filters)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Tenants", inertia.Props{
		"tenants": tenants,
		"filters": filters,
	})
}

// UpdateSubscription changes a tenant's plan tier and/or active status from the
// console's dialog, then returns to the tenant list.
func UpdateSubscription(r *web.Request) *web.Response {
	if guard := superAdminOnly(r); guard != nil {
		return guard
	}

	tenantID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[UpdateTenantSubscription]()
	if err != nil {
		return web.Fail(err)
	}

	update := services.TenantSubscriptionUpdate{}
	if tier, ok := form.SubscriptionTier.Get(); ok {
		update.Tier = &tier
	}
	if status, ok := form.Status.Get(); ok {
		update.Status = &status
	}

	tenant, err := services.UpdateTenantSubscription(r, tenantID, update)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Langganan "+tenant.BusinessName+" disimpan.")

	return web.Back()
}

// Sessions lists the recorded sign-ins for the console's Force Logout table.
// The default view is the sessions that still work.
func Sessions(r *web.Request) *web.Response {
	if guard := superAdminOnly(r); guard != nil {
		return guard
	}

	var filters services.AdminSessionFilters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	sessions, err := services.ListAdminSessions(r, filters)
	if err != nil {
		return web.Fail(err)
	}

	return api.OK(map[string]any{"sessions": sessions})
}

// RevokeSession is Force Logout: it ends one recorded session so the token or
// browser cookie behind it is refused on its next request.
func RevokeSession(r *web.Request) *web.Response {
	if guard := superAdminOnly(r); guard != nil {
		return guard
	}

	sessionID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return api.NotFound("Sesi tidak ditemukan.")
	}

	err = services.RevokeAdminSession(r, sessionID)
	if db.IsNotFound(err) {
		return api.NotFound("Sesi tidak ditemukan.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return api.OK(map[string]any{"revoked": sessionID})
}

// SecurityLogs returns the audit trail with the IP/type/time filters and the
// per-IP failure counts for the last hour.
func SecurityLogs(r *web.Request) *web.Response {
	if guard := superAdminOnly(r); guard != nil {
		return guard
	}

	var filters services.AdminSecurityLogFilters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	page, err := services.AdminSecurityLogs(r, filters)
	if err != nil {
		return web.Fail(err)
	}

	return api.OK(page)
}

// SessionsPage renders the console's active-sessions table with its Force
// Logout action.
func SessionsPage(r *web.Request) *web.Response {
	if guard := superAdminOnly(r); guard != nil {
		return guard
	}

	var filters services.AdminSessionFilters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	sessions, err := services.ListAdminSessions(r, filters)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Sessions", inertia.Props{
		"sessions": sessions,
		"filters":  filters,
	})
}

// RevokeSessionPage is Force Logout from the console's table: it ends the
// session and returns to the list with a flash message.
func RevokeSessionPage(r *web.Request) *web.Response {
	if guard := superAdminOnly(r); guard != nil {
		return guard
	}

	sessionID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	err = services.RevokeAdminSession(r, sessionID)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Sesi berhasil dicabut. Pengguna harus masuk kembali.")

	return web.Back()
}

// SecurityLogsPage renders the console's audit trail and the IPs that keep
// failing, so a super admin can spot a brute-force attempt at a glance.
func SecurityLogsPage(r *web.Request) *web.Response {
	if guard := superAdminOnly(r); guard != nil {
		return guard
	}

	var filters services.AdminSecurityLogFilters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	page, err := services.AdminSecurityLogs(r, filters)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/SecurityLogs", inertia.Props{
		"logs":              page.Logs,
		"suspicious":        page.Suspicious,
		"suspicious_window": page.SuspiciousWindow,
		"flood_dropped":     page.FloodDropped,
		"filters":           filters,
	})
}

// superAdminOnly is the handler-level backstop for the console: the route group
// already carries authn.Role{RoleSuperAdmin}, but a handler mounted without it
// would otherwise read the platform totals for any signed-in caller.
func superAdminOnly(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || !user.IsSuperAdmin() {
		return api.Forbidden("Hanya Super Admin yang dapat mengakses konsol ini.")
	}

	return nil
}
