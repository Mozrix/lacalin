package models

import (
	"uuid"

	"go.laravel.com/numeric"
)

type OrderItem struct {
	ID                uuid.UUID       `json:"id"`
	OrderID           uuid.UUID       `json:"order_id"`
	ProductID         uuid.UUID       `json:"product_id"`
	Quantity          int             `json:"quantity"`
	UnitPriceSnapshot numeric.Decimal `json:"unit_price_snapshot"`
	UnitHPPSnapshot   numeric.Decimal `json:"unit_hpp_snapshot" db:"unit_hpp_snapshot"`
}

func (OrderItem) TableName() string {
	return "order_items"
}
