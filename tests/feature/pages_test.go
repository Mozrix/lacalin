package feature_test

import (
	"os"
	"path/filepath"
	"testing"

	"app/tests"
)

type inertiaPage struct {
	path      string
	component string
	title     string
}

var inertiaPages = []inertiaPage{
	{"/", "Public/Home", "Larisa — Usaha Makin Laris, Laba Makin Tumbuh (Laba Riil Usaha)"},
	{"/login", "Auth/Login", "Masuk — Larisa (Laba Riil Usaha)"},
	{"/register", "Auth/Register", "Daftar Uji Coba Gratis 14 Hari — Larisa (Laba Riil Usaha)"},
	{"/pos/terminal", "Public/Terminal", "Larisa — Terminal Kasir"},
}

// signedInPages need a session, so they are asserted as an owner below.
var signedInPages = []inertiaPage{
	{"/dashboard", "Owner/Dashboard", "Larisa — Laba Riil Usaha | Dashboard"},
	{"/produk", "Owner/Produk", "Larisa — Manajemen Produk"},
	{"/riwayat", "Owner/Riwayat", "Larisa — Riwayat Pesanan"},
	{"/gudang", "Owner/Gudang", "Larisa — Gudang Bahan Baku"},
	{"/keuangan", "Owner/Lapkeu", "Larisa — Keuangan & Laba Bersih"},
	{"/pengaturan", "Owner/Pengaturan", "Larisa — Pengaturan Toko & Langganan"},
	{"/pengaturan/premium", "Owner/PengaturanPremium", "Larisa — Pairing HP Kasir & Auto Ojol"},
	{"/pengaturan/kasir", "Owner/AksesKasir", "Larisa — Manajemen Kasir & Akses POS"},
	{"/cashier", "Cashier/Pos", "Larisa — Kasir POS"},
}

func TestPublicInertiaPagesRender(t *testing.T) {
	for _, page := range inertiaPages {
		t.Run(page.component, func(t *testing.T) {
			client := tests.New(t)

			client.Get(page.path).
				AssertOK().
				AssertInertia(page.component).
				AssertTitle(page.title)
		})
	}
}

func TestOwnerInertiaPagesRender(t *testing.T) {
	for _, page := range signedInPages {
		t.Run(page.component, func(t *testing.T) {
			client := tests.New(t)
			owner := register(t, client, "owner@example.com")

			client.ActingAs(&owner.User).Get(page.path).
				AssertOK().
				AssertInertia(page.component).
				AssertTitle(page.title)
			assertPageFile(t, page.component)
		})
	}
}

// TestCashierInertiaPagesRender opens a cashier shift and checks the screens
// that belong to the counter: its warehouse and its own transaction history.
func TestCashierInertiaPagesRender(t *testing.T) {
	pages := []inertiaPage{
		{"/cashier/warehouse", "Cashier/Warehouse", "Larisa — Gudang & Stok Kasir"},
		{"/cashier/transactions", "Cashier/TransactionHistory", "Larisa — Riwayat Transaksi Kasir"},
		{"/cashier/lock", "Cashier/Lock", "Larisa — Kunci Shift Kasir"},
	}

	for _, page := range pages {
		t.Run(page.component, func(t *testing.T) {
			client := tests.New(t)
			owner := register(t, client, "owner@example.com")
			cashier := createCashier(t, client, owner.Token, "Kasir Andi", "K01", "123456")
			terminal := rotateTerminalToken(t, client, owner.Token)
			openCashierShift(t, client, terminal.TerminalToken, cashier.ID.String(), "123456")

			client.Get(page.path).
				AssertOK().
				AssertInertia(page.component).
				AssertTitle(page.title)
			assertPageFile(t, page.component)
		})
	}
}

// assertPageFile keeps Inertia component names honest: the framework only checks
// resources/js/pages itself, and the pages now live per role.
func assertPageFile(t *testing.T, component string) {
	t.Helper()

	path := filepath.Join("..", "..", "resources", "js", "pages", filepath.FromSlash(component)+".tsx")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected the Inertia page %q at %s: %v", component, path, err)
	}
}
