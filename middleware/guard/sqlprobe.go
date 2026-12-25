package guard

import (
	"regexp"

	"go.laravel.com/web"

	"app/models"
	"app/services/security"
	"app/support/clientip"
)

// sqliProbe matches the shapes a SQL-injection probe takes in a request's path
// or query string: an inline comment, a stacked statement, a UNION SELECT, a
// time-based sleep, or a quoted tautology like ' OR 1=1.
//
// It is a tripwire, not a parser. Every query in this app is parameterised, so
// a match means "someone is probing" rather than "someone succeeded", and the
// only consequence is one audit row.
var sqliProbe = regexp.MustCompile(`(?i)(--|;\s*(select|drop|delete|update|insert)\b|/\*|\bunion\b[\s/*]+select\b|\bselect\b[\s\S]{0,20}\bfrom\b|\b(sleep|benchmark|pg_sleep)\s*\(|'\s*(or|and)\s*'?\d|"\s*(or|and)\s*"?\d|information_schema|xp_cmdshell)`)

// SQLIProbe watches the request target for injection patterns and records a
// SQLI_SUSPECT event when one shows up. It never blocks the request: a probe
// against parameterised queries is harmless, and refusing it would only tell
// the prober which payloads were recognised.
type SQLIProbe struct{}

func (SQLIProbe) Handle(r *web.Request, next web.Next) *web.Response {
	if target := r.URL.RequestURI(); sqliProbe.MatchString(target) {
		recordProbe(r, target)
	}

	return next(r)
}

// recordProbe stores one SQLI_SUSPECT row. The path is capped so an oversized
// probe cannot bloat the audit table, and RecordEvent's flood cap keeps a
// scanner from writing more than its minute's share.
func recordProbe(r *web.Request, target string) {
	const maxPath = 500

	path := target
	if len(path) > maxPath {
		path = path[:maxPath]
	}

	if err := security.RecordEvent(r, security.Event{
		Type:      models.SecuritySQLISuspect,
		IPAddress: clientip.FromRequest(r),
		Path:      path,
		UserAgent: userAgent(r),
	}); err != nil {
		r.Report(err)
	}
}
