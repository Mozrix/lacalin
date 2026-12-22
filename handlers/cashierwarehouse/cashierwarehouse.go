// Package cashierwarehouse is the cashier's own stock screen: it lists the
// outlet's ingredients without any purchase price and records physical stock
// corrections against the stock ledger.
package cashierwarehouse

import (
	"net/http"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/authn"
	"app/services"
)

type AdjustStock struct {
	IngredientID   uuid.UUID              `json:"ingredient_id"`
	AdjustmentType actions.AdjustmentKind `json:"adjustment_type"`
	Quantity       numeric.Decimal        `json:"quantity"`
	Note           string                 `json:"note"`
}

func (f *AdjustStock) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IngredientID, rule.Required),
		rule.Field(&f.AdjustmentType, rule.Required, rule.In(
			actions.AdjustmentIn, actions.AdjustmentDamage, actions.AdjustmentOpname,
		)),
		rule.Field(&f.Quantity, rule.Required, rule.Min(0)),
		rule.Field(&f.Note, rule.Required, rule.Max(255)),
	)
}

// Page renders the cashier's warehouse with the physical stock only, so no
// purchase price ever reaches the counter's browser.
func Page(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	materials, err := services.CashierWarehouse(r, tenant.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Cashier/Warehouse", inertia.Props{
		"materials": materials,
		"summary":   services.WarehouseSummaryOf(materials),
	})
}

// Adjust records the cashier's physical stock correction inside the tenant and
// answers with a flash message the stock table shows on the next render.
func Adjust(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	form, err := r.Validate[AdjustStock]()
	if err != nil {
		return web.Fail(err)
	}
	if form.AdjustmentType != actions.AdjustmentOpname && form.Quantity.Sign() <= 0 {
		return web.Invalid("quantity", "Jumlah harus lebih dari 0.")
	}

	material, err := actions.AdjustStock(r, tenant.ID, form.IngredientID, form.AdjustmentType, form.Quantity, form.Note)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Stok "+material.Name+" diperbarui.")

	return web.Back()
}
