// Package scope loads tenant-owned records from route parameters so a caller
// can never reach another tenant's row.
package scope

import (
	"uuid"

	"go.laravel.com/model"
	"go.laravel.com/web"
)

// Route resolves the record named by a route parameter, limited to tenant.
func Route[T any](r *web.Request, tenant uuid.UUID, param string) (T, error) {
	return model.Query[T]().WhereEq("tenant_id", tenant).FromRoute(r, param)
}
