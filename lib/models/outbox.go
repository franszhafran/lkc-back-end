package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type OutboxStatus string

const (
	OutboxStatusPending    OutboxStatus = "pending"
	OutboxStatusProcessing OutboxStatus = "processing"
	OutboxStatusCompleted  OutboxStatus = "completed"
	OutboxStatusFailed     OutboxStatus = "failed"
)

type OutboxEventType string

const (
	OutboxEventTypeDocumentProcessing OutboxEventType = "document.processing"
)

// Outbox represents the transactional outbox pattern for reliable message delivery
type Outbox struct {
	ID           uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	EventType    OutboxEventType `gorm:"type:varchar(100);not null;index" json:"event_type"`
	AggregateID  uuid.UUID       `gorm:"type:uuid;not null;index" json:"aggregate_id"` // e.g., document_id
	Payload      datatypes.JSON  `gorm:"type:jsonb" json:"payload"`
	Status       OutboxStatus    `gorm:"type:varchar(20);not null;index;default:'pending'" json:"status"`
	Retries      int             `gorm:"default:0" json:"retries"`
	MaxRetries   int             `gorm:"default:3" json:"max_retries"`
	ErrorMessage *string         `gorm:"type:text" json:"error_message,omitempty"`
	ProcessedAt  *time.Time      `json:"processed_at,omitempty"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

func (o *Outbox) BeforeCreate(tx *gorm.DB) error {
	if o.ID == uuid.Nil {
		o.ID = uuid.New()
	}
	return nil
}

func (Outbox) TableName() string {
	return "outbox"
}
