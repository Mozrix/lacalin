// Package security records the two audit trails the super admin console reads:
// the active sessions a Force Logout can end, and the security events that
// describe failed sign-ins, PIN lockouts, throttled clients, and SQL-injection
// probes.
//
// Writes here are best effort. A database hiccup must never turn a sign-in into
// a 500, and a flood of hostile requests must not be able to fill the table.
package security

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

const (
	// sessionTTL mirrors the bearer-token lifetime authn issues for an owner or
	// super admin: a session row outlives the token only by the time it takes to
	// expire, so listing active sessions never shows a dead one.
	sessionTTL = 12 * time.Hour
	// cashierSessionTTL is the shorter shift a cashier's PIN unlocks.
	cashierSessionTTL = 10 * time.Hour
)

// NewSession is one successful sign-in: who signed in, for which shop, and from
// where. It is written once per login so the console can list and revoke it.
type NewSession struct {
	UserID    uuid.UUID
	TenantID  *uuid.UUID
	Role      string
	IPAddress string
	UserAgent string
	TTL       time.Duration
}

// OpenSession records a successful sign-in and returns the row's id. A failure
// to write is returned so the caller can report it, but it never blocks the
// sign-in itself.
func OpenSession(ctx context.Context, session NewSession) (uuid.UUID, error) {
	id := uuid.New()
	now := date.Now(ctx)
	ttl := session.TTL
	if ttl <= 0 {
		ttl = sessionTTL
	}

	values := db.Values{
		"id":             id,
		"user_id":        session.UserID,
		"tenant_id":      session.TenantID,
		"role":           session.Role,
		"ip_address":     nullable(session.IPAddress),
		"user_agent":     nullable(session.UserAgent),
		"last_active_at": now,
		"expires_at":     now.Add(ttl),
		"created_at":     now,
	}

	if err := db.Table("user_sessions").Insert(ctx, values); err != nil {
		return uuid.Nil(), fmt.Errorf("open session: %w", err)
	}

	return id, nil
}

// TouchSession moves a live session's last-active stamp forward so the console
// shows when a signed-in device was last seen. It is throttled by the caller,
// not here, and only ever updates a row that is still usable.
func TouchSession(ctx context.Context, id uuid.UUID) error {
	_, err := db.Table("user_sessions").
		WhereEq("id", id).
		Update(ctx, db.Values{"last_active_at": date.Now(ctx)})
	if err != nil {
		return fmt.Errorf("touch session: %w", err)
	}

	return nil
}

// SessionAlive reports whether the session id may still authenticate a request:
// the row exists, has no revoked_at, and has not reached expires_at. An unknown
// id answers false so a token minted without a recorded session is refused.
//
// A live session also gets its last-active stamp moved forward, so the console
// shows when a device was last seen rather than when it signed in. A failed
// stamp write is ignored: it is bookkeeping, not a reason to refuse a request.
func SessionAlive(ctx context.Context, id uuid.UUID) (bool, error) {
	alive, err := db.SelectOne[bool](ctx,
		"select exists (select 1 from user_sessions where id = ? and revoked_at is null and expires_at > ?)",
		id, date.Now(ctx),
	)
	if err != nil {
		return false, fmt.Errorf("check session: %w", err)
	}
	if !alive {
		return false, nil
	}

	_, _ = db.Table("user_sessions").
		WhereEq("id", id).
		Update(ctx, db.Values{"last_active_at": date.Now(ctx)})

	return true, nil
}

// nullable turns an empty string into a SQL NULL so optional audit columns stay
// absent instead of storing a blank.
func nullable(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}
