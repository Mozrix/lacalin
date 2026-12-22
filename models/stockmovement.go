package models

import (
	"time"
	"uuid"

	"go.laravel.com/numeric"
)

type MovementType string

const (
	MovementOrderSale MovementType = "ORDER_SALE"
	MovementOrderVoid MovementType = "ORDER_VOID"
	MovementRestock   MovementType = "RESTOCK"
	MovementOpname    MovementType = "OPNAME"
	MovementDamage    MovementType = "DAMAGE"
)

type StockMovement struct {
	ID            uuid.UUID       `json:"id"`
	TenantID      uuid.UUID       `json:"tenant_id"`
	RawMaterialID uuid.UUID       `json:"raw_material_id"`
	ReferenceType MovementType    `json:"reference_type"`
	ReferenceID   uuid.UUID       `json:"reference_id"`
	DeltaQty      numeric.Decimal `json:"delta_qty"`
	BalanceAfter  numeric.Decimal `json:"balance_after"`
	Note          *string         `json:"note"`
	CreatedAt     time.Time       `json:"created_at" db:",default"`
}

func (StockMovement) TableName() string {
	return "stock_movements"
}
