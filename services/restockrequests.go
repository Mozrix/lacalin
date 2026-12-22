package services

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
)

// RestockRequestRow is a cashier's restock request as the owner's warehouse
// report lists it.
type RestockRequestRow struct {
	ID              uuid.UUID             `json:"id"`
	RawMaterialID   uuid.UUID             `json:"raw_material_id"`
	MaterialName    string                `json:"material_name"`
	RequestedByName *string               `json:"requested_by_name"`
	RequestedQty    numeric.Decimal       `json:"requested_qty"`
	Unit            models.BaseUnit       `json:"unit"`
	Urgency         models.RestockUrgency `json:"urgency"`
	Note            *string               `json:"note"`
	Status          models.RestockStatus  `json:"status"`
	CreatedAt       time.Time             `json:"created_at"`
}

// PendingRestockRequests lists the tenant's unanswered cashier requests, newest
// first, so the owner sees what to buy before it runs out.
func PendingRestockRequests(ctx context.Context, tenantID uuid.UUID) ([]RestockRequestRow, error) {
	rows, err := db.Select[RestockRequestRow](ctx, `select rr.id, rr.raw_material_id, rm.name as material_name,
       u.full_name as requested_by_name, rr.requested_qty, rm.base_unit as unit,
       rr.urgency, rr.note, rr.status, rr.created_at
from restock_requests rr
join raw_materials rm on rm.id = rr.raw_material_id
left join users u on u.id = rr.requested_by
where rr.tenant_id = ? and rr.status = 'PENDING'
order by rr.created_at desc`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("list pending restock requests: %w", err)
	}

	return rows, nil
}
