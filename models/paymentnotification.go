package models

import (
	"time"

	"go.laravel.com/numeric"
	"uuid"
)

// PaymentNotification is one money-in notification captured by the owner's
// Android listener, kept even when it matches no intent so it can be reviewed.
type PaymentNotification struct {
	ID              uuid.UUID        `json:"id"`
	TenantID        *uuid.UUID       `json:"tenant_id"`
	SourceApp       string           `json:"source_app"`
	RawText         string           `json:"raw_text"`
	ParsedAmount    *numeric.Decimal `json:"parsed_amount"`
	MatchedIntentID *uuid.UUID       `json:"matched_intent_id"`
	ReceivedAt      time.Time        `json:"received_at" db:",default"`
}

func (PaymentNotification) TableName() string {
	return "payment_notifications"
}

func (n PaymentNotification) Matched() bool {
	return n.MatchedIntentID != nil
}
