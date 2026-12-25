// Package restockrequests records a cashier's restock request so the owner sees
// it in the warehouse report before approving a purchase.
package restockrequests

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
	"app/models"
	"app/services"
)

type StoreRequest struct {
	IngredientID uuid.UUID             `json:"ingredient_id"`
	RequestedQty numeric.Decimal       `json:"requested_qty"`
	Urgency      models.RestockUrgency `json:"urgency"`
	Note         *string               `json:"note"`
}

func (f *StoreRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IngredientID, rule.Required),
		rule.Field(&f.RequestedQty, rule.Required, rule.Min(0.01)),
		rule.Field(&f.Urgency, rule.Required, rule.In(
			models.UrgencyLow, models.UrgencyNormal, models.UrgencyHigh, models.UrgencyUrgent,
		)),
		rule.Field(&f.Note, rule.Max(255)),
	)
}

// Store records the cashier's restock request against the signed-in cashier and
// the session's tenant, then returns to the warehouse.
func Store(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(http.StatusUnauthorized)
	}

	form, err := r.Validate[StoreRequest]()
	if err != nil {
		return web.Fail(err)
	}

	material, err := services.Material(r, tenant.ID, form.IngredientID)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	_, err = actions.RequestRestock(r, tenant.ID, actions.RestockRequestInput{
		RawMaterialID: form.IngredientID,
		RequestedBy:   user.ID,
		Quantity:      form.RequestedQty,
		Urgency:       form.Urgency,
		Note:          form.Note,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Pengajuan restock "+material.Name+" dikirim ke Owner.")

	return web.Back()
}

// FulfilPage marks the tenant's restock request as handled from the owner's
// warehouse table, answering 404 for another tenant's request.
func FulfilPage(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	requestID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	if _, err := actions.FulfilRestockRequest(r, tenant.ID, requestID); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}

		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Pengajuan restock ditandai selesai.")

	return web.Back()
}
