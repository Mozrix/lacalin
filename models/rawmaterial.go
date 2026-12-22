package models

import (
	"time"
	"uuid"

	"go.laravel.com/numeric"
)

type BaseUnit string

const (
	UnitGram BaseUnit = "gram"
	UnitML   BaseUnit = "ml"
	UnitPCS  BaseUnit = "pcs"
)

type RawMaterial struct {
	ID            uuid.UUID       `json:"id"`
	TenantID      uuid.UUID       `json:"tenant_id"`
	Name          string          `json:"name"`
	SKU           *string         `json:"sku"`
	Category      string          `json:"category" db:",default"`
	BaseUnit      BaseUnit        `json:"base_unit"`
	CurrentStock  numeric.Decimal `json:"current_stock" db:",default"`
	MinStockAlert numeric.Decimal `json:"min_stock_alert" db:",default"`
	UpdatedAt     time.Time       `json:"updated_at" db:",default"`
}

func (RawMaterial) TableName() string {
	return "raw_materials"
}

func (m RawMaterial) IsBelowAlert() bool {
	return m.CurrentStock.Cmp(m.MinStockAlert) <= 0
}
