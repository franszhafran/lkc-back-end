package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RecentDocument struct {
	ID         uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	UserID     uuid.UUID      `gorm:"type:uuid;index;not null" json:"user_id"`
	DocumentID uuid.UUID      `gorm:"type:uuid;index;not null" json:"document_id"`
	AccessedAt time.Time      `gorm:"not null;default:CURRENT_TIMESTAMP" json:"accessed_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

func (r *RecentDocument) BeforeCreate(tx *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return nil
}

func (RecentDocument) TableName() string {
	return "recent_documents"
}
