package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/admin"
	"app/handlers/authn"
	"app/handlers/billing"
	"app/handlers/cashiers"
	"app/handlers/cashiertokens"
	"app/handlers/devicepairings"
	"app/handlers/opnames"
	"app/handlers/orders"
	"app/handlers/ordervoids"
	"app/handlers/paymentconfigs"
	"app/handlers/paymentlisteners"
	"app/handlers/payments"
	"app/handlers/productrecipes"
	"app/handlers/products"
	"app/handlers/rawmaterials"
	"app/handlers/reports"
	"app/handlers/restocks"
	"app/handlers/settings"
	"app/handlers/terminalinfo"
	"app/middleware/guard"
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
	auth.Post("/register", authn.Store).
		Middleware(guard.NoteRateLimited{}, middleware.ThrottlePerMinute(5))
	auth.Post("/login", authn.Login).
		Middleware(guard.NoteRateLimited{}, middleware.ThrottlePerMinute(10))
	auth.Post("/cashier-pin", authn.CashierPIN).
		Middleware(guard.NoteRateLimited{}, middleware.ThrottlePerMinute(10).WithBucket("cashier-pin"))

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

	// QRIS payments at the counter: open a charge, read its status, and settle
	// it by hand when the listener misses the transfer.
	secured.Get("/pos/payments/qris", payments.Current)
	secured.Post("/pos/payments/qris", payments.StoreQRIS)
	secured.Post("/pos/payments/{id}/confirm", payments.Confirm)

	// The owner's Android notification listener posts what it saw here, signed
	// by the listener token whose hash the shop stored.
	api.Post("/webhooks/payment-listener", paymentlisteners.Store)

	// Owner settings: the shop's static QRIS sticker and its listener token.
	secured.Get("/owner/payment-config/qris", paymentconfigs.Show).Middleware(owner)
	secured.Post("/owner/payment-config/qris", paymentconfigs.StoreQRIS).Middleware(owner)
	secured.Put("/owner/payment-config/qris", paymentconfigs.AutoVerify).Middleware(owner)

	// Larisa subscription billing, paid with a QRIS invoice carrying a unique
	// three-digit code.
	secured.Get("/owner/billing/subscribe", billing.Show).Middleware(owner)
	secured.Post("/owner/billing/subscribe", billing.Subscribe).Middleware(owner)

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

	// The super admin console's JSON surface: active sessions with Force Logout
	// and the security audit trail. The role gate refuses every other caller
	// before the handler runs.
	console := secured.Middleware(authn.Role{Name: models.RoleSuperAdmin})
	console.Get("/admin/sessions", admin.Sessions)
	console.Post("/admin/sessions/{id}/revoke", admin.RevokeSession)
	console.Get("/admin/security-logs", admin.SecurityLogs)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
