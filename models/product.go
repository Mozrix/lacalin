package models

import (
	"time"
	"uuid"

	"go.laravel.com/numeric"
)

type Product struct {
	ID           uuid.UUID       `json:"id"`
	TenantID     uuid.UUID       `json:"tenant_id"`
	Category     string          `json:"category" db:",default"`
	Name         string          `json:"name"`
	ImageURL     *string         `json:"image_url"`
	SellingPrice numeric.Decimal `json:"selling_price"`
	HPPAmount    numeric.Decimal `json:"hpp_amount" db:"hpp_amount"`
	IsActive     bool            `json:"is_active" db:",default"`
	CreatedAt    time.Time       `json:"created_at" db:",default"`
}

func (Product) TableName() string {
	return "products"
}
