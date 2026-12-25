package security

import (
	"context"
	"encoding/json"
	"fmt"
	"sync/atomic"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

const (
	// EventLogsPerMinute caps how many security rows one source may write each
	// minute. A brute-force run or a scanner hammering the API is answered by the
	// reverse proxy long before this; the cap here keeps a hostile client from
	// turning its own attack into a PostgreSQL write flood.
	eventLogsPerMinute = 30
	// FloodWindow is the window the cap counts over.
	FloodWindow = time.Minute
)

// Event is one security-relevant thing that happened, as the audit screen needs
// it. Detail is free-form and stored as JSONB.
type Event struct {
	Type       models.SecurityEventType
	IPAddress  string
	Identifier string
	Path       string
	UserAgent  string
	Detail     map[string]any
}

// droppedSinceBoot counts events the flood cap swallowed, so the console can
// show that it is looking at a sampled trail rather than every rejection.
var droppedSinceBoot atomic.Int64

// RecordEvent stores one security event, unless the same source has already
// filled its minute. Callers report a write error and carry on: an audit trail
// that fails must never fail the request it describes.
func RecordEvent(ctx context.Context, event Event) error {
	if floodCapped(ctx, event) {
		droppedSinceBoot.Add(1)

		return nil
	}

	detail, err := detailJSON(event.Detail)
	if err != nil {
		return fmt.Errorf("record security event: %w", err)
	}

	values := db.Values{
		"id":         uuid.New(),
		"event_type": event.Type,
		"ip_address": nullable(event.IPAddress),
		"identifier": nullable(event.Identifier),
		"path":       nullable(event.Path),
		"user_agent": nullable(event.UserAgent),
		"detail":     detail,
		"created_at": date.Now(ctx),
	}

	if err := db.Table("security_logs").Insert(ctx, values); err != nil {
		return fmt.Errorf("record security event: %w", err)
	}

	return nil
}

// DroppedEvents reports how many events the flood cap discarded since boot.
func DroppedEvents() int64 {
	return droppedSinceBoot.Load()
}

// floodCapped reports whether this source has already written its minute's
// worth of events. The check is a single indexed count, so it costs one cheap
// query even under attack, and it stops the insert that would follow.
func floodCapped(ctx context.Context, event Event) bool {
	if event.IPAddress == "" {
		return false
	}

	since := date.Now(ctx).Add(-FloodWindow)

	count, err := db.SelectOne[int](ctx,
		"select count(*) from security_logs where ip_address = ? and created_at > ?",
		event.IPAddress, since,
	)
	if err != nil {
		return false
	}

	return count >= eventLogsPerMinute
}

// detailJSON stores the event's extra context, or NULL when there is none so an
// empty object does not clutter the audit row.
func detailJSON(detail map[string]any) (*string, error) {
	if len(detail) == 0 {
		return nil, nil
	}

	encoded, err := json.Marshal(detail)
	if err != nil {
		return nil, err
	}

	text := string(encoded)

	return &text, nil
}
