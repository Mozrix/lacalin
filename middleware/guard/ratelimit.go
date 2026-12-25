package guard

import (
	"net/http"

	"go.laravel.com/web"

	"app/models"
	"app/services/security"
	"app/support/clientip"
)

// NoteRateLimited records a 429 in the security trail. It sits in front of a
// throttled route, so a client that keeps hammering it leaves one audit row per
// minute at most: RecordEvent's flood cap absorbs the rest, which is what keeps
// a burst from turning into a PostgreSQL write storm.
//
// Wrap a throttle with it:
//
//	route.Post("/login", authn.Login).
//		Middleware(guard.NoteRateLimited{}, middleware.ThrottlePerMinute(10))
type NoteRateLimited struct{}

func (NoteRateLimited) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	if res.Status != http.StatusTooManyRequests {
		return res
	}

	if err := security.RecordEvent(r, security.Event{
		Type:      models.SecurityRateLimited,
		IPAddress: clientip.FromRequest(r),
		Path:      r.URL.Path,
		UserAgent: userAgent(r),
	}); err != nil {
		r.Report(err)
	}

	return res
}

// userAgent reads the caller's UA for the audit trail, capped so a hostile
// header cannot bloat a row.
func userAgent(r *web.Request) string {
	const maxUserAgent = 500

	agent := r.Header.Get("User-Agent")
	if len(agent) > maxUserAgent {
		return agent[:maxUserAgent]
	}

	return agent
}
