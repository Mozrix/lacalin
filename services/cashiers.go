package services

import (
	"context"
	"fmt"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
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

// Cashiers lists every cashier of the tenant with today's transaction count and
// the PIN lock state.
func Cashiers(ctx context.Context, tenantID uuid.UUID) ([]CashierSummary, error) {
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
		summary, err := CashierSummaryOf(ctx, cashier)
		if err != nil {
			return nil, err
		}

		summaries = append(summaries, summary)
	}

	return summaries, nil
}

// CashierSummaryOf describes one cashier with today's completed transaction
// count and the PIN lock state.
func CashierSummaryOf(ctx context.Context, cashier models.User) (CashierSummary, error) {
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

// TransactionsToday counts the tenant's settled orders a cashier recorded since
// the start of the current day. A draft QRIS order waiting for its buyer is not
// a sale yet, so only COMPLETED orders count.
func TransactionsToday(ctx context.Context, tenantID, cashierID uuid.UUID) (int, error) {
	total, err := db.Table("orders").
		WhereEq("tenant_id", tenantID).
		WhereEq("cashier_id", cashierID).
		WhereGe("ordered_at", date.StartOfDay(date.Now(ctx))).
		WhereEq("status", models.StatusCompleted).
		Count(ctx)
	if err != nil {
		return 0, fmt.Errorf("count today's orders: %w", err)
	}

	return total, nil
}
