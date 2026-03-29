package models

import (
	"time"

	"github.com/google/uuid"
)

type ChatDocument struct {
	ChatID     uuid.UUID `gorm:"type:uuid;primaryKey" json:"chat_id"`
	DocumentID uuid.UUID `gorm:"type:uuid;primaryKey" json:"document_id"`
	CreatedAt  time.Time `json:"created_at"`

	// Relationships
	Chat     *Chat     `gorm:"foreignKey:ChatID;references:ID"`
	Document *Document `gorm:"foreignKey:DocumentID;references:ID"`
}

func (ChatDocument) TableName() string {
	return "chat_documents"
}
