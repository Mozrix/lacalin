package feature_test

import (
	"net/http"
	"strings"
	"testing"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/tests"
)

type terminalToken struct {
	TerminalToken string `json:"terminal_token"`
	TerminalURL   string `json:"terminal_url"`
}

type terminalCashier struct {
	ID          uuid.UUID `json:"id"`
	FullName    string    `json:"full_name"`
	CashierCode *string   `json:"cashier_code"`
}

type terminalInfo struct {
	BusinessName string            `json:"business_name"`
	Cashiers     []terminalCashier `json:"cashiers"`
}

type cashierSummary struct {
	ID                uuid.UUID `json:"id"`
	FullName          string    `json:"full_name"`
	CashierCode       *string   `json:"cashier_code"`
	IsActive          bool      `json:"is_active"`
	PINStatus         string    `json:"pin_status"`
	TransactionsToday int       `json:"transactions_today"`
}

type deletedCashier struct {
	ID          uuid.UUID `json:"id"`
	Deactivated bool      `json:"deactivated"`
}

func rotateTerminalToken(t *testing.T, client *laraveltest.Client, token string) terminalToken {
	t.Helper()

	return client.WithToken(token).
		PostJSON("/api/v1/cashiers/terminal-token/rotate", map[string]any{}).
		AssertCreated().
		JSON[envelope[terminalToken]]().Data
}

func createCashier(t *testing.T, client *laraveltest.Client, token, name, code, pin string) cashierSummary {
	t.Helper()

	return client.WithToken(token).
		PostJSON("/api/v1/cashiers", map[string]any{
			"full_name":    name,
			"cashier_code": code,
			"pin":          pin,
		}).
		AssertCreated().
		JSON[envelope[cashierSummary]]().Data
}

func signInCashier(t *testing.T, client *laraveltest.Client, terminal string, cashierID uuid.UUID, pin string) string {
	t.Helper()

	return client.PostJSON("/api/v1/auth/cashier-pin", map[string]any{
		"terminal_token": terminal,
		"cashier_id":     cashierID.String(),
		"pin":            pin,
	}).AssertOK().JSON[envelope[session]]().Data.Token
}

func TestOwnerRotatesTerminalTokenAndTerminalListsCashiers(t *testing.T) {
	client := tests.New(t)
	owner := register(t, client, "owner@example.com")

	cashier := createCashier(t, client, owner.Token, "Kasir Andi", "K01", "123456")
	if cashier.PINStatus != "ACTIVE" || cashier.TransactionsToday != 0 {
		t.Fatalf("expected an active cashier with no sales, got %+v", cashier)
	}

	first := rotateTerminalToken(t, client, owner.Token)
	if len(first.TerminalToken) != 64 {
		t.Fatalf("expected a 32-byte hex token, got %q", first.TerminalToken)
	}
	if !strings.Contains(first.TerminalURL, "/pos/terminal?terminal="+first.TerminalToken) {
		t.Fatalf("expected the terminal URL to carry the token, got %q", first.TerminalURL)
	}

	client.WithHeader("X-Terminal-Token", first.TerminalToken).
		GetJSON("/api/v1/pos/terminal-info").
		AssertOK().
		AssertJSONPath("data.business_name", "Kopi Senja").
		AssertJSONCount("data.cashiers", 1).
		AssertJSONPath("data.cashiers.0.id", cashier.ID).
		AssertJSONMissingPath("data.cashiers.0.pin_hash").
		AssertJSONMissingPath("data.cashiers.0.pin_failed_attempts")

	second := rotateTerminalToken(t, client, owner.Token)
	if second.TerminalToken == first.TerminalToken {
		t.Fatal("expected rotation to mint a different terminal token")
	}

	client.WithHeader("X-Terminal-Token", first.TerminalToken).
		GetJSON("/api/v1/pos/terminal-info").
		AssertUnauthorized()
	client.WithHeader("X-Terminal-Token", second.TerminalToken).
		GetJSON("/api/v1/pos/terminal-info").
		AssertOK()

	if fetched := client.WithHeader("X-Terminal-Token", second.TerminalToken).
		GetJSON("/api/v1/pos/terminal-info").JSON[envelope[terminalInfo]]().Data; fetched.BusinessName != "Kopi Senja" {
		t.Fatalf("expected the business name, got %q", fetched.BusinessName)
	}
}

func TestCashierPINLocksAfterFiveFailures(t *testing.T) {
	client := tests.New(t)
	owner := register(t, client, "owner@example.com")
	cashier := createCashier(t, client, owner.Token, "Kasir Andi", "K01", "123456")
	terminal := rotateTerminalToken(t, client, owner.Token)

	for attempt := 1; attempt <= 5; attempt++ {
		client.PostJSON("/api/v1/auth/cashier-pin", map[string]any{
			"terminal_token": terminal.TerminalToken,
			"cashier_id":     cashier.ID.String(),
			"pin":            "000000",
		}).AssertUnauthorized()
	}

	client.WithToken(owner.Token).GetJSON("/api/v1/cashiers").
		AssertOK().
		AssertJSONPath("data.cashiers.0.pin_status", "LOCKED")

	client.PostJSON("/api/v1/auth/cashier-pin", map[string]any{
		"terminal_token": terminal.TerminalToken,
		"cashier_id":     cashier.ID.String(),
		"pin":            "123456",
	}).AssertStatus(http.StatusLocked)

	client.Travel(16 * time.Minute)

	signed := signInCashier(t, client, terminal.TerminalToken, cashier.ID, "123456")
	client.WithToken(signed).GetJSON("/api/v1/me").
		AssertOK().
		AssertJSONPath("data.plan.role", "CASHIER")

	client.WithToken(owner.Token).GetJSON("/api/v1/cashiers").
		AssertOK().
		AssertJSONPath("data.cashiers.0.pin_status", "ACTIVE")

	client.TravelBack()
}

