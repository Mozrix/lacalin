package services

import (
	"context"
	"fmt"
	"strings"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
	"app/services/security"
)

const (
	adminSessionLimit = 200
	adminLogLimit     = 200
	// suspiciousWindow is the span the console aggregates failures over when it
	// points at the IPs worth looking at.
	suspiciousWindow = "1 hour"
)

// AdminSession is one recorded sign-in as the console lists it: who, which
// shop, from where, and whether it still works.
type AdminSession struct {
	ID           uuid.UUID   `json:"id"`
	UserID       uuid.UUID   `json:"user_id"`
	UserName     *string     `json:"user_name"`
	UserEmail    *string     `json:"user_email"`
	Role         models.Role `json:"role"`
	TenantID     *uuid.UUID  `json:"tenant_id"`
	TenantName   *string     `json:"tenant_name"`
	IPAddress    *string     `json:"ip_address"`
	UserAgent    *string     `json:"user_agent"`
	LastActiveAt time.Time   `json:"last_active_at"`
	ExpiresAt    time.Time   `json:"expires_at"`
	RevokedAt    *time.Time  `json:"revoked_at"`
	CreatedAt    time.Time   `json:"created_at"`
}

// AdminSessionFilters narrows the session list from the console's query string.
type AdminSessionFilters struct {
	Active string `json:"active"`
	Role   string `json:"role"`
	Q      string `json:"q"`
}

// ListAdminSessions returns the recorded sign-ins, newest first. The default
// view is the sessions that still work: a revoked or expired row is history.
func ListAdminSessions(ctx context.Context, filters AdminSessionFilters) ([]AdminSession, error) {
	query := `select s.id, s.user_id, u.full_name as user_name, u.email as user_email,
			s.role, s.tenant_id, t.business_name as tenant_name, s.ip_address,
			s.user_agent, s.last_active_at, s.expires_at, s.revoked_at, s.created_at
		from user_sessions s
		left join users u on u.id = s.user_id
		left join tenants t on t.id = s.tenant_id`

	conditions := make([]string, 0, 4)
	args := make([]any, 0, 4)

	if filters.Active != "all" {
		conditions = append(conditions, "s.revoked_at is null and s.expires_at > ?")
		args = append(args, date.Now(ctx))
	}
	if role := strings.TrimSpace(filters.Role); role != "" {
		conditions = append(conditions, "s.role = ?")
		args = append(args, role)
	}
	if term := strings.TrimSpace(filters.Q); term != "" {
		pattern := "%" + escapeLike(term) + "%"
		conditions = append(conditions,
			`(u.full_name ilike ? or u.email ilike ? or t.business_name ilike ? or s.ip_address ilike ?)`)
		args = append(args, pattern, pattern, pattern, pattern)
	}
	if len(conditions) > 0 {
		query += " where " + strings.Join(conditions, " and ")
	}
	query += " order by s.last_active_at desc limit ?"
	args = append(args, adminSessionLimit)

	sessions, err := db.Select[AdminSession](ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}

	if sessions == nil {
		return []AdminSession{}, nil
	}

	return sessions, nil
}

// RevokeAdminSession ends a recorded session so its next request is refused.
// An id that matches no row answers the database's not-found error, which the
// handler turns into 404.
func RevokeAdminSession(ctx context.Context, id uuid.UUID) error {
	if _, err := db.SelectOne[models.UserSession](ctx,
		"select id from user_sessions where id = ?", id,
	); err != nil {
		return err
	}

	_, err := db.Table("user_sessions").
		WhereEq("id", id).
		WhereNull("revoked_at").
		Update(ctx, db.Values{"revoked_at": date.Now(ctx)})
	if err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}

	return nil
}

// AdminSecurityLog is one audit row as the console shows it.
type AdminSecurityLog struct {
	ID         uuid.UUID                `json:"id"`
	EventType  models.SecurityEventType `json:"event_type"`
	IPAddress  *string                  `json:"ip_address"`
	Identifier *string                  `json:"identifier"`
	Path       *string                  `json:"path"`
	UserAgent  *string                  `json:"user_agent"`
	Detail     *string                  `json:"detail"`
	CreatedAt  time.Time                `json:"created_at"`
}

// AdminSecurityLogFilters narrows the audit list: by IP, by event type, and by
// how far back to look. Since takes a relative span ("1h", "24h") or an RFC3339
// timestamp, so the console's time filter reads naturally in both forms.
type AdminSecurityLogFilters struct {
	IP    string `json:"ip"`
	Type  string `json:"type"`
	Since string `json:"since"`
	Limit int    `json:"limit"`
}

