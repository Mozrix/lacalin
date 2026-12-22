package models

import (
	"time"
	"uuid"

	"go.laravel.com/numeric"
)

// RestockUrgency ranks how soon the owner should buy the material.
type RestockUrgency string

const (
	UrgencyLow    RestockUrgency = "LOW"
	UrgencyNormal RestockUrgency = "NORMAL"
	UrgencyHigh   RestockUrgency = "HIGH"
	UrgencyUrgent RestockUrgency = "URGENT"
)

// RestockStatus tracks a cashier request from submission to the owner's answer.
type RestockStatus string

const (
	RestockPending   RestockStatus = "PENDING"
	RestockFulfilled RestockStatus = "FULFILLED"
	RestockRejected  RestockStatus = "REJECTED"
)

type RestockRequest struct {
	ID            uuid.UUID       `json:"id"`
	TenantID      uuid.UUID       `json:"tenant_id"`
	RawMaterialID uuid.UUID       `json:"raw_material_id"`
	RequestedBy   *uuid.UUID      `json:"requested_by"`
	RequestedQty  numeric.Decimal `json:"requested_qty"`
	Urgency       RestockUrgency  `json:"urgency" db:",default"`
	Note          *string         `json:"note"`
	Status        RestockStatus   `json:"status" db:",default"`
	CreatedAt     time.Time       `json:"created_at" db:",default"`
}

func (RestockRequest) TableName() string {
	return "restock_requests"
}
