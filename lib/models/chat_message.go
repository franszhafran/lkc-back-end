package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type ChatMessage struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	ChatID    uuid.UUID      `gorm:"type:uuid;index;not null" json:"chat_id"`
	Role      string         `gorm:"not null" json:"role"`
	Content   string         `gorm:"type:text;not null" json:"content"`
	Metadata  datatypes.JSON `json:"metadata"`
	CreatedAt time.Time      `json:"created_at"`

	// Relationships
	Chat *Chat `gorm:"foreignKey:ChatID;references:ID"`
}

func (cm *ChatMessage) BeforeCreate(tx *gorm.DB) error {
	if cm.ID == uuid.Nil {
		cm.ID = uuid.New()
	}
	return nil
}

func (ChatMessage) TableName() string {
	return "chat_messages"
}
