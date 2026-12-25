package services

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
)

// cashierTransactionLimit caps one cashier's shift history so the page stays
// responsive; a shift rarely holds more receipts than this.
const cashierTransactionLimit = 200

// CashierShiftSummary totals the cashier's own shift: how many receipts, how
// many were cancelled, and how the takings split between the drawer and the
// cashless rails.
type CashierShiftSummary struct {
	TotalCount     int             `json:"total_count"`
	CancelledCount int             `json:"cancelled_count"`
	CashTotal      numeric.Decimal `json:"cash_total"`
	NonCashTotal   numeric.Decimal `json:"non_cash_total"`
	StartedAt      *time.Time      `json:"started_at"`
}

// CashierTransactionItem is one printed receipt line, named at read time.
type CashierTransactionItem struct {
	OrderID   uuid.UUID       `json:"-"`
	Name      string          `json:"name"`
	Quantity  int             `json:"quantity"`
	UnitPrice numeric.Decimal `json:"unit_price"`
}

// CashierTransaction is one of the cashier's own sales with its receipt lines,
// so the right-hand panel can reprint it.
type CashierTransaction struct {
	ID                uuid.UUID                `json:"id"`
	OrderNumber       string                   `json:"order_number"`
	Channel           models.Channel           `json:"channel"`
	ServiceIdentifier *string                  `json:"service_identifier"`
	Status            models.OrderStatus       `json:"status"`
	PaymentMethod     models.PaymentMethod     `json:"payment_method"`
	GrossAmount       numeric.Decimal          `json:"gross_amount"`
	TaxAmount         numeric.Decimal          `json:"tax_amount"`
	TotalAmount       numeric.Decimal          `json:"total_amount"`
	CashReceived      *numeric.Decimal         `json:"cash_received"`
	OrderedAt         time.Time                `json:"ordered_at"`
	Items             []CashierTransactionItem `json:"items"`
}

// CashierTransactions lists the orders the given cashier recorded in the given
// tenant, newest first, each with its receipt lines. The cashier id and the
// tenant id both come from the session, never from the request body.
func CashierTransactions(ctx context.Context, tenantID, cashierID uuid.UUID) ([]CashierTransaction, error) {
	orders, err := db.Select[CashierTransaction](ctx, `select o.id, o.order_number, o.channel, o.service_identifier,
       o.status, o.payment_method, o.gross_amount, o.tax_amount,
       (o.gross_amount + o.tax_amount) as total_amount, o.cash_received, o.ordered_at
from orders o
where o.tenant_id = ? and o.cashier_id = ?
order by o.ordered_at desc
limit ?`, tenantID, cashierID, cashierTransactionLimit)
	if err != nil {
		return nil, fmt.Errorf("list cashier transactions: %w", err)
	}
	if len(orders) == 0 {
		return orders, nil
	}

	ids := make([]uuid.UUID, len(orders))
	for i, order := range orders {
		ids[i] = order.ID
	}

	items, err := db.Select[CashierTransactionItem](ctx, `select oi.order_id, p.name, oi.quantity,
       oi.unit_price_snapshot as unit_price
from order_items oi
join products p on p.id = oi.product_id
where oi.order_id in (?)
order by p.name`, db.In(ids))
	if err != nil {
		return nil, fmt.Errorf("list cashier transaction items: %w", err)
	}

	byOrder := map[uuid.UUID][]CashierTransactionItem{}
	for _, item := range items {
		byOrder[item.OrderID] = append(byOrder[item.OrderID], item)
	}

	for i := range orders {
		lines := byOrder[orders[i].ID]
		if lines == nil {
			lines = []CashierTransactionItem{}
		}
		orders[i].Items = lines
	}

	return orders, nil
}

// CashierShiftSummaryOf sums the cashier's orders for the current day, splitting
// settled cash from cashless takings and reporting when the shift's first
// receipt landed. Only COMPLETED orders count as takings: a QRIS charge still
// waiting for its buyer is a draft, not money in the drawer.
func CashierShiftSummaryOf(ctx context.Context, tenantID, cashierID uuid.UUID) (CashierShiftSummary, error) {
	summary, err := db.SelectOne[CashierShiftSummary](ctx, `select count(*) as total_count,
       count(*) filter (where status = 'CANCELLED') as cancelled_count,
       coalesce(sum(gross_amount + tax_amount) filter (where status = 'COMPLETED' and payment_method = 'CASH'), 0) as cash_total,
       coalesce(sum(gross_amount + tax_amount) filter (where status = 'COMPLETED' and payment_method <> 'CASH'), 0) as non_cash_total,
       min(ordered_at) filter (where status = 'COMPLETED' and ordered_at >= ?) as started_at
from orders
where tenant_id = ? and cashier_id = ?`, date.StartOfDay(date.Now(ctx)), tenantID, cashierID)
	if err != nil {
		return CashierShiftSummary{}, fmt.Errorf("summarise cashier shift: %w", err)
	}

	return summary, nil
}
