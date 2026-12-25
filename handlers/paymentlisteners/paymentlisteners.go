// Package paymentlisteners receives what the owner's Android notification
// listener saw, so a QRIS payment can settle itself without the server polling
// any bank.
package paymentlisteners

import (
	"errors"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/support/api"
)

// listenerTokenHeader is how the phone presents its secret; it is never put in
// the body so it stays out of request logs that capture payloads.
const listenerTokenHeader = "X-Listener-Token"

type storeForm struct {
	SourceApp string `json:"source_app"`
	RawText   string `json:"raw_text"`
}

func (f *storeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SourceApp, rule.Required, rule.Max(80)),
		rule.Field(&f.RawText, rule.Required, rule.Max(2000)),
	)
}

// Store authenticates the listener by its hashed token, records the
// notification, and settles the pending charge whose amount matches it.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[storeForm]()
	if err != nil {
		return web.Fail(err)
	}

	result, err := actions.ReceiveNotification(r, actions.NotificationInput{
		ListenerToken: r.Header.Get(listenerTokenHeader),
		SourceApp:     form.SourceApp,
		RawText:       form.RawText,
	})
	if errors.Is(err, actions.ErrListenerRejected) {
		return api.Unauthorized(actions.ErrListenerRejected.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	return api.OK(map[string]any{
		"matched":   result.Matched,
		"activated": result.Activated,
		"received":  result.Notification.ID,
	})
}
