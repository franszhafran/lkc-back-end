package testutil

import (
	"github.com/google/uuid"
	"github.com/franszhafran/lkc-back-end/lib/models"
)

// NewTestUser creates a test user
func NewTestUser() *models.User {
	return &models.User{
		ID:    uuid.New(),
		Email: "test@example.com",
		Name:  "Test User",
	}
}

// NewTestDocument creates a test document
func NewTestDocument(createdBy uuid.UUID) *models.Document {
	return &models.Document{
		ID:               uuid.New(),
		Filename:         "test.pdf",
		OriginalFilename: "test.pdf",
		MimeType:         "application/pdf",
		Size:             1024,
		StoragePath:      "/uploads/test.pdf",
		CreatedBy:        &createdBy,
		IsPublic:         false,
		Status:           models.DocumentStatusProcessing,
	}
}

// NewTestChat creates a test chat
func NewTestChat(userID uuid.UUID) *models.Chat {
	return &models.Chat{
		ID:     uuid.New(),
		Title:  "Test Chat",
		UserID: userID,
		Model:  "gpt-4",
	}
}

// NewTestChatMessage creates a test chat message
func NewTestChatMessage(chatID uuid.UUID) *models.ChatMessage {
	return &models.ChatMessage{
		ID:      uuid.New(),
		ChatID:  chatID,
		Role:    "user",
		Content: "Hello, world!",
	}
}

// NewTestRole creates a test role
func NewTestRole() *models.Role {
	id := uuid.New()
	return &models.Role{
		ID:          id,
		Name:        "test_role_" + id.String()[:8],
		Description: "Test Role",
	}
}

// NewTestPermission creates a test permission
func NewTestPermission() *models.Permission {
	id := uuid.New()
	return &models.Permission{
		ID:          id,
		Name:        "test.permission." + id.String()[:8],
		Description: "Test Permission",
		Category:    "test",
	}
}
