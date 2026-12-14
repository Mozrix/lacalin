package models

import "uuid"

type ExternalProductMapping struct {
	ID               uuid.UUID `json:"id"`
	TenantID         uuid.UUID `json:"tenant_id"`
	Channel          Channel   `json:"channel"`
	ExternalItemName string    `json:"external_item_name"`
	ProductID        uuid.UUID `json:"product_id"`
}

func (ExternalProductMapping) TableName() string {
	return "external_product_mappings"
}
