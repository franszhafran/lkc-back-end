package events

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/franszhafran/lkc-back-end/lib/models"
	"github.com/franszhafran/lkc-back-end/lib/testutil"
)

func TestDocumentEventPublisher_PublishStatusChange_Success(t *testing.T) {
	t.Skip("Skipping test that requires Redis Pub/Sub (not supported by miniredis)")

	redisClient, err := testutil.InitializeCacheTest()
	require.NoError(t, err)

	publisher := NewDocumentEventPublisher(redisClient)

	documentID := uuid.New()
	oldStatus := models.DocumentStatusProcessing
	newStatus := models.DocumentStatusReady
	message := "Document processed successfully"

	ctx := context.Background()
	err = publisher.PublishStatusChange(ctx, documentID, oldStatus, newStatus, message)
	assert.NoError(t, err)

	// Verify event was stored in history
	events, err := publisher.GetEventsSince(ctx, documentID, time.Now().Add(-1*time.Hour))
	assert.NoError(t, err)
	assert.Len(t, events, 1)
	assert.Equal(t, documentID, events[0].DocumentID)
	assert.Equal(t, EventTypeStatusChanged, events[0].EventType)
	assert.Equal(t, oldStatus, events[0].OldStatus)
	assert.Equal(t, newStatus, events[0].NewStatus)
	assert.Equal(t, message, events[0].Message)
}

func TestDocumentEventPublisher_PublishEvent_Success(t *testing.T) {
	t.Skip("Skipping test that requires Redis Pub/Sub (not supported by miniredis)")
}

func TestDocumentEventPublisher_PublishEvent_WithTimestamp(t *testing.T) {
	t.Skip("Skipping test that requires Redis Pub/Sub (not supported by miniredis)")
}

func TestDocumentEventPublisher_GetEventsSince_MultipleEvents(t *testing.T) {
	t.Skip("Skipping test that requires Redis Pub/Sub (not supported by miniredis)")
}

func TestDocumentEventPublisher_GetEventsSince_FilterByTime(t *testing.T) {
	t.Skip("Skipping test that requires Redis Pub/Sub (not supported by miniredis)")
}

func TestDocumentEventPublisher_GetEventsSince_NoEvents(t *testing.T) {
	redisClient, err := testutil.InitializeCacheTest()
	require.NoError(t, err)

	publisher := NewDocumentEventPublisher(redisClient)

	documentID := uuid.New()
	ctx := context.Background()

	since := time.Now().Add(-1 * time.Hour)
	events, err := publisher.GetEventsSince(ctx, documentID, since)
	assert.NoError(t, err)
	assert.Len(t, events, 0)
}

func TestDocumentEventPublisher_GetLatestEvent_Success(t *testing.T) {
	t.Skip("Skipping test that requires Redis Pub/Sub (not supported by miniredis)")
}

func TestDocumentEventPublisher_GetLatestEvent_NoEvents(t *testing.T) {
	redisClient, err := testutil.InitializeCacheTest()
	require.NoError(t, err)

	publisher := NewDocumentEventPublisher(redisClient)

	documentID := uuid.New()
	ctx := context.Background()

	latestEvent, err := publisher.GetLatestEvent(ctx, documentID)
	assert.NoError(t, err)
	assert.Nil(t, latestEvent)
}

func TestDocumentEventPublisher_Subscribe_ReceivesEvents(t *testing.T) {
	t.Skip("Skipping test that requires Redis Pub/Sub (not supported by miniredis)")
}

func TestDocumentEventPublisher_Subscribe_MultipleEvents(t *testing.T) {
	t.Skip("Skipping test that requires Redis Pub/Sub (not supported by miniredis)")
}

func TestDocumentEventPublisher_Subscribe_ContextCancellation(t *testing.T) {
	t.Skip("Skipping test that requires Redis Pub/Sub (not supported by miniredis)")
}

func TestDocumentEventPublisher_EventWithMetadata(t *testing.T) {
	t.Skip("Skipping test that requires Redis Pub/Sub (not supported by miniredis)")
}
