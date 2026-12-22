package services

import (
	"context"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
)

// CashierMaterial is one ingredient as the cashier's stock screen shows it: the
// physical facts of the shelf, never a purchase price or HPP.
type CashierMaterial struct {
	ID                   uuid.UUID       `json:"id"`
	Name                 string          `json:"name"`
	SKU                  *string         `json:"sku"`
	Category             string          `json:"category"`
	Unit                 models.BaseUnit `json:"unit"`
	CurrentStock         numeric.Decimal `json:"current_stock"`
	MinStock             numeric.Decimal `json:"min_stock"`
	PendingRestockStatus *string         `json:"pending_restock_status"`
}

// WarehouseSummary counts the cashier's shelf at a glance.
type WarehouseSummary struct {
	TotalItems int `json:"total_items"`
	LowStock   int `json:"low_stock"`
	OutOfStock int `json:"out_of_stock"`
}

const cashierWarehouseQuery = `select rm.id, rm.name, rm.sku, rm.category, rm.base_unit as unit,
       rm.current_stock, rm.min_stock_alert as min_stock,
       (select rr.status
        from restock_requests rr
        where rr.raw_material_id = rm.id and rr.status = 'PENDING'
        order by rr.created_at desc
        limit 1) as pending_restock_status
from raw_materials rm
where rm.tenant_id = ?
order by rm.name`

// CashierWarehouse lists the tenant's ingredients with the pending restock state
// of each, newest name last.
func CashierWarehouse(ctx context.Context, tenantID uuid.UUID) ([]CashierMaterial, error) {
	return db.Select[CashierMaterial](ctx, cashierWarehouseQuery, tenantID)
}

// WarehouseSummaryOf counts total, low, and empty shelves from one material list.
func WarehouseSummaryOf(materials []CashierMaterial) WarehouseSummary {
	summary := WarehouseSummary{TotalItems: len(materials)}
	for _, material := range materials {
		switch {
		case material.CurrentStock.Sign() <= 0:
			summary.OutOfStock++
		case material.CurrentStock.Cmp(material.MinStock) <= 0:
			summary.LowStock++
		}
	}

	return summary
}
