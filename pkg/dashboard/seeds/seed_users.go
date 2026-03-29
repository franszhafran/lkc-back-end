package seeds

import (
	"github.com/franszhafran/lkc-back-end/lib/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// SeedDefaultUser creates a default admin user for development
func SeedDefaultUser(db *gorm.DB) error {
	// Check if user already exists
	var existingUser models.User
	if err := db.Where("email = ?", "admin@dev.local").First(&existingUser).Error; err == nil {
		// User already exists
		return nil
	}

	// Create default admin user
	adminUser := models.User{
		ID:    uuid.New(),
		Email: "admin@dev.local",
		Name:  "Admin User",
		Role:  "admin",
	}

	if err := db.Create(&adminUser).Error; err != nil {
		return err
	}

	return nil
}
