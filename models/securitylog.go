package models

import (
	"time"

	"uuid"
)

type SecurityEventType string

const (
	SecurityLoginFailed SecurityEventType = "LOGIN_FAILED"
	SecurityPINLockout  SecurityEventType = "PIN_LOCKOUT"
	SecurityRateLimited SecurityEventType = "RATE_LIMITED"
	SecuritySQLISuspect SecurityEventType = "SQLI_SUSPECT"
)

// SecurityLog is one security-relevant event for the admin audit screen.
type SecurityLog struct {
	ID         uuid.UUID         `json:"id"`
	EventType  SecurityEventType `json:"event_type"`
	IPAddress  *string           `json:"ip_address"`
	Identifier *string           `json:"identifier"`
	Path       *string           `json:"path"`
	UserAgent  *string           `json:"user_agent"`
	Detail     *string           `json:"detail"`
	CreatedAt  time.Time         `json:"created_at" db:",default"`
}

func (SecurityLog) TableName() string {
	return "security_logs"
}
