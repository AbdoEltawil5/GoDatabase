package models

import (
	"time"

	"github.com/google/uuid"
)

type MessageDirection int

const (
	MessageInbound MessageDirection = iota
	MessageOutbound
)

type MessageType int

const (
	MessageTypeText MessageType = iota
	MessageTypeListReply
	MessageTypeImage
	MessageTypeVideo
	MessageTypeDocument
	MessageTypeVoiceNote
)

type Message struct {
	Id                uuid.UUID
	ConversationId    uuid.UUID
	Direction         MessageDirection
	Type              MessageType
	Content           *string
	WhatsAppMessageId *string
	CreatedAt         time.Time
}
