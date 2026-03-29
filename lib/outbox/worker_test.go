package outbox

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/franszhafran/lkc-back-end/lib/models"
	"github.com/franszhafran/lkc-back-end/lib/testutil"
)

func TestWorker_RegisterProcessor(t *testing.T) {
	db := testutil.SetupTestDB(t)
	service := NewOutboxService(db)
	worker := NewWorker(service, 1*time.Second, 10)

	called := false
	processor := func(ctx context.Context, aggregateID uuid.UUID, payload json.RawMessage) error {
		called = true
		return nil
	}

	worker.RegisterProcessor(models.OutboxEventTypeDocumentProcessing, processor)

	// Verify processor registered
	assert.NotNil(t, worker.processors[models.OutboxEventTypeDocumentProcessing])
	assert.False(t, called) // Not called yet
}

func TestWorker_ProcessMessage_Success(t *testing.T) {
	db := testutil.SetupTestDB(t)
	service := NewOutboxService(db)
	worker := NewWorker(service, 1*time.Second, 10)

	// Create outbox message
	documentID := uuid.New()
	payload := map[string]interface{}{
		"document_id": documentID,
		"action":      "process",
	}
	err := service.Create(models.OutboxEventTypeDocumentProcessing, documentID, payload)
	require.NoError(t, err)

	// Register processor
	var processedID uuid.UUID
	var processedPayload json.RawMessage
	processor := func(ctx context.Context, aggregateID uuid.UUID, payload json.RawMessage) error {
		processedID = aggregateID
		processedPayload = payload
		return nil
	}
	worker.RegisterProcessor(models.OutboxEventTypeDocumentProcessing, processor)

	// Get message and process it
	messages, err := service.GetPendingMessages(1)
	require.NoError(t, err)
	require.Len(t, messages, 1)

	ctx := context.Background()
	worker.processMessage(ctx, messages[0])

	// Verify processed
	assert.Equal(t, documentID, processedID)
	assert.NotNil(t, processedPayload)

	// Verify message marked as completed
	var updated models.Outbox
	err = db.Where("id = ?", messages[0].ID).First(&updated).Error
	assert.NoError(t, err)
	assert.Equal(t, models.OutboxStatusCompleted, updated.Status)
	assert.NotNil(t, updated.ProcessedAt)
}

func TestWorker_ProcessMessage_ProcessorFails(t *testing.T) {
	db := testutil.SetupTestDB(t)
	service := NewOutboxService(db)
	worker := NewWorker(service, 1*time.Second, 10)

	// Create outbox message
	documentID := uuid.New()
	payload := map[string]interface{}{
		"document_id": documentID,
		"action":      "process",
	}
	err := service.Create(models.OutboxEventTypeDocumentProcessing, documentID, payload)
	require.NoError(t, err)

	// Register failing processor
	processor := func(ctx context.Context, aggregateID uuid.UUID, payload json.RawMessage) error {
		return errors.New("processor failed")
	}
	worker.RegisterProcessor(models.OutboxEventTypeDocumentProcessing, processor)

	// Get message and process it
	messages, err := service.GetPendingMessages(1)
	require.NoError(t, err)
	require.Len(t, messages, 1)

	ctx := context.Background()
	worker.processMessage(ctx, messages[0])

	// Verify message marked as failed (but pending for retry)
	var updated models.Outbox
	err = db.Where("id = ?", messages[0].ID).First(&updated).Error
	assert.NoError(t, err)
	assert.Equal(t, models.OutboxStatusPending, updated.Status) // Retrying
	assert.Equal(t, 1, updated.Retries)
	assert.NotNil(t, updated.ErrorMessage)
}

