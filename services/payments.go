package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/actions"
	"app/models"
)

// posReceiptTimeout is how long a settled order keeps offering its receipt to
// the POS, so a reload minutes later never reopens an old sale.
const posReceiptTimeout = 15 * time.Minute

// PaymentStatus is what the POS reads on every poll: the open charge the cashier
// should show, or the last one once it settled. It never carries the listener
// token, which stays hashed in the database.
type PaymentStatus struct {
	Intent     *models.PaymentIntent `json:"intent"`
	StaticQRIS *string               `json:"static_qris_string"`
	Merchant   *string               `json:"merchant_name"`
	AutoVerify bool                  `json:"auto_verify"`
	Configured bool                  `json:"configured"`
	// Receipt is the settled order behind the last charge, so the POS can print
	// its receipt without posting a second sale.
	Receipt *POSReceipt `json:"receipt"`
	// Order is the draft behind a still pending charge, so the panel can show
	// what the buyer is paying for without a second request.
	Order *models.Order `json:"order"`
}

// POSReceipt is the paid order and its lines, shaped the way the POS receipt
// view reads it.
type POSReceipt struct {
	Order models.Order       `json:"order"`
	Items []models.OrderItem `json:"items"`
}

// POSPaymentStatus assembles what the cashier screen needs: the tenant's static
// sticker as the fallback, its auto-verify flag, and the charge last opened.
func POSPaymentStatus(ctx context.Context, tenantID uuid.UUID) (PaymentStatus, error) {
	status := PaymentStatus{}

	config, err := actions.QRISConfig(ctx, tenantID)
	if err != nil && !errors.Is(err, actions.ErrPaymentConfigMissing) {
		return PaymentStatus{}, err
	}
	if err == nil {
		static := config.QRISRawString
		status.Configured = strings.TrimSpace(static) != ""
		status.StaticQRIS = &static
		status.Merchant = config.MerchantName
		status.AutoVerify = config.IsAutoVerifyEnabled
	}

	last, err := lastIntent(ctx, tenantID)
	if err != nil {
		return PaymentStatus{}, err
	}
	if last == nil {
		return status, nil
	}

	now := date.Now(ctx)

	// A charge that can still be paid is the only active payment the POS may
	// hold: it brings its draft along, so a reload after the QR was opened keeps
	// the panel on the same order. A paid, expired, or cancelled charge is never
	// handed back as active, so a closed receipt can never shadow the next order.
	if last.Pending(now) {
		status.Intent = last

		if last.OrderID != nil {
			order, err := db.SelectOne[models.Order](ctx,
				"select * from orders where id = ? and tenant_id = ?",
				*last.OrderID, tenantID,
			)
			if db.IsNotFound(err) {
				return status, nil
			}
			if err != nil {
				return PaymentStatus{}, err
			}

			status.Order = &order
		}

		return status, nil
	}

	// The receipt only opens on a completed draft: a PENDING_PAYMENT order is
	// unpaid, so the counter must not show a receipt for it. A manual sale takes
	// the same gate through the draft order its charge points at.
	if last.OrderID == nil || last.Status != models.IntentPaid {
		return status, nil
	}

	order, err := db.SelectOne[models.Order](ctx,
		"select * from orders where id = ? and tenant_id = ? and status = ?",
		*last.OrderID, tenantID, models.StatusCompleted,
	)
	if db.IsNotFound(err) {
		return status, nil
	}
	if err != nil {
		return PaymentStatus{}, err
	}

	if last.PaidAt != nil && now.Sub(*last.PaidAt) > posReceiptTimeout {
		return status, nil
	}

	items, err := db.Select[models.OrderItem](ctx,
		"select * from order_items where order_id = ?", order.ID,
	)
	if err != nil {
		return PaymentStatus{}, err
	}

	status.Receipt = &POSReceipt{Order: order, Items: items}

	return status, nil
}

// lastIntent reads the most recent counter charge so the POS can show a paid or
// expired charge instead of an empty panel after a reload.
func lastIntent(ctx context.Context, tenantID uuid.UUID) (*models.PaymentIntent, error) {
	intent, err := db.SelectOne[models.PaymentIntent](ctx,
		"select * from payment_intents where tenant_id = ? and type = ? order by created_at desc limit 1",
		tenantID, models.IntentPOS,
	)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("list last intent: %w", err)
	}

	return &intent, nil
}

// PendingSubscription reads the owner's open subscription invoice, or nil when
// none is still payable. The billing panel polls this so a matched notification
// closes the QR without the owner reloading the page.
func PendingSubscription(ctx context.Context, tenantID uuid.UUID) (*models.PaymentIntent, error) {
	intent, err := db.SelectOne[models.PaymentIntent](ctx,
		"select * from payment_intents where tenant_id = ? and type = ? order by created_at desc limit 1",
		tenantID, models.IntentSubscription,
	)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("list pending subscription: %w", err)
	}
	if !intent.Pending(date.Now(ctx)) {
		return nil, nil
	}

	return &intent, nil
}

// InvoiceStatus lists the owner's recent subscription invoices so the settings
// page can show what was paid and what is still waiting.
func InvoiceStatus(ctx context.Context, tenantID uuid.UUID) ([]models.PaymentIntent, error) {
	invoices, err := db.Table("payment_intents").
		WhereEq("tenant_id", tenantID).
		WhereEq("type", models.IntentSubscription).
		OrderByDesc("created_at").
		Limit(5).
		Get[models.PaymentIntent](ctx)
	if err != nil {
		return nil, fmt.Errorf("list invoices: %w", err)
	}

	return invoices, nil
}

// PaymentConfigView is what the settings page renders about the shop's QRIS
// sticker: whether one is stored, its merchant name, and whether a listener
// token exists. The token itself stays hashed in the database.
type PaymentConfigView struct {
	Configured          bool    `json:"configured"`
	MerchantName        *string `json:"merchant_name"`
	HasListener         bool    `json:"has_listener"`
	IsAutoVerifyEnabled bool    `json:"is_auto_verify_enabled"`
}

// ReadPaymentConfig reads the tenant's QRIS config without exposing its hash.
func ReadPaymentConfig(ctx context.Context, tenantID uuid.UUID) (PaymentConfigView, error) {
	config, err := actions.QRISConfig(ctx, tenantID)
	if errors.Is(err, actions.ErrPaymentConfigMissing) {
		return PaymentConfigView{}, nil
	}
	if err != nil {
		return PaymentConfigView{}, err
	}

	return PaymentConfigView{
		Configured:          true,
		MerchantName:        config.MerchantName,
		HasListener:         config.HasListener(),
		IsAutoVerifyEnabled: config.IsAutoVerifyEnabled,
	}, nil
}

// BillingOverview is what the settings page renders about the current month.
type BillingOverview struct {
	Invoices []models.PaymentIntent
}

// Overview reads the invoices and drops the ones past their payment window so
// the page never offers a QR the sweep already retired as payable.
func Overview(ctx context.Context, tenantID uuid.UUID) (BillingOverview, error) {
	invoices, err := InvoiceStatus(ctx, tenantID)
	if err != nil {
		return BillingOverview{}, err
	}

	now := date.Now(ctx)
	fresh := invoices[:0]
	for _, invoice := range invoices {
		if invoice.Status == models.IntentPending && !invoice.Pending(now) {
			continue
		}
		fresh = append(fresh, invoice)
	}

	return BillingOverview{Invoices: fresh}, nil
}
