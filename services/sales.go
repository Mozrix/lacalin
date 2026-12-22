package services

import (
	"context"
	"fmt"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const orderHistoryLimit = 100

// OrderFilters narrows the order history by channel, status, or order number.
type OrderFilters struct {
	Channel string `json:"channel"`
	Status  string `json:"status"`
	Q       string `json:"q"`
}

// POSOrders narrows a list of orders to the counter's view.
func POSOrders(orders []models.Order) []models.POSOrderView {
	rows := make([]models.POSOrderView, 0, len(orders))
	for _, order := range orders {
		rows = append(rows, order.WithoutMoney())
	}

	return rows
}

// Orders lists the tenant's orders, newest first.
func Orders(ctx context.Context, tenantID uuid.UUID, filters OrderFilters) ([]models.Order, error) {
	query := model.Query[models.Order]().WhereEq("tenant_id", tenantID)
	if filters.Channel != "" {
		query = query.WhereEq("channel", filters.Channel)
	}
	if filters.Status != "" {
		query = query.WhereEq("status", filters.Status)
	}
	if filters.Q != "" {
		query = query.WhereLike("order_number", "%"+filters.Q+"%", false)
	}

	rows, err := query.Latest("ordered_at").Limit(orderHistoryLimit).Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}

	return rows, nil
}

// RecentOrders lists the tenant's newest orders, capped for a summary card.
func RecentOrders(ctx context.Context, tenantID uuid.UUID, limit int) ([]models.Order, error) {
	rows, err := model.Query[models.Order]().
		WhereEq("tenant_id", tenantID).
		Latest("ordered_at").
		Limit(limit).
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("list recent orders: %w", err)
	}

	return rows, nil
}

// Order reads one tenant order, or a not-found error.
func Order(ctx context.Context, tenantID, orderID uuid.UUID) (models.Order, error) {
	return model.Query[models.Order]().WhereEq("tenant_id", tenantID).Find(ctx, orderID)
}

// OrderItems reads one order's item snapshots.
func OrderItems(ctx context.Context, orderID uuid.UUID) ([]models.OrderItem, error) {
	return db.Select[models.OrderItem](ctx, "select * from order_items where order_id = ?", orderID)
}
