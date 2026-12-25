package authn

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
	"app/services/security"
	"app/support/api"
	"app/support/clientip"
)

type RegisterForm struct {
	BusinessName string `json:"business_name"`
	FullName     string `json:"full_name"`
	Email        string `json:"email" transform:"lowercase"`
	Password     string `json:"password"`
}

func (f *RegisterForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.BusinessName, rule.Required, rule.Max(150)),
		rule.Field(&f.FullName, rule.Required, rule.Max(120)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(150), model.Unique[models.User]("email")),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

type LoginForm struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *LoginForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

type sessionResponse struct {
	Token  string        `json:"token"`
	User   models.User   `json:"user"`
	Tenant models.Tenant `json:"tenant"`
	Plan   models.Plan   `json:"plan"`
}

type meResponse struct {
	User   *models.User `json:"user"`
	Tenant any          `json:"tenant"`
	Plan   models.Plan  `json:"plan"`
}

// Store registers a new tenant and its owner account, then signs the owner in.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[RegisterForm]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	tenant, user, err := actions.RegisterTenant(r, actions.NewTenant{
		BusinessName: form.BusinessName,
		FullName:     form.FullName,
		Email:        form.Email,
		PasswordHash: hashed,
	})
	if db.IsUniqueViolation(err) {
		return web.Invalid("email", "Email sudah terdaftar.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return api.Created(sessionForUser(r, &user, &tenant, sessionTTL))
}

// Login exchanges an email and password for a bearer token.
func Login(r *web.Request) *web.Response {
	form, err := r.Validate[LoginForm]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := model.Query[models.User]().WhereEq("email", form.Email).First(r)
	if db.IsNotFound(err) {
		hash.From(r).CheckLogin(form.Password, "")
		noteLoginFailed(r, form.Email)

		return invalidCredentials()
	}
	if err != nil {
		return web.Fail(err)
	}
	if !hash.From(r).CheckLogin(form.Password, user.AuthPassword()) || !user.IsActive {
		noteLoginFailed(r, form.Email)

		return invalidCredentials()
	}

	tenant, err := model.Find[models.Tenant](r, user.TenantID)
	if err != nil {
		return web.Fail(err)
	}
	if suspended(&tenant, &user) {
		return api.Forbidden(suspendedMessage)
	}

	return api.OK(sessionForUser(r, &user, &tenant, sessionTTL))
}

// Logout is a no-op for stateless tokens; clients discard the token.
func Logout(*web.Request) *web.Response {
	return web.NoContent()
}

// Me returns the authenticated account with its resolved plan. A cashier gets
// the shop identity only, without the tax and commission configuration.
func Me(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	tenant := CurrentTenant(r)

	var view any = tenant
	if user != nil && user.Role == models.RoleCashier && tenant != nil {
		view = tenant.Profile()
	}

	return api.OK(meResponse{
		User:   user,
		Tenant: view,
		Plan:   resolvePlan(r, user, tenant),
	})
}

// userAgent reads the caller's UA once for the audit trail, capped so a hostile
// header cannot bloat a row.
func userAgent(r *web.Request) string {
	const maxUserAgent = 500

	agent := r.Header.Get("User-Agent")
	if len(agent) > maxUserAgent {
		return agent[:maxUserAgent]
	}

	return agent
}

// sessionToken records a sign-in as a user_sessions row and returns a bearer
// token bound to it, so Force Logout can end the session. A failed row write is
// reported but still yields a working token: the token is stateless, so the
// sign-in stands and only the admin console's view of it is lost.
func sessionToken(r *web.Request, user *models.User, tenant *models.Tenant, ttl time.Duration) (string, error) {
	sessionID, err := security.OpenSession(r, security.NewSession{
		UserID:    user.ID,
		TenantID:  &tenant.ID,
		Role:      string(user.Role),
		IPAddress: clientip.FromRequest(r),
		UserAgent: userAgent(r),
		TTL:       ttl,
	})
	if err != nil {
		r.Report(err)

		return signedToken(r, user, tenant, ttl), nil
	}

	return IssueSession(r, user, tenant, sessionID, ttl)
}

// sessionForUser builds the API's sign-in response, recording the login as a
// user_sessions row first so the admin console can list and force-log it out.
func sessionForUser(r *web.Request, user *models.User, tenant *models.Tenant, ttl time.Duration) sessionResponse {
	signed, err := sessionToken(r, user, tenant, ttl)
	if err != nil {
		r.Report(err)
	}

	return sessionResponse{
		Token:  signed,
		User:   *user,
		Tenant: *tenant,
		Plan:   resolvePlan(r, user, tenant),
	}
}

func signedToken(r *web.Request, user *models.User, tenant *models.Tenant, ttl time.Duration) string {
	signed, err := IssueFor(r, user, tenant, "", ttl)
	if err != nil {
		r.Report(err)
	}

	return signed
}

// resolvePlan composes the tenant's tier with the caller's role so the returned
// view drives RBAC: a cashier stays on the POS-only plan, an owner follows the
// tier, and a super admin unlocks everything.
func resolvePlan(r *web.Request, user *models.User, tenant *models.Tenant) models.Plan {
	return services.PlanFor(r, user, tenant)
}

// passwordLoginGuard rejects roles that must not sign in with an email and
// password: a cashier enters only through the terminal PIN, never a password.
func passwordLoginGuard(user *models.User) *web.Response {
	if user.Role == models.RoleCashier {
		return web.Invalid("email", "Akun kasir masuk lewat terminal dengan PIN shift.")
	}

	return nil
}

// homePath is the page a role owns after signing in: the platform console for a
// super admin, the shop dashboard for an owner.
func homePath(user *models.User) string {
	if user.IsSuperAdmin() {
		return "/admin/dashboard"
	}

	return "/dashboard"
}

func invalidCredentials() *web.Response {
	return web.Invalid("email", "Email atau kata sandi salah.")
}
