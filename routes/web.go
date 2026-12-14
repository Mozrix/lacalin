package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Inertia("/", "Home").
		WithHead(head.Head{Title: "Larisa — Usaha Makin Laris, Laba Makin Tumbuh (Laba Riil Usaha)", TitleTemplate: "%s"})

	route.Inertia("/dashboard", "Dashboard").
		WithHead(head.Head{Title: "Larisa — Laba Riil Usaha | Dashboard", TitleTemplate: "%s"})

	route.Inertia("/produk", "Produk").
		WithHead(head.Head{Title: "Larisa — Manajemen Produk", TitleTemplate: "%s"})

	route.Inertia("/riwayat", "Riwayat").
		WithHead(head.Head{Title: "Larisa — Riwayat Pesanan", TitleTemplate: "%s"})

	route.Inertia("/gudang", "Gudang").
		WithHead(head.Head{Title: "Larisa — Gudang Bahan Baku", TitleTemplate: "%s"})

	route.Inertia("/pengaturan", "Pengaturan").
		WithHead(head.Head{Title: "Larisa — Pengaturan Toko & Langganan", TitleTemplate: "%s"})

	route.Inertia("/pengaturan/premium", "Pengaturan").
		WithHead(head.Head{Title: "Larisa — Pengaturan Toko & Pairing HP Kasir", TitleTemplate: "%s"})

	route.Inertia("/pengaturan/kasir", "Pengaturan/Kasir").
		WithHead(head.Head{Title: "Larisa — Manajemen Kasir & Akses POS", TitleTemplate: "%s"})

	route.Inertia("/login", "Auth/Login").
		WithHead(head.Head{Title: "Masuk — Larisa (Laba Riil Usaha)", TitleTemplate: "%s"})

	route.Inertia("/register", "Auth/Register").
		WithHead(head.Head{Title: "Daftar Uji Coba Gratis 14 Hari — Larisa (Laba Riil Usaha)", TitleTemplate: "%s"})

	route.Inertia("/kasir", "Kasir").
		WithHead(head.Head{Title: "Larisa — Kasir POS", TitleTemplate: "%s"})

	route.Inertia("/pos/terminal", "Pos/Terminal").
		WithHead(head.Head{Title: "Larisa — Terminal Kasir", TitleTemplate: "%s"})

	route.Inertia("/kasir/lock", "Kasir/Lock").
		WithHead(head.Head{Title: "Larisa — Kunci Shift Kasir", TitleTemplate: "%s"})

	route.Inertia("/admin", "Admin").
		WithHead(head.Head{Title: "Larisa — Super Admin", TitleTemplate: "%s"})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