// SuspiciousIP is one source that failed repeatedly inside the recent window,
// which is what a brute-force or scanning client looks like from the console.
type SuspiciousIP struct {
	IPAddress  string `json:"ip_address"`
	Failures   int    `json:"failures"`
	LastSeenAt string `json:"last_seen_at"`
}

// AdminSecurityLogPage is the audit screen's payload: the filtered rows and the
// per-IP failure counts for the last hour.
type AdminSecurityLogPage struct {
	Logs             []AdminSecurityLog `json:"logs"`
	Suspicious       []SuspiciousIP     `json:"suspicious"`
	SuspiciousWindow string             `json:"suspicious_window"`
	FloodDropped     int64              `json:"flood_dropped"`
}

// AdminSecurityLogs returns the filtered audit trail plus the failing IPs of
// the last hour. The aggregation runs on the same indexed (ip_address,
// created_at) pair the table carries, so it stays cheap as the trail grows.
func AdminSecurityLogs(ctx context.Context, filters AdminSecurityLogFilters) (AdminSecurityLogPage, error) {
	logs, err := adminSecurityLogRows(ctx, filters)
	if err != nil {
		return AdminSecurityLogPage{}, err
	}

	suspicious, err := suspiciousIPs(ctx)
	if err != nil {
		return AdminSecurityLogPage{}, err
	}

	return AdminSecurityLogPage{
		Logs:             logs,
		Suspicious:       suspicious,
		SuspiciousWindow: suspiciousWindow,
		FloodDropped:     security.DroppedEvents(),
	}, nil
}

func adminSecurityLogRows(ctx context.Context, filters AdminSecurityLogFilters) ([]AdminSecurityLog, error) {
	query := `select id, event_type, ip_address, identifier, path, user_agent,
			detail::text as detail, created_at
		from security_logs`

	conditions := make([]string, 0, 3)
	args := make([]any, 0, 4)

	if ip := strings.TrimSpace(filters.IP); ip != "" {
		conditions = append(conditions, "ip_address = ?")
		args = append(args, ip)
	}
	if kind := strings.TrimSpace(filters.Type); kind != "" {
		conditions = append(conditions, "event_type = ?")
		args = append(args, kind)
	}
	if since, ok := parseSince(filters.Since); ok {
		conditions = append(conditions, "created_at >= ?")
		args = append(args, since)
	}
	if len(conditions) > 0 {
		query += " where " + strings.Join(conditions, " and ")
	}
	query += " order by created_at desc limit ?"
	args = append(args, clampLimit(filters.Limit))

	logs, err := db.Select[AdminSecurityLog](ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list security logs: %w", err)
	}

	if logs == nil {
		return []AdminSecurityLog{}, nil
	}

	return logs, nil
}

func suspiciousIPs(ctx context.Context) ([]SuspiciousIP, error) {
	rows, err := db.Select[struct {
		IPAddress  string    `db:"ip_address"`
		Failures   int       `db:"failures"`
		LastSeenAt time.Time `db:"last_seen_at"`
	}](ctx, `select ip_address, count(*) as failures, max(created_at) as last_seen_at
		from security_logs
		where created_at > ? and ip_address is not null
		group by ip_address
		having count(*) > 1
		order by failures desc, max(created_at) desc
		limit ?`, date.Now(ctx).Add(-time.Hour), adminLogLimit)
	if err != nil {
		return nil, fmt.Errorf("aggregate suspicious ips: %w", err)
	}

	suspicious := make([]SuspiciousIP, 0, len(rows))
	for _, row := range rows {
		suspicious = append(suspicious, SuspiciousIP{
			IPAddress:  row.IPAddress,
			Failures:   row.Failures,
			LastSeenAt: row.LastSeenAt.Format(time.RFC3339),
		})
	}

	return suspicious, nil
}

// clampLimit keeps a caller's page size inside the audit screen's ceiling.
func clampLimit(limit int) int {
	if limit <= 0 || limit > adminLogLimit {
		return adminLogLimit
	}

	return limit
}

// parseSince reads a relative span ("1h", "24h") or an RFC3339 timestamp.
func parseSince(raw string) (time.Time, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, false
	}
	if span, err := time.ParseDuration(raw); err == nil && span > 0 {
		return time.Now().Add(-span), true
	}
	if at, err := time.Parse(time.RFC3339, raw); err == nil {
		return at, true
	}

	return time.Time{}, false
}
