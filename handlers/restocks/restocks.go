// Package restocks records a daily warehouse purchase (Quick Restock).
package restocks

import (
	"net/http"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/authn"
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

func Store(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	materialID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[Restock]()
	if err != nil {
		return web.Fail(err)
	}

	material, err := actions.Restock(r, tenant.ID, materialID, form.Quantity, form.Note)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(material)
}
