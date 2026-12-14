package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/authn"
	"app/handlers/cashiers"
	"app/handlers/cashiertokens"
	"app/handlers/devicepairings"
	"app/handlers/opnames"
	"app/handlers/orders"
	"app/handlers/ordervoids"
	"app/handlers/productrecipes"
	"app/handlers/products"
	"app/handlers/rawmaterials"
	"app/handlers/reports"
	"app/handlers/restocks"
	"app/handlers/settings"
	"app/handlers/terminalinfo"
	"app/models"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	// RBAC gates: role (owner) and minimum plan tier (pro/premium). A super
	// admin bypasses both, and a live 14-day trial resolves to the top tier.
	owner := authn.Role{Name: models.RoleOwner}
	pro := authn.RequireTier{Min: models.TierPro}
	premium := authn.RequireTier{Min: models.TierPremium}

	api := route.Prefix("/v1")

	auth := api.Prefix("/auth")
	auth.Post("/register", authn.Store).Middleware(middleware.ThrottlePerMinute(5))
	auth.Post("/login", authn.Login).Middleware(middleware.ThrottlePerMinute(10))
	auth.Post("/cashier-pin", authn.CashierPIN).
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("cashier-pin"))

	// The POS terminal resolves its shop and cashier list from the owner-issued
	// terminal token before any user has signed in.
	api.Get("/pos/terminal-info", terminalinfo.Show)

	secured := api.Middleware(authn.Authenticate{})
	secured.Post("/auth/logout", authn.Logout)
	secured.Get("/me", authn.Me)

	// Point of sale is available on every plan, including FREE and CASHIER.
	secured.Get("/products", products.Index)
	secured.Get("/products/{id}", products.Show)
	secured.Get("/orders", orders.Index)
	secured.Get("/orders/{order}", orders.Show)
	secured.Post("/orders", orders.Store)
	secured.Post("/orders/{order}/voids", ordervoids.Store).Middleware(owner, pro)

	// Back-office (owner on Pro or Premium).
	secured.Post("/products", products.Store).Middleware(owner, pro)
	secured.Put("/products/{id}", products.Update).Middleware(owner, pro)
	secured.Delete("/products/{id}", products.Destroy).Middleware(owner, pro)
	secured.Put("/products/{id}/recipes", productrecipes.Update).Middleware(owner, pro)

	secured.Get("/raw-materials", rawmaterials.Index).Middleware(owner, pro)
	secured.Post("/raw-materials", rawmaterials.Store).Middleware(owner, pro)
	secured.Get("/raw-materials/{id}", rawmaterials.Show).Middleware(owner, pro)
	secured.Put("/raw-materials/{id}", rawmaterials.Update).Middleware(owner, pro)
	secured.Get("/raw-materials/{id}/movements", rawmaterials.Movements).Middleware(owner, pro)
	secured.Post("/raw-materials/{id}/restocks", restocks.Store).Middleware(owner, pro)
	secured.Post("/raw-materials/{id}/opnames", opnames.Store).Middleware(owner, pro)

	secured.Get("/reports/finance", reports.Finance).Middleware(owner, pro)

	secured.Get("/settings", settings.Show).Middleware(owner, pro)
	secured.Put("/settings", settings.Update).Middleware(owner, pro)

	// Cashier accounts and the POS terminal token stay with the owner and never
	// cross tenants.
	secured.Get("/cashiers", cashiers.Index).Middleware(owner)
	secured.Post("/cashiers", cashiers.Store).Middleware(owner)
	secured.Post("/cashiers/terminal-token/rotate", cashiertokens.Store).Middleware(owner)
	secured.Put("/cashiers/{id}", cashiers.Update).Middleware(owner)
	secured.Delete("/cashiers/{id}", cashiers.Destroy).Middleware(owner)

	devices := secured.Middleware(owner, premium)
	devices.Get("/device-pairings", devicepairings.Index)
	devices.Post("/device-pairings", devicepairings.Store)
	devices.Delete("/device-pairings/{id}", devicepairings.Destroy)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
