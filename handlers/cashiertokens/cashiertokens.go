// Package cashiertokens rotates the owner-held terminal token that authorises a
// POS terminal to show the shop's cashier list.
package cashiertokens

import (
	"net/url"

	"go.laravel.com/inertia"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/authn"
	"app/support/api"
)

// Store replaces the tenant's terminal token and returns the raw secret once,
// together with the terminal URL that carries it.
func Store(r *web.Request) *web.Response {
	token, guard := rotateToken(r)
	if guard != nil {
		return guard
	}

	return api.Created(token)
}

// StorePage rotates the terminal token and flashes it once, so the owner sees
// the raw secret only on the page the redirect lands on.
func StorePage(r *web.Request) *web.Response {
	token, guard := rotateToken(r)
	if guard != nil {
		return guard
	}

	inertia.Flash(r, "terminal_token", token)
	inertia.Flash(r, "success", "Token terminal diperbarui. Salin tautannya sekarang.")

	return web.Back()
}

func rotateToken(r *web.Request) (map[string]string, *web.Response) {
	tenant := authn.CurrentTenant(r)

	raw, err := actions.RotateTerminalToken(r, tenant)
	if err != nil {
		return nil, web.Fail(err)
	}

	return map[string]string{
		"terminal_token": raw,
		"terminal_url":   urls.To(r, "/pos/terminal?terminal="+url.QueryEscape(raw)),
	}, nil
}
