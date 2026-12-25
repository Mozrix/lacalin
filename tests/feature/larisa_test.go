package feature_test

import (
	"fmt"
	"net/http"
	"testing"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/handlers/authn"
	"app/models"
	"app/tests"
)

type session struct {
	Token  string        `json:"token"`
	User   models.User   `json:"user"`
	Tenant models.Tenant `json:"tenant"`
}

type envelope[T any] struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Data    T      `json:"data"`
}

type created struct {
	ID uuid.UUID `json:"id"`
}

type materialResponse struct {
	ID           uuid.UUID       `json:"id"`
	CurrentStock numeric.Decimal `json:"current_stock"`
}

type orderResponse struct {
	Order struct {
		ID uuid.UUID `json:"id"`
	} `json:"order"`
	Products []struct {
		ID             uuid.UUID `json:"id"`
		AvailableStock *int      `json:"available_stock"`
	} `json:"products"`
}

type financeResponse struct {
	Daily []struct {
		Date       string          `json:"date"`
		GrossSales numeric.Decimal `json:"gross_sales"`
		COGS       numeric.Decimal `json:"cogs"`
	} `json:"daily"`
}

// dailyTotals sums the daily-only payload so tests can assert period totals.
func dailyTotals(t *testing.T, report financeResponse) (gross, cogs numeric.Decimal) {
	t.Helper()

	gross, cogs = numeric.MustParse("0"), numeric.MustParse("0")
	for _, day := range report.Daily {
		gross = gross.Add(day.GrossSales)
		cogs = cogs.Add(day.COGS)
	}

	return gross, cogs
}

func register(t *testing.T, client *laraveltest.Client, email string) session {
	t.Helper()

	return client.PostJSON("/api/v1/auth/register", map[string]any{
		"business_name":         "Kopi Senja",
		"full_name":             "Pemilik",
		"email":                 email,
		"password":              "password123",
		"password_confirmation": "password123",
	}).AssertCreated().JSON[envelope[session]]().Data
}

func createProduct(t *testing.T, client *laraveltest.Client, token, name string, price, hpp int) uuid.UUID {
	t.Helper()

	return client.WithToken(token).PostJSON("/api/v1/products", map[string]any{
		"category":      "Kopi",
		"name":          name,
		"selling_price": price,
		"hpp_amount":    hpp,
	}).AssertCreated().JSON[created]().ID
}

func createMaterial(t *testing.T, client *laraveltest.Client, token string, productIDs []uuid.UUID, stock, takaran int) uuid.UUID {
	t.Helper()

	ids := make([]string, len(productIDs))
	for i, id := range productIDs {
		ids[i] = id.String()
	}

	return client.WithToken(token).PostJSON("/api/v1/raw-materials", map[string]any{
		"name":            "Susu UHT",
		"base_unit":       "ml",
		"current_stock":   stock,
		"min_stock_alert": 0,
		"recipes": []any{
			map[string]any{"product_ids": ids, "quantity_required": takaran},
		},
	}).AssertCreated().JSON[created]().ID
}

func materialStock(t *testing.T, client *laraveltest.Client, token string, id uuid.UUID) numeric.Decimal {
	t.Helper()

	return client.WithToken(token).GetJSON(fmt.Sprintf("/api/v1/raw-materials/%s", id)).
		AssertOK().JSON[materialResponse]().CurrentStock
}

func TestRegisterIssuesTokenAndPremiumTrial(t *testing.T) {
	client := tests.New(t)

	got := register(t, client, "owner@example.com")

	if got.Token == "" {
		t.Fatal("expected a bearer token")
	}
	if got.Tenant.SubscriptionTier != models.TierPremium {
		t.Fatalf("expected PREMIUM trial, got %q", got.Tenant.SubscriptionTier)
	}
	if got.User.Role != models.RoleOwner {
		t.Fatalf("expected OWNER role, got %q", got.User.Role)
	}
}

func TestLoginReturnsToken(t *testing.T) {
	client := tests.New(t)
	register(t, client, "owner@example.com")

	got := client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    "owner@example.com",
		"password": "password123",
	}).AssertOK().JSON[envelope[session]]().Data

	if got.Token == "" {
		t.Fatal("expected a bearer token from login")
	}
}

func TestProtectedRoutesRequireAToken(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/products").AssertUnauthorized()
}

func TestExpiredTrialFallsToFreeAndLocksBackOffice(t *testing.T) {
	client := tests.New(t)
	session := register(t, client, "free@example.com")

	if _, err := db.Exec(client.Context(), "update tenants set trial_ends_at = now() - interval '2 days' where id = ?", session.Tenant.ID); err != nil {
		t.Fatalf("failed to expire trial: %v", err)
	}

	// POS stays open on the FREE plan.
	client.WithToken(session.Token).GetJSON("/api/v1/products").AssertOK()

	// Back-office is locked once the trial lapses.
	client.WithToken(session.Token).GetJSON("/api/v1/reports/finance").AssertForbidden()
	client.WithToken(session.Token).PostJSON("/api/v1/products", map[string]any{
		"category":      "Kopi",
		"name":          "Latte",
		"selling_price": 20000,
		"hpp_amount":    7000,
	}).AssertForbidden()
}

