package models

import (
	"time"

	"github.com/google/uuid"
)

type AttachmentType int

const (
	AttachmentTypeImage AttachmentType = iota
	AttachmentTypeVideo
	AttachmentTypeDocument
	AttachmentTypeVoiceNote
)

type AttachmentStatus int

const (
	AttachmentStored AttachmentStatus = iota
	AttachmentFailed
)

type Attachment struct {
	Id          uuid.UUID
	MessageId   uuid.UUID
	Type        AttachmentType
	StoragePath *string
	Status      AttachmentStatus
	CreatedAt   time.Time
}
