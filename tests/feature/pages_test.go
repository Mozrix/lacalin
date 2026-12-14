package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheLandingPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").
		AssertOK().
		AssertInertia("Home").
		AssertTitle("Larisa — Usaha Makin Laris, Laba Makin Tumbuh (Laba Riil Usaha)")
}

func TestTheLoginPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").
		AssertOK().
		AssertInertia("Auth/Login").
		AssertTitle("Masuk — Larisa (Laba Riil Usaha)")
}

func TestTheRegistrationPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/register").
		AssertOK().
		AssertInertia("Auth/Register").
		AssertTitle("Daftar Uji Coba Gratis 14 Hari — Larisa (Laba Riil Usaha)")
}

func TestTheOwnerDashboardRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard").
		AssertTitle("Larisa — Laba Riil Usaha | Dashboard")
}

func TestTheProductPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/produk").
		AssertOK().
		AssertInertia("Produk").
		AssertTitle("Larisa — Manajemen Produk")
}

func TestTheOrderHistoryPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/riwayat").
		AssertOK().
		AssertInertia("Riwayat").
		AssertTitle("Larisa — Riwayat Pesanan")
}

func TestTheWarehousePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/gudang").
		AssertOK().
		AssertInertia("Gudang").
		AssertTitle("Larisa — Gudang Bahan Baku")
}

func TestTheStoreSettingsPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/pengaturan").
		AssertOK().
		AssertInertia("Pengaturan").
		AssertTitle("Larisa — Pengaturan Toko & Langganan")
}

func TestThePremiumSettingsPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/pengaturan/premium").
		AssertOK().
		AssertInertia("Pengaturan").
		AssertTitle("Larisa — Pengaturan Toko & Pairing HP Kasir")
}

func TestTheCashierManagementPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/pengaturan/kasir").
		AssertOK().
		AssertInertia("Pengaturan/Kasir").
		AssertTitle("Larisa — Manajemen Kasir & Akses POS")
}

func TestTheTerminalPOSPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/pos/terminal").
		AssertOK().
		AssertInertia("Pos/Terminal").
		AssertTitle("Larisa — Terminal Kasir")
}

func TestTheCashierShellRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/kasir").
		AssertOK().
		AssertInertia("Kasir").
		AssertTitle("Larisa — Kasir POS")
}

func TestTheCashierLockScreenRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/kasir/lock").
		AssertOK().
		AssertInertia("Kasir/Lock").
		AssertTitle("Larisa — Kunci Shift Kasir")
}

func TestTheSuperAdminShellRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/admin").
		AssertOK().
		AssertInertia("Admin").
		AssertTitle("Larisa — Super Admin")
}
