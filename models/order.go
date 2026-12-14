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

type OrderStatus string

const (
	StatusCompleted    OrderStatus = "COMPLETED"
	StatusCancelled    OrderStatus = "CANCELLED"
	StatusNeedsMapping OrderStatus = "NEEDS_MAPPING"
)

type Order struct {
	ID                 uuid.UUID       `json:"id"`
	TenantID           uuid.UUID       `json:"tenant_id"`
	CashierID          *uuid.UUID      `json:"cashier_id"`
	OrderNumber        string          `json:"order_number"`
	Channel            Channel         `json:"channel" db:",default"`
	ExternalOrderID    *string         `json:"external_order_id"`
	ServiceIdentifier  *string         `json:"service_identifier"`
	Status             OrderStatus     `json:"status" db:",default"`
	GrossAmount        numeric.Decimal `json:"gross_amount"`
	TaxAmount          numeric.Decimal `json:"tax_amount" db:",default"`
	PlatformCommission numeric.Decimal `json:"platform_commission" db:",default"`
	PromoSubsidy       numeric.Decimal `json:"promo_subsidy" db:",default"`
	NetPayout          numeric.Decimal `json:"net_payout"`
	OrderedAt          time.Time       `json:"ordered_at" db:",default"`
}

func (Order) TableName() string {
	return "orders"
}
