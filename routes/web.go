package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/admin"
	"app/handlers/authn"
	"app/handlers/billing"
	"app/handlers/cashiers"
	"app/handlers/cashiertokens"
	"app/handlers/cashiertransactions"
	"app/handlers/cashierwarehouse"
	"app/handlers/dashboard"
	"app/handlers/devicepairings"
	"app/handlers/opnames"
	"app/handlers/orders"
	"app/handlers/ordervoids"
	"app/handlers/paymentconfigs"
	"app/handlers/payments"
	"app/handlers/pos"
	"app/handlers/productrecipes"
	"app/handlers/products"
	"app/handlers/rawmaterials"
	"app/handlers/reports"
	"app/handlers/restockrequests"
	"app/handlers/restocks"
	"app/handlers/settings"
	"app/middleware/guard"
	"app/models"
)

// Web registers the Inertia pages and the forms they submit. Each action route
// calls the same service or action the JSON API uses, then redirects with a
// flash message so useForm and router work without an /api/v1 prefix.
func Web(route *routing.Router, cfg *config.Config) {
	route.Inertia("/", "Public/Home").
		WithHead(head.Head{Title: "Larisa — Usaha Makin Laris, Laba Makin Tumbuh (Laba Riil Usaha)", TitleTemplate: "%s"})

	route.Inertia("/pos/terminal", "Public/Terminal").
		WithHead(head.Head{Title: "Larisa — Terminal Kasir", TitleTemplate: "%s"})

	guest := route.Middleware(auth.RedirectIfAuthenticated{})

	guest.Get("/login", authn.ShowLogin).
		Name("login").
		WithHead(head.Head{Title: "Masuk — Larisa (Laba Riil Usaha)", TitleTemplate: "%s"})
	guest.Post("/login", authn.StoreLogin).
		Middleware(guard.NoteRateLimited{}, middleware.ThrottlePerMinute(10))
	guest.Get("/register", authn.ShowRegister).
		WithHead(head.Head{Title: "Daftar Uji Coba Gratis 14 Hari — Larisa (Laba Riil Usaha)", TitleTemplate: "%s"})
	guest.Post("/register", authn.StoreRegister).
		Middleware(guard.NoteRateLimited{}, middleware.ThrottlePerMinute(5))

	// A terminal proves the shop with its terminal token and the cashier with a
	// six-digit PIN, then keeps the shift in the session.
	route.Post("/pos/terminal/shift", authn.StoreShift).
		Middleware(guard.NoteRateLimited{}, middleware.ThrottlePerMinute(10).WithBucket("cashier-pin"))

	// Everything below needs a signed-in user; WebTenant resolves that user's
	// tenant so the page handlers and the RBAC gates read the same tenant.
	secured := route.Middleware(auth.Authenticate{}, authn.WebTenant{})

	secured.Post("/logout", authn.DestroySession)

	owner := authn.Role{Name: models.RoleOwner}
	pro := authn.RequireTier{Min: models.TierPro}
	premium := authn.RequireTier{Min: models.TierPremium}

	secured.Get("/dashboard", dashboard.Page).
		Name("dashboard").
		WithHead(head.Head{Title: "Larisa — Laba Riil Usaha | Dashboard", TitleTemplate: "%s"})
	secured.Get("/keuangan", reports.Page).
		Middleware(owner, pro).
		WithHead(head.Head{Title: "Larisa — Keuangan & Laba Bersih", TitleTemplate: "%s"})

	secured.Get("/produk", products.Page).
		Middleware(owner, pro).
		WithHead(head.Head{Title: "Larisa — Manajemen Produk", TitleTemplate: "%s"})
	secured.Post("/produk", products.StorePage).Middleware(owner, pro)
	secured.Put("/produk/{id}", products.UpdatePage).Middleware(owner, pro)
	secured.Delete("/produk/{id}", products.DestroyPage).Middleware(owner, pro)
	secured.Put("/produk/{id}/resep", productrecipes.UpdatePage).Middleware(owner, pro)

	secured.Get("/gudang", rawmaterials.Page).
		Middleware(owner, pro).
		WithHead(head.Head{Title: "Larisa — Gudang Bahan Baku", TitleTemplate: "%s"})
	secured.Post("/gudang", rawmaterials.StorePage).Middleware(owner, pro)
	secured.Put("/gudang/{id}", rawmaterials.UpdatePage).Middleware(owner, pro)
	secured.Post("/gudang/{id}/restock", restocks.StorePage).Middleware(owner, pro)
	secured.Post("/gudang/{id}/opname", opnames.StorePage).Middleware(owner, pro)
	secured.Post("/gudang/restock-requests/{id}/fulfill", restockrequests.FulfilPage).Middleware(owner, pro)

	secured.Get("/riwayat", orders.Page).
		Middleware(owner, pro).
		WithHead(head.Head{Title: "Larisa — Riwayat Pesanan", TitleTemplate: "%s"})
	secured.Post("/riwayat/{order}/void", ordervoids.StorePage).Middleware(owner, pro)

	secured.Get("/pengaturan", settings.Page).
		Middleware(owner, pro).
		WithHead(head.Head{Title: "Larisa — Pengaturan Toko & Langganan", TitleTemplate: "%s"})
	secured.Get("/langganan", settings.LanggananPage).
		Middleware(owner).
		WithHead(head.Head{Title: "Larisa — Langganan Larisa", TitleTemplate: "%s"})
	// Subscription billing lives on the session routes like the counter QRIS: the
	// browser keeps its cookie and CSRF, and the owner gate — not the Pro plan
	// filter — decides who may pay, so a FREE shop can still upgrade.
	secured.Get("/langganan/qris", billing.StatusPage).Middleware(owner)
	secured.Post("/langganan/qris", billing.SubscribePage).Middleware(owner)
	secured.Put("/pengaturan", settings.UpdatePage).Middleware(owner, pro)
	secured.Post("/pengaturan/qris", paymentconfigs.StoreQRISPage).Middleware(owner, pro)
	secured.Put("/pengaturan/qris/auto-verify", paymentconfigs.AutoVerifyPage).Middleware(owner, pro)
	secured.Post("/pengaturan/qris/rotate-token", paymentconfigs.RotateListenerTokenPage).Middleware(owner, pro)
	secured.Post("/pengaturan/qris/auto-verify", paymentconfigs.UpdateAutoVerifyPage).Middleware(owner, pro)
	secured.Get("/pengaturan/premium", settings.PremiumPage).
		Middleware(owner, premium).
		WithHead(head.Head{Title: "Larisa — Pairing HP Kasir & Auto Ojol", TitleTemplate: "%s"})
	secured.Post("/pengaturan/perangkat", devicepairings.StorePage).Middleware(owner, premium)
	secured.Delete("/pengaturan/perangkat/{id}", devicepairings.DestroyPage).Middleware(owner, premium)

	secured.Get("/kasir", cashiers.Page).
		Middleware(owner).
		WithHead(head.Head{Title: "Larisa — Manajemen Kasir & Akses POS", TitleTemplate: "%s"})
	secured.Post("/kasir", cashiers.StorePage).Middleware(owner)
	secured.Put("/kasir/{id}", cashiers.UpdatePage).Middleware(owner)
	secured.Delete("/kasir/{id}", cashiers.DestroyPage).Middleware(owner)
	secured.Post("/kasir/terminal-token", cashiertokens.StorePage).Middleware(owner)

	secured.Get("/cashier", pos.Page).
		Middleware(pos.ShiftLocked{}).
		WithHead(head.Head{Title: "Larisa — Kasir POS", TitleTemplate: "%s"})
	secured.Post("/cashier/orders", orders.StorePage).Middleware(pos.ShiftLocked{})

	// QRIS at the counter lives on the session routes, not on the stateless API:
	// the browser keeps its cookie and CSRF, and the amount is priced from the
	// catalogue instead of being taken from the client.
	secured.Get("/cashier/payments/qris", payments.CurrentStatus).Middleware(pos.ShiftLocked{})
	secured.Post("/cashier/payments/qris", payments.OpenIntentPage).Middleware(pos.ShiftLocked{})
	secured.Post("/cashier/payments/{id}/confirm", payments.ConfirmPage).Middleware(pos.ShiftLocked{})
	secured.Post("/cashier/payments/{id}/cancel", payments.CancelPage).Middleware(pos.ShiftLocked{})

	secured.Get("/cashier/lock", pos.Lock).
		WithHead(head.Head{Title: "Larisa — Kunci Shift Kasir", TitleTemplate: "%s"})
	secured.Post("/cashier/unlock", pos.Unlock)

	// The cashier screens read the outlet and the cashier from the session, never
	// from the request, so one cashier never sees another's shift or another
	// shop's stock.
	cashier := secured.Middleware(authn.Role{Name: models.RoleCashier})
	cashier.Get("/cashier/warehouse", cashierwarehouse.Page).
		Middleware(pos.ShiftLocked{}).
		WithHead(head.Head{Title: "Larisa — Gudang & Stok Kasir", TitleTemplate: "%s"})
	cashier.Post("/cashier/warehouse/adjust", cashierwarehouse.Adjust).Middleware(pos.ShiftLocked{})
	cashier.Post("/cashier/restock-requests", restockrequests.Store).Middleware(pos.ShiftLocked{})
	cashier.Get("/cashier/transactions", cashiertransactions.Page).
		Middleware(pos.ShiftLocked{}).
		WithHead(head.Head{Title: "Larisa — Riwayat Transaksi Kasir", TitleTemplate: "%s"})

	// The platform console belongs to the super admin alone; owners and cashiers
	// are refused by the role gate before any console handler runs.
	console := secured.Middleware(authn.Role{Name: models.RoleSuperAdmin})
	console.Get("/admin", func(*web.Request) *web.Response {
		return web.Redirect("/admin/dashboard")
	})
	console.Get("/admin/dashboard", admin.Dashboard).
		WithHead(head.Head{Title: "Larisa — Ringkasan SaaS", TitleTemplate: "%s"})
	console.Get("/admin/tenants", admin.Tenants).
		WithHead(head.Head{Title: "Larisa — Data UMKM & Paket", TitleTemplate: "%s"})
	console.Patch("/admin/tenants/{id}/subscription", admin.UpdateSubscription)
	console.Get("/admin/sessions", admin.SessionsPage).
		WithHead(head.Head{Title: "Larisa — Sesi Aktif", TitleTemplate: "%s"})
	console.Post("/admin/sessions/{id}/revoke", admin.RevokeSessionPage)
	console.Get("/admin/security-logs", admin.SecurityLogsPage).
		WithHead(head.Head{Title: "Larisa — Log Keamanan", TitleTemplate: "%s"})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
