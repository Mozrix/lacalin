package authn

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/api"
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
	User   *models.User   `json:"user"`
	Tenant *models.Tenant `json:"tenant"`
	Plan   models.Plan    `json:"plan"`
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

	var tenant models.Tenant
	var user models.User

	err = db.Transaction(r, func(ctx context.Context) error {
		tenant = models.Tenant{BusinessName: form.BusinessName}
		if err := model.Create(ctx, &tenant); err != nil {
			return err
		}

		email := form.Email
		user = models.User{
			TenantID:     tenant.ID,
			FullName:     form.FullName,
			Email:        &email,
			PasswordHash: &hashed,
			Role:         models.RoleOwner,
			IsActive:     true,
		}

		return model.Create(ctx, &user)
	})
	if db.IsUniqueViolation(err) {
		return web.Invalid("email", "Email sudah terdaftar.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return api.Created(sessionFor(r, &user, &tenant))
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

		return invalidCredentials()
	}
	if err != nil {
		return web.Fail(err)
	}
	if !user.IsActive || !hash.From(r).CheckLogin(form.Password, user.AuthPassword()) {
		return invalidCredentials()
	}

	tenant, err := model.Find[models.Tenant](r, user.TenantID)
	if err != nil {
		return web.Fail(err)
	}

	return api.OK(sessionFor(r, &user, &tenant))
}

// Logout is a no-op for stateless tokens; clients discard the token.
func Logout(*web.Request) *web.Response {
	return web.NoContent()
}

// Me returns the authenticated account with its resolved plan.
func Me(r *web.Request) *web.Response {
	return api.OK(meResponse{
		User:   models.CurrentUser(r),
		Tenant: CurrentTenant(r),
		Plan:   resolvePlan(r, models.CurrentUser(r), CurrentTenant(r)),
	})
}

func sessionFor(r *web.Request, user *models.User, tenant *models.Tenant) sessionResponse {
	signed, err := Issue(r, user, tenant, "")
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

// resolvePlan composes the tenant's tier with the caller's role so the returned
// view drives RBAC: a cashier stays on the POS-only plan, an owner follows the
// tier, and a super admin unlocks everything.
func resolvePlan(r *web.Request, user *models.User, tenant *models.Tenant) models.Plan {
	plan := tenant.ResolvePlan(date.Now(r))

	if user == nil {
		return plan
	}

	return plan.ForRole(user.Role)
}

func invalidCredentials() *web.Response {
	return web.Invalid("email", "Email atau kata sandi salah.")
}
