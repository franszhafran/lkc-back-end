package outbox

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/franszhafran/lkc-back-end/lib/models"
	"github.com/franszhafran/lkc-back-end/lib/testutil"
	"gorm.io/gorm"
)

func TestOutboxService_Create(t *testing.T) {
	db := testutil.SetupTestDB(t)
	service := NewOutboxService(db)

	documentID := uuid.New()
	payload := map[string]interface{}{
		"document_id": documentID,
		"action":      "process",
	}

	err := service.Create(models.OutboxEventTypeDocumentProcessing, documentID, payload)
	assert.NoError(t, err)

	// Verify created
	messages, err := service.GetPendingMessages(10)
	assert.NoError(t, err)
	assert.Len(t, messages, 1)
	assert.Equal(t, models.OutboxStatusPending, messages[0].Status)
	assert.Equal(t, documentID, messages[0].AggregateID)
}

func TestOutboxService_CreateInTransaction(t *testing.T) {
	db := testutil.SetupTestDB(t)
	service := NewOutboxService(db)

	documentID := uuid.New()
	payload := map[string]interface{}{
		"document_id": documentID,
		"action":      "process",
	}

	// Create in transaction
	err := db.Transaction(func(tx *gorm.DB) error {
		return service.CreateInTransaction(tx, models.OutboxEventTypeDocumentProcessing, documentID, payload)
	})
	assert.NoError(t, err)

	// Verify created
	messages, err := service.GetPendingMessages(10)
	assert.NoError(t, err)
	assert.Len(t, messages, 1)
}

func TestOutboxService_CreateInTransaction_RollbackOnError(t *testing.T) {
	db := testutil.SetupTestDB(t)
	service := NewOutboxService(db)

	documentID := uuid.New()
	payload := map[string]interface{}{
		"document_id": documentID,
		"action":      "process",
	}

	// Transaction that fails
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := service.CreateInTransaction(tx, models.OutboxEventTypeDocumentProcessing, documentID, payload); err != nil {
			return err
		}
		// Force rollback
		return errors.New("forced error")
	})
	assert.Error(t, err)

	// Verify NOT created (rolled back)
	messages, err := service.GetPendingMessages(10)
	assert.NoError(t, err)
	assert.Len(t, messages, 0)
}

func TestOutboxService_GetPendingMessages(t *testing.T) {
	db := testutil.SetupTestDBWithCleanup(t)
	service := NewOutboxService(db)

	// Create multiple messages
	for i := 0; i < 5; i++ {
		documentID := uuid.New()
		payload := map[string]interface{}{
			"document_id": documentID,
			"action":      "process",
		}
		err := service.Create(models.OutboxEventTypeDocumentProcessing, documentID, payload)
		require.NoError(t, err)
	}

	// Get pending messages
	messages, err := service.GetPendingMessages(10)
	assert.NoError(t, err)
	assert.Len(t, messages, 5)
	assert.Equal(t, models.OutboxStatusPending, messages[0].Status)
}

func TestOutboxService_GetPendingMessages_WithLimit(t *testing.T) {
	db := testutil.SetupTestDBWithCleanup(t)
	service := NewOutboxService(db)

	// Create 10 messages
	for i := 0; i < 10; i++ {
		documentID := uuid.New()
		payload := map[string]interface{}{
			"document_id": documentID,
			"action":      "process",
		}
		err := service.Create(models.OutboxEventTypeDocumentProcessing, documentID, payload)
		require.NoError(t, err)
	}

	// Get only 5
	messages, err := service.GetPendingMessages(5)
	assert.NoError(t, err)
	assert.Len(t, messages, 5)
}

func TestOutboxService_MarkAsProcessing(t *testing.T) {
	db := testutil.SetupTestDB(t)
	service := NewOutboxService(db)

	documentID := uuid.New()
	payload := map[string]interface{}{
		"document_id": documentID,
		"action":      "process",
	}

	err := service.Create(models.OutboxEventTypeDocumentProcessing, documentID, payload)
	require.NoError(t, err)

	messages, err := service.GetPendingMessages(1)
	require.NoError(t, err)
	require.Len(t, messages, 1)

	// Mark as processing
	err = service.MarkAsProcessing(messages[0].ID)
	assert.NoError(t, err)

	// Verify status changed
	var updated models.Outbox
	err = db.Where("id = ?", messages[0].ID).First(&updated).Error
	assert.NoError(t, err)
	assert.Equal(t, models.OutboxStatusProcessing, updated.Status)

	// Should no longer appear in pending
	pendingMessages, err := service.GetPendingMessages(10)
	assert.NoError(t, err)
	assert.Len(t, pendingMessages, 0)
}

