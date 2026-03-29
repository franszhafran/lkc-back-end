package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type DocumentStatus string

const (
	DocumentStatusProcessing DocumentStatus = "processing"
	DocumentStatusReady      DocumentStatus = "ready"
	DocumentStatusFailed     DocumentStatus = "failed"
)

type Document struct {
	ID               uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	Filename         string          `gorm:"not null" json:"filename"`
	OriginalFilename string          `gorm:"not null" json:"original_filename"`
	Size             int64           `gorm:"not null" json:"size"`
	MimeType         string          `gorm:"index" json:"mime_type"`
	StoragePath      string          `gorm:"not null" json:"storage_path"`
	Metadata         datatypes.JSON  `json:"metadata"`
	CreatedBy        *uuid.UUID      `gorm:"type:uuid;index" json:"created_by,omitempty"`
	IsPublic         bool            `gorm:"index;default:false" json:"is_public"`
	Status           DocumentStatus  `gorm:"type:varchar(20);index;default:'processing'" json:"status"`
	ErrorMessage     *string         `gorm:"type:text" json:"error_message,omitempty"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
	DeletedAt        gorm.DeletedAt  `gorm:"index" json:"deleted_at,omitempty"`

	// Relationships
	Creator       *User          `gorm:"foreignKey:CreatedBy;references:ID"`
	ChatDocuments []ChatDocument `gorm:"foreignKey:DocumentID"`
}

func (d *Document) BeforeCreate(tx *gorm.DB) error {
	if d.ID == uuid.Nil {
		d.ID = uuid.New()
	}
	return nil
}

func (Document) TableName() string {
	return "documents"
}
