package models

import (
	"time"
	"uuid"

	"go.laravel.com/numeric"
)

type Channel string

const (
	ChannelDineIn     Channel = "DINE_IN"
	ChannelTakeaway   Channel = "TAKEAWAY"
	ChannelGoFood     Channel = "GOFOOD"
	ChannelGrabFood   Channel = "GRABFOOD"
	ChannelShopeeFood Channel = "SHOPEEFOOD"
)

func (c Channel) IsOnline() bool {
	switch c {
	case ChannelGoFood, ChannelGrabFood, ChannelShopeeFood:
		return true
	default:
		return false
	}
}

// PaymentMethod is how a sale was settled, so the shift summary can split the
// drawer cash from QRIS, debit, and transfer takings.
type PaymentMethod string

const (
	PaymentCash     PaymentMethod = "CASH"
	PaymentQRIS     PaymentMethod = "QRIS"
	PaymentDebit    PaymentMethod = "DEBIT"
	PaymentTransfer PaymentMethod = "TRANSFER"
	PaymentOther    PaymentMethod = "OTHER"
)

type OrderStatus string

const (
	StatusCompleted    OrderStatus = "COMPLETED"
	StatusCancelled    OrderStatus = "CANCELLED"
	StatusNeedsMapping OrderStatus = "NEEDS_MAPPING"
	// StatusPendingPayment is a draft order waiting for its QRIS charge to be
	// paid. It carries no stock deduction and no revenue until it settles.
	StatusPendingPayment OrderStatus = "PENDING_PAYMENT"
)

type Order struct {
	ID                 uuid.UUID        `json:"id"`
	TenantID           uuid.UUID        `json:"tenant_id"`
	CashierID          *uuid.UUID       `json:"cashier_id"`
	OrderNumber        string           `json:"order_number"`
	Channel            Channel          `json:"channel" db:",default"`
	ExternalOrderID    *string          `json:"external_order_id"`
	ServiceIdentifier  *string          `json:"service_identifier"`
	Status             OrderStatus      `json:"status" db:",default"`
	GrossAmount        numeric.Decimal  `json:"gross_amount"`
	TaxAmount          numeric.Decimal  `json:"tax_amount" db:",default"`
	PlatformCommission numeric.Decimal  `json:"platform_commission" db:",default"`
	PromoSubsidy       numeric.Decimal  `json:"promo_subsidy" db:",default"`
	NetPayout          numeric.Decimal  `json:"net_payout"`
	PaymentMethod      PaymentMethod    `json:"payment_method" db:",default"`
	CashReceived       *numeric.Decimal `json:"cash_received"`
	OrderedAt          time.Time        `json:"ordered_at" db:",default"`
}

func (Order) TableName() string {
	return "orders"
}

// WithoutMoney narrows an order to the fields the counter may see: no platform
// commission, promo subsidy, tax, or net payout.
func (o Order) WithoutMoney() POSOrderView {
	return POSOrderView{
		ID:                o.ID,
		TenantID:          o.TenantID,
		CashierID:         o.CashierID,
		OrderNumber:       o.OrderNumber,
		Channel:           o.Channel,
		ExternalOrderID:   o.ExternalOrderID,
		ServiceIdentifier: o.ServiceIdentifier,
		Status:            o.Status,
		GrossAmount:       o.GrossAmount,
		PaymentMethod:     o.PaymentMethod,
		CashReceived:      o.CashReceived,
		OrderedAt:         o.OrderedAt,
	}
}

// POSOrderView is the counter's view of an order, without the owner's margin
// fields. It mirrors Order so a cashier's history reads the same shape.
type POSOrderView struct {
	ID                uuid.UUID        `json:"id"`
	TenantID          uuid.UUID        `json:"tenant_id"`
	CashierID         *uuid.UUID       `json:"cashier_id"`
	OrderNumber       string           `json:"order_number"`
	Channel           Channel          `json:"channel"`
	ExternalOrderID   *string          `json:"external_order_id"`
	ServiceIdentifier *string          `json:"service_identifier"`
	Status            OrderStatus      `json:"status"`
	GrossAmount       numeric.Decimal  `json:"gross_amount"`
	PaymentMethod     PaymentMethod    `json:"payment_method"`
	CashReceived      *numeric.Decimal `json:"cash_received"`
	OrderedAt         time.Time        `json:"ordered_at"`
}
