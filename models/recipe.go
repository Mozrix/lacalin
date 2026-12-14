package models

import (
	"uuid"

	"go.laravel.com/numeric"
)

type ProductRecipe struct {
	ProductID        uuid.UUID       `json:"product_id" db:"product_id"`
	RawMaterialID    uuid.UUID       `json:"raw_material_id" db:"raw_material_id"`
	QuantityRequired numeric.Decimal `json:"quantity_required" db:"quantity_required"`
}
