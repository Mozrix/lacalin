package bootstrap

import (
	"net/netip"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/handlers/authn"
	"app/jobs"
	"app/listeners"
	"app/middleware/guard"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/support/clientip"
)

func Options() laravel.Options {
	// TRUSTED_PROXIES lists the reverse proxies—the Docker bridge gateway, a
	// Caddy or Nginx in front of the app—whose X-Forwarded-For and X-Real-IP
	// headers describe the visitor. Empty trusts nobody, so the peer address is
	// used and a forged header is ignored.
	var trustedProxies []netip.Prefix

	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Users: []laravel.UserProvider{laravel.Users[models.User](models.Users{})},
		Configure: func(cfg *config.Config, env *config.Env) {
			trustedProxies = env.Value("TRUSTED_PROXIES", []netip.Prefix(nil), func(raw string) ([]netip.Prefix, error) {
				return clientip.ParseTrustedProxies(strings.Split(raw, ","))
			})
			clientip.SetTrusted(trustedProxies)
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// Trusting the same proxies in Laravel keeps the forwarded headers
			// on the request instead of stripping them before our code reads
			// them, and makes the rate limiter bucket per visitor rather than
			// per gateway.
			if len(trustedProxies) > 0 {
				m.Proxies = proxyCIDRs(trustedProxies)
			}

			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})

			// Production hardening: a compact access log on stdout and the
			// SQL-injection tripwire. Both are cheap and neither changes a
			// response, so they run on every surface.
			if cfg.App.Env == config.Production {
				m.Global.Append(guard.AccessLog{})
			}
			m.Global.Append(guard.SQLIProbe{})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

// proxyCIDRs turns the parsed proxy prefixes back into the CIDR strings
// Laravel's proxy trust list takes.
func proxyCIDRs(prefixes []netip.Prefix) []string {
	cidrs := make([]string, 0, len(prefixes))
	for _, prefix := range prefixes {
		cidrs = append(cidrs, prefix.String())
	}

	return cidrs
}

func share(r *web.Request) (inertia.Props, error) {
	props := inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
	}

	user := models.CurrentUser(r)
	if user == nil {
		return props, nil
	}

	tenant := authTenant(r, user)
	if tenant == nil {
		return props, nil
	}

	account := services.AccountFor(r, user, tenant)
	props["auth.user"] = account.User
	props["auth.tenant"] = account.Tenant
	props["auth.plan"] = account.Plan

	return props, nil
}

// authTenant prefers the tenant a route middleware already resolved and falls
// back to the signed-in user's tenant, so shared props work on public pages too.
func authTenant(r *web.Request, user *models.User) *models.Tenant {
	if tenant := authn.CurrentTenant(r); tenant != nil {
		return tenant
	}

	tenant, err := model.Find[models.Tenant](r, user.TenantID)
	if err != nil {
		r.Report(err)

		return nil
	}

	return &tenant
}
