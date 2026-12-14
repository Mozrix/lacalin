// Package actions holds the multi-step cashier and terminal operations shared by
// the cashier handlers and the POS sign-in flow.
package actions

import (
	"context"
	"fmt"
	"net/http"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/support/token"
)

// CashierSummary is one row of the owner's cashier list.
type CashierSummary struct {
	ID                uuid.UUID        `json:"id"`
	FullName          string           `json:"full_name"`
	CashierCode       *string          `json:"cashier_code"`
	IsActive          bool             `json:"is_active"`
	PINStatus         models.PINStatus `json:"pin_status"`
	TransactionsToday int              `json:"transactions_today"`
}

// CashierInput is the owner-entered profile of a new cashier account.
type CashierInput struct {
	FullName    string
	CashierCode string
	PIN         string
}

// CashierUpdate carries only the cashier fields the owner sent.
type CashierUpdate struct {
	FullName    *string
	CashierCode *string
	IsActive    *bool
	PIN         *string
}

// ListCashiers returns every cashier of the tenant with today's completed
// transaction count and the PIN lock state.
func ListCashiers(ctx context.Context, tenantID uuid.UUID) ([]CashierSummary, error) {
	cashiers, err := model.Query[models.User]().
		WhereEq("tenant_id", tenantID).
		WhereEq("role", models.RoleCashier).
		OrderBy("full_name").
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("list cashiers: %w", err)
	}

	summaries := make([]CashierSummary, 0, len(cashiers))
	for _, cashier := range cashiers {
		summary, err := Summarize(ctx, cashier)
		if err != nil {
			return nil, err
		}

		summaries = append(summaries, summary)
	}

	return summaries, nil
}

// Summarize describes one cashier with today's completed transaction count.
func Summarize(ctx context.Context, cashier models.User) (CashierSummary, error) {
	total, err := TransactionsToday(ctx, cashier.TenantID, cashier.ID)
	if err != nil {
		return CashierSummary{}, err
	}

	return CashierSummary{
		ID:                cashier.ID,
		FullName:          cashier.FullName,
		CashierCode:       cashier.CashierCode,
		IsActive:          cashier.IsActive,
		PINStatus:         cashier.PINStatus(date.Now(ctx)),
		TransactionsToday: total,
	}, nil
}

// TransactionsToday counts the tenant's non-cancelled orders a cashier recorded
// since the start of the current day.
func TransactionsToday(ctx context.Context, tenantID, cashierID uuid.UUID) (int, error) {
	total, err := db.Table("orders").
		WhereEq("tenant_id", tenantID).
		WhereEq("cashier_id", cashierID).
		WhereGe("ordered_at", date.StartOfDay(date.Now(ctx))).
		WhereNe("status", models.StatusCancelled).
		Count(ctx)
	if err != nil {
		return 0, fmt.Errorf("count today's orders: %w", err)
	}

	return total, nil
}

// RotateTerminalToken mints a new terminal token for the tenant and stores only
// its SHA-256 hash, so the raw token exists once in the response.
func RotateTerminalToken(ctx context.Context, tenant *models.Tenant) (string, error) {
	raw, err := token.RandomHex(32)
	if err != nil {
		return "", fmt.Errorf("rotate terminal token: %w", err)
	}

	hashed := token.Hash(raw)
	rotatedAt := date.Now(ctx)
	if err := model.Update(ctx, tenant, db.Values{
		"pos_terminal_token_hash":       hashed,
		"pos_terminal_token_updated_at": rotatedAt,
	}); err != nil {
		return "", fmt.Errorf("rotate terminal token: %w", err)
	}

	return raw, nil
}

// TenantForTerminalToken resolves the tenant that owns the presented terminal
// token, comparing hashes so the stored secret never leaves the database.
func TenantForTerminalToken(ctx context.Context, raw string) (models.Tenant, error) {
	if raw == "" {
		return models.Tenant{}, TerminalTokenRejected{}
	}

	tenant, err := model.Query[models.Tenant]().
		WhereEq("pos_terminal_token_hash", token.Hash(raw)).
		First(ctx)
	if db.IsNotFound(err) {
		return models.Tenant{}, TerminalTokenRejected{}
	}
	if err != nil {
		return models.Tenant{}, fmt.Errorf("resolve terminal token: %w", err)
	}

	return tenant, nil
}

// CreateCashier registers an active cashier with a bcrypt-hashed PIN.
func CreateCashier(ctx context.Context, tenantID uuid.UUID, input CashierInput) (models.User, error) {
	pinHash, err := hash.Make(ctx, input.PIN)
	if err != nil {
		return models.User{}, fmt.Errorf("create cashier: hash pin: %w", err)
	}

	code := input.CashierCode
	cashier := models.User{
		TenantID:    tenantID,
		FullName:    input.FullName,
		CashierCode: &code,
		PINHash:     &pinHash,
		Role:        models.RoleCashier,
		IsActive:    true,
	}
	if err := model.Create(ctx, &cashier); err != nil {
		return models.User{}, fmt.Errorf("create cashier: %w", err)
	}

	return cashier, nil
}

