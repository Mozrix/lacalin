// Package cashiertokens rotates the owner-held terminal token that authorises a
// POS terminal to show the shop's cashier list.
package cashiertokens

import (
	"net/url"

	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/authn"
	"app/support/api"
)

// Store replaces the tenant's terminal token and returns the raw secret once,
// together with the terminal URL that carries it.
func Store(r *web.Request) *web.Response {
	tenant := authn.CurrentTenant(r)

	raw, err := actions.RotateTerminalToken(r, tenant)
	if err != nil {
		return web.Fail(err)
	}

	return api.Created(map[string]string{
		"terminal_token": raw,
		"terminal_url":   urls.To(r, "/pos/terminal?terminal="+url.QueryEscape(raw)),
	})
}