func TestMeExposesResolvedPlan(t *testing.T) {
	client := tests.New(t)
	session := register(t, client, "plan@example.com")

	client.WithToken(session.Token).GetJSON("/api/v1/me").
		AssertOK().
		AssertJSONPath("data.plan.tier", "PREMIUM").
		AssertJSONPath("data.plan.is_trial", true)
}

func TestAccountOlderThanFourteenDaysFallsToFree(t *testing.T) {
	client := tests.New(t)
	session := register(t, client, "aging@example.com")

	if _, err := db.Exec(client.Context(), "update tenants set created_at = now() - interval '20 days' where id = ?", session.Tenant.ID); err != nil {
		t.Fatalf("failed to age the account: %v", err)
	}

	client.WithToken(session.Token).GetJSON("/api/v1/me").
		AssertOK().
		AssertJSONPath("data.plan.tier", "FREE").
		AssertJSONPath("data.plan.is_trial", false).
		AssertJSONPath("data.plan.manage_products", false)

	// Only the kasir stays reachable once the 14-day window lapses.
	client.WithToken(session.Token).GetJSON("/api/v1/products").AssertOK()
	client.WithToken(session.Token).GetJSON("/api/v1/reports/finance").AssertForbidden()
}

func TestCashierRoleIsLockedToPOS(t *testing.T) {
	client := tests.New(t)
	owner := register(t, client, "owner@example.com")

	tenant, err := model.Find[models.Tenant](client.Context(), owner.Tenant.ID)
	if err != nil {
		t.Fatalf("failed to load tenant: %v", err)
	}

	kasirEmail := "kasir@example.com"
	kasir := client.Create(factories.User.State(factories.Cashier).For("tenant", tenant), func(user *models.User) {
		user.FullName = "Kasir Andi"
		user.Email = &kasirEmail
	})

	login := client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    *kasir.Email,
		"password": "password",
	}).AssertOK().JSON[envelope[session]]().Data

	client.WithToken(login.Token).GetJSON("/api/v1/me").
		AssertOK().
		AssertJSONPath("data.plan.role", "CASHIER").
		AssertJSONPath("data.plan.manage_products", false).
		AssertJSONPath("data.plan.ojol_sync", false)

	// POS is reachable, the back-office is not.
	client.WithToken(login.Token).GetJSON("/api/v1/products").AssertOK()
	client.WithToken(login.Token).GetJSON("/api/v1/reports/finance").AssertForbidden()
}

func TestCashierCannotMutateInventoryOrVoid(t *testing.T) {
	client := tests.New(t)
	owner := register(t, client, "owner@example.com")

	tenant, err := model.Find[models.Tenant](client.Context(), owner.Tenant.ID)
	if err != nil {
		t.Fatalf("failed to load tenant: %v", err)
	}

	kasirEmail := "kasir-mutate@example.com"
	kasir := client.Create(factories.User.State(factories.Cashier).For("tenant", tenant), func(user *models.User) {
		user.Email = &kasirEmail
	})

	login := client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    *kasir.Email,
		"password": "password",
	}).AssertOK().JSON[envelope[session]]().Data

	matcha := createProduct(t, client, owner.Token, "Matcha", 15000, 5000)
	material := createMaterial(t, client, owner.Token, []uuid.UUID{matcha}, 5000, 100)

	client.WithToken(login.Token).PostJSON(fmt.Sprintf("/api/v1/raw-materials/%s/restocks", material), map[string]any{
		"quantity": 10,
	}).AssertForbidden()

	client.WithToken(login.Token).PostJSON("/api/v1/orders/00000000-0000-0000-0000-000000000000/voids", map[string]any{}).
		AssertForbidden()
}

func TestIngestScopedTokenIsRejected(t *testing.T) {
	client := tests.New(t)
	owner := register(t, client, "owner@example.com")

	tenant, err := model.Find[models.Tenant](client.Context(), owner.Tenant.ID)
	if err != nil {
		t.Fatalf("failed to load tenant: %v", err)
	}

	ingest, err := authn.Issue(client.Context(), &owner.User, &tenant, "INGEST_ONLY")
	if err != nil {
		t.Fatalf("failed to issue ingest token: %v", err)
	}

	client.WithToken(ingest).GetJSON("/api/v1/products").AssertUnauthorized()
}

