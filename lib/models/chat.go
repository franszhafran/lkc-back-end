package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type Chat struct {
	ID        uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	Title     string          `gorm:"not null" json:"title"`
	UserID    uuid.UUID       `gorm:"type:uuid;index;not null" json:"user_id"`
	Model     string          `json:"model"`
	Settings  datatypes.JSON  `json:"settings"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relationships
	User          *User           `gorm:"foreignKey:UserID;references:ID"`
	ChatDocuments []ChatDocument  `gorm:"foreignKey:ChatID"`
	ChatMessages  []ChatMessage   `gorm:"foreignKey:ChatID"`
}

func (c *Chat) BeforeCreate(tx *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}

func (Chat) TableName() string {
	return "chats"
}
