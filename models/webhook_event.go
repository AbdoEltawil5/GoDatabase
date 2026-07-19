package models

import (
	"encoding/json"
	"time"
)

type Status string

const (
	StatusPending    Status = "pending"
	StatusProcessing Status = "processing"
	StatusDone       Status = "done"
	StatusFailed     Status = "failed"
)

type WebhookEvent struct {
	Id          int64
	Payload     json.RawMessage
	ReceivedAt  time.Time
	Status      Status
	Attempts    int32
	ProcessedAt *time.Time
	LastError   *string
}

func NewIncomingWebhook(payload []byte) *WebhookEvent {
	return &WebhookEvent{
		Payload:    json.RawMessage(payload),
		ReceivedAt: time.Now(),
		Status:     StatusPending,
		Attempts:   0,
	}
}