func TestCashierEndpointsAreTenantScoped(t *testing.T) {
	client := tests.New(t)
	alpha := register(t, client, "alpha@example.com")
	beta := register(t, client, "beta@example.com")

	betaCashier := createCashier(t, client, beta.Token, "Kasir Beta", "B01", "654321")
	alphaTerminal := rotateTerminalToken(t, client, alpha.Token)
	betaTerminal := rotateTerminalToken(t, client, beta.Token)

	client.PostJSON("/api/v1/auth/cashier-pin", map[string]any{
		"terminal_token": alphaTerminal.TerminalToken,
		"cashier_id":     betaCashier.ID.String(),
		"pin":            "654321",
	}).AssertUnauthorized()

	client.WithToken(alpha.Token).
		PutJSON("/api/v1/cashiers/"+betaCashier.ID.String(), map[string]any{"full_name": "Stolen"}).
		AssertNotFound()
	client.WithToken(alpha.Token).
		DeleteJSON("/api/v1/cashiers/" + betaCashier.ID.String()).
		AssertNotFound()
	client.WithToken(alpha.Token).GetJSON("/api/v1/cashiers").
		AssertOK().
		AssertJSONCount("data.cashiers", 0)

	cashierToken := signInCashier(t, client, betaTerminal.TerminalToken, betaCashier.ID, "654321")
	client.WithToken(cashierToken).GetJSON("/api/v1/cashiers").AssertForbidden()
	client.WithToken(cashierToken).
		PostJSON("/api/v1/cashiers/terminal-token/rotate", map[string]any{}).
		AssertForbidden()
}

func TestDeletingCashierWithSalesDeactivatesInsteadOfRemoving(t *testing.T) {
	client := tests.New(t)
	owner := register(t, client, "owner@example.com")

	seller := createCashier(t, client, owner.Token, "Kasir Andi", "K01", "123456")
	spare := createCashier(t, client, owner.Token, "Kasir Budi", "K02", "654321")

	tenant, err := model.Find[models.Tenant](client.Context(), owner.Tenant.ID)
	if err != nil {
		t.Fatalf("failed to load tenant: %v", err)
	}

	order := models.Order{
		TenantID:    tenant.ID,
		CashierID:   &seller.ID,
		OrderNumber: "TEST-0001",
		Channel:     models.ChannelDineIn,
		Status:      models.StatusCompleted,
		GrossAmount: numeric.MustParse("15000"),
		NetPayout:   numeric.MustParse("15000"),
	}
	if err := model.Create(client.Context(), &order); err != nil {
		t.Fatalf("failed to record an order: %v", err)
	}

	client.WithToken(owner.Token).
		DeleteJSON("/api/v1/cashiers/"+seller.ID.String()).
		AssertOK().
		AssertJSONPath("data.deactivated", true)
	client.WithToken(owner.Token).GetJSON("/api/v1/cashiers").
		AssertOK().
		AssertJSONCount("data.cashiers", 2).
		AssertJSONPath("data.cashiers.0.is_active", false).
		AssertJSONPath("data.cashiers.0.transactions_today", 1)

	client.WithToken(owner.Token).
		DeleteJSON("/api/v1/cashiers/"+spare.ID.String()).
		AssertOK().
		AssertJSONPath("data.deactivated", false)
	if _, err := model.Find[models.User](client.Context(), spare.ID); !db.IsNotFound(err) {
		t.Fatalf("expected the cashier without sales to be removed, got %v", err)
	}
}

func TestCashierPINRejectsAnyOtherSixDigitPIN(t *testing.T) {
	client := tests.New(t)
	owner := register(t, client, "owner@example.com")
	cashier := createCashier(t, client, owner.Token, "Kasir Andi", "K01", "123456")
	terminal := rotateTerminalToken(t, client, owner.Token)

	for _, pin := range []string{"000000", "111111", "123457"} {
		client.PostJSON("/api/v1/auth/cashier-pin", map[string]any{
			"terminal_token": terminal.TerminalToken,
			"cashier_id":     cashier.ID.String(),
			"pin":            pin,
		}).AssertUnauthorized()
	}

	client.WithToken(owner.Token).GetJSON("/api/v1/cashiers").
		AssertOK().
		AssertJSONPath("data.cashiers.0.pin_status", "ACTIVE")

	signed := signInCashier(t, client, terminal.TerminalToken, cashier.ID, "123456")
	client.WithToken(signed).GetJSON("/api/v1/me").AssertOK()
}

func TestCashierPINRequiresSixDigits(t *testing.T) {
	client := tests.New(t)
	owner := register(t, client, "owner@example.com")

	client.WithToken(owner.Token).PostJSON("/api/v1/cashiers", map[string]any{
		"full_name":    "Kasir Andi",
		"cashier_code": "K01",
		"pin":          "12345",
	}).AssertInvalid("pin")

	createCashier(t, client, owner.Token, "Kasir Andi", "K01", "123456")

	client.WithToken(owner.Token).PostJSON("/api/v1/cashiers", map[string]any{
		"full_name":    "Kasir Budi",
		"cashier_code": "K01",
		"pin":          "654321",
	}).AssertInvalid("cashier_code")
}