// UpdateCashier edits the sent profile fields; a new PIN is hashed and clears
// any lockout so the cashier can sign in immediately.
func UpdateCashier(ctx context.Context, cashier *models.User, input CashierUpdate) error {
	values := db.Values{}
	if input.FullName != nil {
		values["full_name"] = *input.FullName
	}
	if input.CashierCode != nil {
		values["cashier_code"] = *input.CashierCode
	}
	if input.IsActive != nil {
		values["is_active"] = *input.IsActive
	}
	if input.PIN != nil {
		pinHash, err := hash.Make(ctx, *input.PIN)
		if err != nil {
			return fmt.Errorf("update cashier: hash pin: %w", err)
		}

		values["pin_hash"] = pinHash
		values["pin_failed_attempts"] = 0
		values["pin_locked_until"] = nil
	}
	if len(values) == 0 {
		return nil
	}

	if err := model.Update(ctx, cashier, values); err != nil {
		return fmt.Errorf("update cashier: %w", err)
	}

	return nil
}

// DeleteCashier removes a cashier who never recorded a sale, and deactivates
// one who did so the order history keeps its attribution. The boolean reports
// whether the row was only deactivated.
func DeleteCashier(ctx context.Context, cashier *models.User) (bool, error) {
	total, err := db.Table("orders").
		WhereEq("tenant_id", cashier.TenantID).
		WhereEq("cashier_id", cashier.ID).
		Count(ctx)
	if err != nil {
		return false, fmt.Errorf("delete cashier: count orders: %w", err)
	}

	if total > 0 {
		if !cashier.IsActive {
			return true, nil
		}
		if err := model.Update(ctx, cashier, db.Values{"is_active": false}); err != nil {
			return false, fmt.Errorf("delete cashier: deactivate: %w", err)
		}

		return true, nil
	}

	if err := model.Delete(ctx, cashier); err != nil {
		return false, fmt.Errorf("delete cashier: %w", err)
	}

	return false, nil
}

// AuthenticateCashierPIN verifies a terminal token's cashier PIN. The row is
// locked while the attempt counter moves, and a missing or inactive cashier
// still burns a bcrypt comparison so timing does not reveal the account.
func AuthenticateCashierPIN(ctx context.Context, tenantID, cashierID uuid.UUID, pin string) (models.User, error) {
	var cashier models.User
	var rejected error

	err := db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := db.SelectOne[models.User](ctx,
			"select * from users where id = ? and tenant_id = ? and role = ? for update",
			cashierID, tenantID, models.RoleCashier,
		)
		if db.IsNotFound(err) {
			hash.From(ctx).CheckLogin(pin, "")
			rejected = CashierPINRejected{}

			return nil
		}
		if err != nil {
			return fmt.Errorf("authenticate cashier: load cashier: %w", err)
		}

		now := date.Now(ctx)
		if locked.IsPINLocked(now) {
			rejected = CashierLocked{Until: *locked.PINLockedUntil}

			return nil
		}
		if !locked.IsActive || locked.PINHash == nil {
			hash.From(ctx).CheckLogin(pin, "")
			rejected = CashierPINRejected{}

			return nil
		}
		if !hash.From(ctx).CheckLogin(pin, *locked.PINHash) {
			locked.RegisterFailedPIN(now)
			if _, err := db.Table("users").WhereEq("id", locked.ID).Update(ctx, db.Values{
				"pin_failed_attempts": locked.PINFailAttempts,
				"pin_locked_until":    locked.PINLockedUntil,
			}); err != nil {
				return fmt.Errorf("authenticate cashier: record failed attempt: %w", err)
			}

			rejected = CashierPINRejected{}

			return nil
		}

		locked.ResetPINFailures()
		if _, err := db.Table("users").WhereEq("id", locked.ID).Update(ctx, db.Values{
			"pin_failed_attempts": 0,
			"pin_locked_until":    nil,
		}); err != nil {
			return fmt.Errorf("authenticate cashier: clear failed attempts: %w", err)
		}

		cashier = locked

		return nil
	})
	if err != nil {
		return models.User{}, err
	}
	if rejected != nil {
		return models.User{}, rejected
	}

	return cashier, nil
}

// TerminalTokenRejected answers a request whose terminal token matches no shop.
type TerminalTokenRejected struct{}

func (TerminalTokenRejected) Error() string {
	return "Terminal tidak dikenali. Minta pemilik usaha membuat token baru."
}

func (TerminalTokenRejected) StatusCode() int {
	return http.StatusUnauthorized
}

// CashierPINRejected answers a wrong PIN without revealing whether the cashier
// exists, is inactive, or belongs to another tenant.
type CashierPINRejected struct{}

func (CashierPINRejected) Error() string {
	return "PIN kasir salah."
}

func (CashierPINRejected) StatusCode() int {
	return http.StatusUnauthorized
}

// CashierLocked answers a sign-in during the cool-down after five failures.
type CashierLocked struct {
	Until time.Time
}

func (e CashierLocked) Error() string {
	return "Kasir terkunci sementara. Coba lagi pukul " + e.Until.Format("15:04") + "."
}

func (CashierLocked) StatusCode() int {
	return http.StatusLocked
}
