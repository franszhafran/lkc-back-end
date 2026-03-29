package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID        uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	Email     string          `gorm:"uniqueIndex;not null" json:"email"`
	Name      string          `gorm:"not null" json:"name"`
	AvatarURL *string         `json:"avatar_url"`
	Role      string          `gorm:"not null;default:'member'" json:"role"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relationships
	Documents []Document `gorm:"foreignKey:CreatedBy"`
	Chats     []Chat     `gorm:"foreignKey:UserID"`
	UserRoles []UserRole `gorm:"foreignKey:UserID"`
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}

func (User) TableName() string {
	return "users"
}