func TestWorker_ProcessMessage_NoProcessorRegistered(t *testing.T) {
	db := testutil.SetupTestDB(t)
	service := NewOutboxService(db)
	worker := NewWorker(service, 1*time.Second, 10)

	// Create outbox message
	documentID := uuid.New()
	payload := map[string]interface{}{
		"document_id": documentID,
		"action":      "process",
	}
	err := service.Create(models.OutboxEventTypeDocumentProcessing, documentID, payload)
	require.NoError(t, err)

	// Don't register any processor

	// Get message and process it
	messages, err := service.GetPendingMessages(1)
	require.NoError(t, err)
	require.Len(t, messages, 1)

	ctx := context.Background()
	worker.processMessage(ctx, messages[0])

	// Verify message marked as failed
	var updated models.Outbox
	err = db.Where("id = ?", messages[0].ID).First(&updated).Error
	assert.NoError(t, err)
	assert.Equal(t, models.OutboxStatusPending, updated.Status) // Will retry
	assert.NotNil(t, updated.ErrorMessage)
	assert.Contains(t, *updated.ErrorMessage, "No processor registered")
}

func TestWorker_ProcessBatch(t *testing.T) {
	db := testutil.SetupTestDBWithCleanup(t)
	service := NewOutboxService(db)
	worker := NewWorker(service, 1*time.Second, 10)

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

	// Register processor
	processedCount := 0
	processor := func(ctx context.Context, aggregateID uuid.UUID, payload json.RawMessage) error {
		processedCount++
		return nil
	}
	worker.RegisterProcessor(models.OutboxEventTypeDocumentProcessing, processor)

	// Process batch
	ctx := context.Background()
	worker.processBatch(ctx)

	// Verify all processed
	assert.Equal(t, 5, processedCount)

	// Verify no more pending messages
	messages, err := service.GetPendingMessages(10)
	assert.NoError(t, err)
	assert.Len(t, messages, 0)
}

func TestWorker_ProcessBatch_RespectsBatchSize(t *testing.T) {
	db := testutil.SetupTestDBWithCleanup(t)
	service := NewOutboxService(db)
	worker := NewWorker(service, 1*time.Second, 3) // Batch size 3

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

	// Register processor
	processedCount := 0
	processor := func(ctx context.Context, aggregateID uuid.UUID, payload json.RawMessage) error {
		processedCount++
		return nil
	}
	worker.RegisterProcessor(models.OutboxEventTypeDocumentProcessing, processor)

	// Process one batch
	ctx := context.Background()
	worker.processBatch(ctx)

	// Should only process batch size
	assert.Equal(t, 3, processedCount)

	// Verify 7 still pending
	messages, err := service.GetPendingMessages(10)
	assert.NoError(t, err)
	assert.Len(t, messages, 7)
}

func TestWorker_StartAndStop(t *testing.T) {
	db := testutil.SetupTestDB(t)
	service := NewOutboxService(db)
	worker := NewWorker(service, 100*time.Millisecond, 10)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start worker in background
	go worker.Start(ctx)

	// Give it time to start
	time.Sleep(50 * time.Millisecond)
	assert.True(t, worker.running)

	// Stop worker
	cancel()
	time.Sleep(150 * time.Millisecond)

	// Worker should have stopped
	assert.False(t, worker.running)
}

func TestWorker_ProcessesMessagesAutomatically(t *testing.T) {
	db := testutil.SetupTestDB(t)
	service := NewOutboxService(db)
	worker := NewWorker(service, 100*time.Millisecond, 10)

	// Create message
	documentID := uuid.New()
	payload := map[string]interface{}{
		"document_id": documentID,
		"action":      "process",
	}
	err := service.Create(models.OutboxEventTypeDocumentProcessing, documentID, payload)
	require.NoError(t, err)

	// Register processor
	processed := make(chan bool, 1)
	processor := func(ctx context.Context, aggregateID uuid.UUID, payload json.RawMessage) error {
		processed <- true
		return nil
	}
	worker.RegisterProcessor(models.OutboxEventTypeDocumentProcessing, processor)

	// Start worker
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	go worker.Start(ctx)

	// Wait for processing
	select {
	case <-processed:
		// Success - cancel context to stop worker before checking
		cancel()
		time.Sleep(50 * time.Millisecond) // Give worker time to stop
	case <-ctx.Done():
		t.Fatal("Message was not processed within timeout")
	}

	// Verify message completed
	messages, err := service.GetPendingMessages(10)
	assert.NoError(t, err)
	assert.Len(t, messages, 0)
}
