package models

import (
	"time"

	"github.com/google/uuid"
)

type ConversationStatus int

const (
	InProgress ConversationStatus = iota
	Resolved
)

type Conversation struct {
	Id            uuid.UUID
	PhoneNumber   string
	CurrentNodeId *uuid.UUID
	Status        ConversationStatus
	CreatedAt     time.Time
	UpdatedAt     *time.Time
	ResolvedAt    *time.Time
}
