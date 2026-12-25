package models

import (
	"time"

	"uuid"
)

// UserSession is one signed-in browser or device. A revoked row stops working
// on its next request, which is what Force Logout relies on.
type UserSession struct {
	ID           uuid.UUID  `json:"id"`
	UserID       uuid.UUID  `json:"user_id"`
	TenantID     *uuid.UUID `json:"tenant_id"`
	Role         Role       `json:"role"`
	IPAddress    *string    `json:"ip_address"`
	UserAgent    *string    `json:"user_agent"`
	LastActiveAt time.Time  `json:"last_active_at" db:",default"`
	ExpiresAt    time.Time  `json:"expires_at" db:",default"`
	RevokedAt    *time.Time `json:"revoked_at"`
	CreatedAt    time.Time  `json:"created_at" db:",default"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (UserSession) TableName() string {
	return "user_sessions"
}

// Active reports whether the session is still usable at the given time.
func (s UserSession) Active(now time.Time) bool {
	return s.RevokedAt == nil && now.Before(s.ExpiresAt)
}
