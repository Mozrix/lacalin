// Package opnames records a physical stock count (Stock Opname) and the
// difference against the system quantity.
package opnames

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

type Opname struct {
	ActualStock numeric.Decimal `json:"actual_stock"`
	Note        *string         `json:"note"`
}

func (f *Opname) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ActualStock, rule.Required, rule.Min(0)),
	)
}

// Store sets the counted stock and answers with the updated material.
func Store(r *web.Request) *web.Response {
	material, guard := opname(r)
	if guard != nil {
		return guard
	}

	return web.JSON(material)
}

// StorePage records the counted stock from the warehouse form.
func StorePage(r *web.Request) *web.Response {
	material, guard := opname(r)
	if guard != nil {
		return guard
	}

	inertia.Flash(r, "success", "Hasil opname "+material.Name+" disimpan.")

	return web.Back()
}

func opname(r *web.Request) (models.RawMaterial, *web.Response) {
	tenant := authn.CurrentTenant(r)

	materialID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return models.RawMaterial{}, web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[Opname]()
	if err != nil {
		return models.RawMaterial{}, web.Fail(err)
	}

	material, err := actions.Opname(r, tenant.ID, materialID, form.ActualStock, form.Note)
	if db.IsNotFound(err) {
		return models.RawMaterial{}, web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return models.RawMaterial{}, web.Fail(err)
	}

	return material, nil
}
