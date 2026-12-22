package actions

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

// ShopSettings carries only the shop profile fields the caller sent.
type ShopSettings struct {
	BusinessName            *string
	PB1TaxPct               *numeric.Decimal
	PPHFinalPct             *numeric.Decimal
	GoFoodCommissionPct     *numeric.Decimal
	GrabFoodCommissionPct   *numeric.Decimal
	ShopeeFoodCommissionPct *numeric.Decimal
}

// UpdateShopSettings edits the shop profile and its tax and commission rates;
// historic orders keep their own amounts.
func UpdateShopSettings(ctx context.Context, tenant *models.Tenant, update ShopSettings) error {
	values := db.Values{}
	if update.BusinessName != nil {
		values["business_name"] = *update.BusinessName
	}
	if update.PB1TaxPct != nil {
		values["pb1_tax_pct"] = *update.PB1TaxPct
	}
	if update.PPHFinalPct != nil {
		values["pph_final_pct"] = *update.PPHFinalPct
	}
	if update.GoFoodCommissionPct != nil {
		values["gofood_commission_pct"] = *update.GoFoodCommissionPct
	}
	if update.GrabFoodCommissionPct != nil {
		values["grabfood_commission_pct"] = *update.GrabFoodCommissionPct
	}
	if update.ShopeeFoodCommissionPct != nil {
		values["shopeefood_commission_pct"] = *update.ShopeeFoodCommissionPct
	}
	if len(values) == 0 {
		return nil
	}

	if err := model.Update(ctx, tenant, values); err != nil {
		return fmt.Errorf("update shop settings: %w", err)
	}

	return nil
}
