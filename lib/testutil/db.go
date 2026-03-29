package testutil

import (
	"testing"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/franszhafran/lkc-back-end/lib/database"
	"github.com/franszhafran/lkc-back-end/lib/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// SetupTestDB creates an in-memory SQLite database for testing
func SetupTestDB(t *testing.T) *gorm.DB {
	// Use :memory: for truly isolated per-connection database
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)

	// Auto-migrate all models
	err = db.AutoMigrate(
		&models.User{},
		&models.Role{},
		&models.Permission{},
		&models.UserRole{},
		&models.RolePermission{},
		&models.Document{},
		&models.Chat{},
		&models.ChatDocument{},
		&models.ChatMessage{},
		&models.Outbox{},
	)
	require.NoError(t, err)

	return db
}

// SeedTestData seeds common test data
func SeedTestData(t *testing.T, db *gorm.DB) {
	// Seed default roles
	roles := []models.Role{
		{Name: "admin", Description: "Administrator"},
		{Name: "member", Description: "Standard user"},
	}
	for _, role := range roles {
		err := db.Create(&role).Error
		require.NoError(t, err)
	}

	// Seed default permissions
	permissions := []models.Permission{
		{Name: "documents.read", Description: "Read documents", Category: "documents"},
		{Name: "documents.create", Description: "Create documents", Category: "documents"},
		{Name: "documents.update", Description: "Update documents", Category: "documents"},
		{Name: "documents.delete", Description: "Delete documents", Category: "documents"},
		{Name: "files.upload", Description: "Upload files", Category: "files"},
		{Name: "files.read", Description: "Read files", Category: "files"},
	}
	for _, perm := range permissions {
		err := db.Create(&perm).Error
		require.NoError(t, err)
	}
}

// CleanupTestDB truncates all tables
func CleanupTestDB(t *testing.T, db *gorm.DB) {
	tables := []interface{}{
		&models.ChatMessage{},
		&models.ChatDocument{},
		&models.Chat{},
		&models.Outbox{},
		&models.Document{},
		&models.RolePermission{},
		&models.UserRole{},
		&models.Permission{},
		&models.Role{},
		&models.User{},
	}

	for _, table := range tables {
		err := db.Session(&gorm.Session{AllowGlobalUpdate: true}).Unscoped().Delete(table).Error
		require.NoError(t, err)
	}
}

// SetupTestDBWithCleanup creates a test DB and registers cleanup
func SetupTestDBWithCleanup(t *testing.T) *gorm.DB {
	db := SetupTestDB(t)
	t.Cleanup(func() {
		CleanupTestDB(t, db)
	})
	return db
}

// InitializeCacheTest creates an in-memory Redis for testing
func InitializeCacheTest() (*redis.Client, error) {
	return database.InitializeCacheTest()
}