func TestDerivedStockReflectsTheMostCriticalMaterial(t *testing.T) {
	client := tests.New(t)
	session := register(t, client, "owner@example.com")

	matcha := createProduct(t, client, session.Token, "Matcha", 15000, 5000)
	createMaterial(t, client, session.Token, []uuid.UUID{matcha}, 5000, 100)

	client.WithToken(session.Token).GetJSON("/api/v1/products").
		AssertOK().
		AssertJSONPath("0.available_stock", 50)
}

func TestCheckoutDeductsStockAndRefusesVoidOfPaidOrder(t *testing.T) {
	client := tests.New(t)
	session := register(t, client, "owner@example.com")

	matcha := createProduct(t, client, session.Token, "Matcha", 15000, 5000)
	material := createMaterial(t, client, session.Token, []uuid.UUID{matcha}, 5000, 100)

	checkout := client.WithToken(session.Token).PostJSON("/api/v1/orders", map[string]any{
		"channel":            "DINE_IN",
		"service_identifier": "Meja 04",
		"items":              []any{map[string]any{"product_id": matcha.String(), "quantity": 4}},
	}).AssertCreated().JSON[orderResponse]()

	if stock := materialStock(t, client, session.Token, material); !stock.Equal(numeric.MustParse("4600")) {
		t.Fatalf("expected 4600 ml after checkout, got %s", stock)
	}
	if len(checkout.Products) != 1 || checkout.Products[0].AvailableStock == nil || *checkout.Products[0].AvailableStock != 46 {
		t.Fatalf("expected 46 portions left, got %+v", checkout.Products)
	}

	// A settled sale is immutable: only a PENDING_PAYMENT draft may be voided.
	client.WithToken(session.Token).PostJSON(fmt.Sprintf("/api/v1/orders/%s/voids", checkout.Order.ID), map[string]any{}).
		AssertStatus(http.StatusConflict)

	if stock := materialStock(t, client, session.Token, material); !stock.Equal(numeric.MustParse("4600")) {
		t.Fatalf("expected 4600 ml after a refused void, got %s", stock)
	}
}

func TestDuplicateRecipeEntriesAreRejected(t *testing.T) {
	client := tests.New(t)
	session := register(t, client, "owner@example.com")

	matcha := createProduct(t, client, session.Token, "Matcha", 15000, 5000)
	material := createMaterial(t, client, session.Token, []uuid.UUID{matcha}, 5000, 100)

	client.WithToken(session.Token).PostJSON("/api/v1/raw-materials", map[string]any{
		"name":            "Susu UHT",
		"base_unit":       "ml",
		"current_stock":   5000,
		"min_stock_alert": 0,
		"recipes": []any{
			map[string]any{"product_ids": []string{matcha.String()}, "quantity_required": 100},
			map[string]any{"product_ids": []string{matcha.String()}, "quantity_required": 120},
		},
	}).AssertUnprocessable()

	client.WithToken(session.Token).PutJSON(fmt.Sprintf("/api/v1/products/%s/recipes", matcha), map[string]any{
		"items": []any{
			map[string]any{"raw_material_id": material.String(), "quantity_required": 50},
			map[string]any{"raw_material_id": material.String(), "quantity_required": 60},
		},
	}).AssertUnprocessable()
}

func TestCheckoutRejectsAShortCart(t *testing.T) {
	client := tests.New(t)
	session := register(t, client, "owner@example.com")

	matcha := createProduct(t, client, session.Token, "Matcha", 15000, 5000)
	createMaterial(t, client, session.Token, []uuid.UUID{matcha}, 5000, 100)

	client.WithToken(session.Token).PostJSON("/api/v1/orders", map[string]any{
		"channel":            "TAKEAWAY",
		"service_identifier": "A-12",
		"items":              []any{map[string]any{"product_id": matcha.String(), "quantity": 60}},
	}).AssertUnprocessable()
}

func TestFinanceReportSumsCompletedOrders(t *testing.T) {
	client := tests.New(t)
	session := register(t, client, "owner@example.com")

	matcha := createProduct(t, client, session.Token, "Matcha", 15000, 5000)
	createMaterial(t, client, session.Token, []uuid.UUID{matcha}, 5000, 100)

	client.WithToken(session.Token).PostJSON("/api/v1/orders", map[string]any{
		"channel":            "TAKEAWAY",
		"service_identifier": "A-12",
		"items":              []any{map[string]any{"product_id": matcha.String(), "quantity": 2}},
	}).AssertCreated()

	report := client.WithToken(session.Token).GetJSON("/api/v1/reports/finance").
		AssertOK().JSON[financeResponse]()

	if len(report.Daily) != 1 {
		t.Fatalf("expected 1 daily row, got %d", len(report.Daily))
	}
	gross, cogs := dailyTotals(t, report)
	if !gross.Equal(numeric.MustParse("30000")) {
		t.Fatalf("expected gross 30000, got %s", gross)
	}
	if !cogs.Equal(numeric.MustParse("10000")) {
		t.Fatalf("expected cogs 10000, got %s", cogs)
	}
}
