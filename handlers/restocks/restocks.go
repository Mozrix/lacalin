// Package restocks records a daily warehouse purchase (Quick Restock).
package restocks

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
)

type Restock struct {
	Quantity numeric.Decimal `json:"quantity"`
	Note     *string         `json:"note"`
}

func (f *Restock) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Quantity, rule.Required, rule.Min(0.01)),
	)
}

// Store adds the purchased quantity and answers with the updated material.
func Store(r *web.Request) *web.Response {
	material, guard := restock(r)
	if guard != nil {
		return guard
	}

	return web.JSON(material)
}

// StorePage adds the purchased quantity from the warehouse form.
func StorePage(r *web.Request) *web.Response {
	material, guard := restock(r)
	if guard != nil {
		return guard
	}

	inertia.Flash(r, "success", "Stok "+material.Name+" ditambah.")

	return web.Back()
}

func restock(r *web.Request) (models.RawMaterial, *web.Response) {
	tenant := authn.CurrentTenant(r)

	materialID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return models.RawMaterial{}, web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[Restock]()
	if err != nil {
		return models.RawMaterial{}, web.Fail(err)
	}

	material, err := actions.Restock(r, tenant.ID, materialID, form.Quantity, form.Note)
	if db.IsNotFound(err) {
		return models.RawMaterial{}, web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return models.RawMaterial{}, web.Fail(err)
	}

	return material, nil
}
