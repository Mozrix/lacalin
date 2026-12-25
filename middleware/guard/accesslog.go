// Package guard holds the production hardening middleware: a compact access log
// for stdout, a rate-limit observer that records throttled clients in the
// security trail, and a SQL-injection probe detector.
package guard

import (
	"log/slog"
	"time"

	"go.laravel.com/web"
)

// AccessLog writes one line per request to stdout: method, path, status, and
// latency. It is meant for production, where the reverse proxy already keeps
// the full access log, so this stays deliberately small: no headers, no bodies,
// no query strings, and never a token.
//
// Every line goes through slog, so it lands on the configured channel (stdout
// in production) in the same format as the rest of the app's logs.
type AccessLog struct{}

func (AccessLog) Handle(r *web.Request, next web.Next) *web.Response {
	start := time.Now()
	res := next(r)

	slog.InfoContext(r.Context(), "http request",
		"method", r.Method,
		"path", r.URL.Path,
		"status", res.Status,
		"latency_ms", time.Since(start).Milliseconds(),
	)

	return res
}
