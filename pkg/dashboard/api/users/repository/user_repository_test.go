package repository

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/franszhafran/lkc-back-end/lib/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	require.NoError(t, err)

	err = db.AutoMigrate(&models.User{})
	require.NoError(t, err)

	return db
}

func TestUserRepository_Create(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	user := &models.User{
		ID:    uuid.New(),
		Email: "test@example.com",
		Name:  "Test User",
		Role:  "member",
	}

	err := repo.Create(user)
	assert.NoError(t, err)

	found, err := repo.GetByID(user.ID)
	assert.NoError(t, err)
	assert.Equal(t, user.Email, found.Email)
}

func TestUserRepository_GetByEmail(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	user := &models.User{
		ID:    uuid.New(),
		Email: "test-getemail@example.com",
		Name:  "Test User",
		Role:  "member",
	}

	err := repo.Create(user)
	require.NoError(t, err)

	found, err := repo.GetByEmail(user.Email)
	assert.NoError(t, err)
	assert.Equal(t, user.ID, found.ID)
}

func TestUserRepository_List(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	for i := 0; i < 5; i++ {
		user := &models.User{
			ID:    uuid.New(),
			Email: fmt.Sprintf("test-list-%d@example.com", i),
			Name:  fmt.Sprintf("Test User %d", i),
			Role:  "member",
		}
		err := repo.Create(user)
		require.NoError(t, err)
	}

	users, total, err := repo.List(1, 10, "", "")
	assert.NoError(t, err)
	assert.GreaterOrEqual(t, int(total), 5)
	assert.GreaterOrEqual(t, len(users), 5)
}

func TestUserRepository_Update(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	user := &models.User{
		ID:    uuid.New(),
		Email: "test-update@example.com",
		Name:  "Test User",
		Role:  "member",
	}

	err := repo.Create(user)
	require.NoError(t, err)

	user.Name = "Updated Name"
	err = repo.Update(user)
	assert.NoError(t, err)

	found, err := repo.GetByID(user.ID)
	assert.NoError(t, err)
	assert.Equal(t, "Updated Name", found.Name)
}

func TestUserRepository_Delete(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	user := &models.User{
		ID:    uuid.New(),
		Email: "test-delete@example.com",
		Name:  "Test User",
		Role:  "member",
	}

	err := repo.Create(user)
	require.NoError(t, err)

	err = repo.Delete(user.ID)
	assert.NoError(t, err)

	_, err = repo.GetByID(user.ID)
	assert.Error(t, err)
}
