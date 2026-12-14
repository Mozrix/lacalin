package models

import (
	"time"
	"uuid"
)

type ParseStatus string

const (
	ParsePending ParseStatus = "PENDING"
	ParseParsed  ParseStatus = "PARSED"
	ParseIgnored ParseStatus = "IGNORED"
	ParseFailed  ParseStatus = "FAILED"
)

type RawNotificationLog struct {
	ID            uuid.UUID   `json:"id"`
	TenantID      uuid.UUID   `json:"tenant_id"`
	ClientEventID string      `json:"client_event_id"`
	Platform      Channel     `json:"platform"`
	RawTitle      string      `json:"raw_title"`
	RawBody       string      `json:"raw_body"`
	ParseStatus   ParseStatus `json:"parse_status" db:",default"`
	LinkedOrderID *uuid.UUID  `json:"linked_order_id"`
	ReceivedAt    time.Time   `json:"received_at" db:",default"`
}

func (RawNotificationLog) TableName() string {
	return "raw_notification_logs"
}
