package models

import (
	"time"

	"github.com/google/uuid"
)

type RolePermission struct {
	RoleID       uuid.UUID `gorm:"type:uuid;primaryKey" json:"role_id"`
	PermissionID uuid.UUID `gorm:"type:uuid;primaryKey" json:"permission_id"`
	CreatedAt    time.Time `json:"created_at"`

	// Relationships
	Role       *Role       `gorm:"foreignKey:RoleID;references:ID"`
	Permission *Permission `gorm:"foreignKey:PermissionID;references:ID"`
}

func (RolePermission) TableName() string {
	return "role_permissions"
}
