package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type OutboxStatus string

const (
	OutboxPending    OutboxStatus = "pending"
	OutboxProcessing OutboxStatus = "processing"
	OutboxPublished  OutboxStatus = "published"
	OutboxFailed     OutboxStatus = "failed"
)

type OutboxEvent struct {
	Id          uuid.UUID
	EventType   string
	Payload     json.RawMessage
	Status      OutboxStatus
	Attempts    int32
	CreatedAt   time.Time
	PublishedAt *time.Time
	LastError   *string
}

func NewOutboxEvent(eventType string, payload []byte) *OutboxEvent {
	return &OutboxEvent{
		Id:        uuid.New(),
		EventType: eventType,
		Payload:   json.RawMessage(payload),
		Status:    OutboxPending,
		Attempts:  0,
		CreatedAt: time.Now(),
	}
}