func TestOutboxService_MarkAsCompleted(t *testing.T) {
	db := testutil.SetupTestDB(t)
	service := NewOutboxService(db)

	documentID := uuid.New()
	payload := map[string]interface{}{
		"document_id": documentID,
		"action":      "process",
	}

	err := service.Create(models.OutboxEventTypeDocumentProcessing, documentID, payload)
	require.NoError(t, err)

	messages, err := service.GetPendingMessages(1)
	require.NoError(t, err)
	require.Len(t, messages, 1)

	// Mark as completed
	err = service.MarkAsCompleted(messages[0].ID)
	assert.NoError(t, err)

	// Verify status changed
	var updated models.Outbox
	err = db.Where("id = ?", messages[0].ID).First(&updated).Error
	assert.NoError(t, err)
	assert.Equal(t, models.OutboxStatusCompleted, updated.Status)
	assert.NotNil(t, updated.ProcessedAt)
}

func TestOutboxService_MarkAsFailed(t *testing.T) {
	db := testutil.SetupTestDB(t)
	service := NewOutboxService(db)

	documentID := uuid.New()
	payload := map[string]interface{}{
		"document_id": documentID,
		"action":      "process",
	}

	err := service.Create(models.OutboxEventTypeDocumentProcessing, documentID, payload)
	require.NoError(t, err)

	messages, err := service.GetPendingMessages(1)
	require.NoError(t, err)
	require.Len(t, messages, 1)

	// Mark as failed
	errorMsg := "Test error"
	err = service.MarkAsFailed(messages[0].ID, errorMsg)
	assert.NoError(t, err)

	// Verify status and error message
	var updated models.Outbox
	err = db.Where("id = ?", messages[0].ID).First(&updated).Error
	assert.NoError(t, err)
	assert.Equal(t, models.OutboxStatusPending, updated.Status) // Should retry
	assert.Equal(t, 1, updated.Retries)
	assert.NotNil(t, updated.ErrorMessage)
	assert.Equal(t, errorMsg, *updated.ErrorMessage)
}

func TestOutboxService_MarkAsFailed_MaxRetriesReached(t *testing.T) {
	db := testutil.SetupTestDB(t)
	service := NewOutboxService(db)

	documentID := uuid.New()
	payload := map[string]interface{}{
		"document_id": documentID,
		"action":      "process",
	}

	err := service.Create(models.OutboxEventTypeDocumentProcessing, documentID, payload)
	require.NoError(t, err)

	messages, err := service.GetPendingMessages(1)
	require.NoError(t, err)
	require.Len(t, messages, 1)

	// Fail 3 times
	for i := 0; i < 3; i++ {
		err = service.MarkAsFailed(messages[0].ID, "Test error")
		require.NoError(t, err)
	}

	// Verify permanently failed
	var updated models.Outbox
	err = db.Where("id = ?", messages[0].ID).First(&updated).Error
	assert.NoError(t, err)
	assert.Equal(t, models.OutboxStatusFailed, updated.Status)
	assert.Equal(t, 3, updated.Retries)
}

func TestOutboxService_CleanupOldMessages(t *testing.T) {
	db := testutil.SetupTestDB(t)
	service := NewOutboxService(db)

	documentID := uuid.New()
	payload := map[string]interface{}{
		"document_id": documentID,
		"action":      "process",
	}

	// Create and complete a message
	err := service.Create(models.OutboxEventTypeDocumentProcessing, documentID, payload)
	require.NoError(t, err)

	messages, err := service.GetPendingMessages(1)
	require.NoError(t, err)
	require.Len(t, messages, 1)

	err = service.MarkAsCompleted(messages[0].ID)
	require.NoError(t, err)

	// Update processed_at to be old
	oldTime := time.Now().AddDate(0, 0, -10)
	err = db.Model(&models.Outbox{}).Where("id = ?", messages[0].ID).Update("processed_at", oldTime).Error
	require.NoError(t, err)

	// Cleanup messages older than 7 days
	err = service.CleanupOldMessages(7)
	assert.NoError(t, err)

	// Verify deleted
	var count int64
	err = db.Model(&models.Outbox{}).Where("id = ?", messages[0].ID).Count(&count).Error
	assert.NoError(t, err)
	assert.Equal(t, int64(0), count)
}
