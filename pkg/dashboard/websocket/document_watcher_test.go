package websocket

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/franszhafran/lkc-back-end/lib/events"
	"github.com/franszhafran/lkc-back-end/lib/models"
	"github.com/franszhafran/lkc-back-end/lib/testutil"
)

func TestNewDocumentWatcher(t *testing.T) {
	redisClient, err := testutil.InitializeCacheTest()
	require.NoError(t, err)

	publisher := events.NewDocumentEventPublisher(redisClient)
	watcher := NewDocumentWatcher(publisher)

	assert.NotNil(t, watcher)
	assert.NotNil(t, watcher.publisher)
	assert.NotNil(t, watcher.connections)
	assert.NotNil(t, watcher.ctx)
	assert.NotNil(t, watcher.cancel)

	// Cleanup
	watcher.Close()
}

func TestDocumentWatcher_GetStats_NoConnections(t *testing.T) {
	redisClient, err := testutil.InitializeCacheTest()
	require.NoError(t, err)

	publisher := events.NewDocumentEventPublisher(redisClient)
	watcher := NewDocumentWatcher(publisher)
	defer watcher.Close()

	stats := watcher.GetStats()

	assert.NotNil(t, stats)
	assert.Equal(t, 0, stats["active_connections"])
	assert.Equal(t, 0, stats["unique_documents"])
	assert.IsType(t, []string{}, stats["documents_watched"])
}

func TestDocumentWatcher_ConnectionManagement(t *testing.T) {
	t.Skip("WebSocket connection tests require mock WebSocket connections")
}

func TestDocumentWatcher_BroadcastEvent(t *testing.T) {
	redisClient, err := testutil.InitializeCacheTest()
	require.NoError(t, err)

	publisher := events.NewDocumentEventPublisher(redisClient)
	watcher := NewDocumentWatcher(publisher)
	defer watcher.Close()

	// Test broadcasting to a document with no connections
	documentID := uuid.New()
	event := events.DocumentEvent{
		DocumentID: documentID,
		EventType:  events.EventTypeProcessingSuccess,
		NewStatus:  models.DocumentStatusReady,
		Message:    "Test event",
	}

	// Should not panic with no connections
	watcher.broadcastEvent(event)

	// Verify no connections registered
	stats := watcher.GetStats()
	assert.Equal(t, 0, stats["active_connections"])
}

func TestDocumentWatcher_Close(t *testing.T) {
	redisClient, err := testutil.InitializeCacheTest()
	require.NoError(t, err)

	publisher := events.NewDocumentEventPublisher(redisClient)
	watcher := NewDocumentWatcher(publisher)

	// Close the watcher
	watcher.Close()

	// Verify connections map is empty
	watcher.mu.RLock()
	connectionsEmpty := len(watcher.connections) == 0
	watcher.mu.RUnlock()

	assert.True(t, connectionsEmpty)
}

// Note: Full WebSocket integration tests should be done at the integration test level
// with real Redis Pub/Sub and WebSocket connections. These unit tests verify the
// basic structure and non-WebSocket functionality.

func TestDocumentWatcher_Concurrency(t *testing.T) {
	redisClient, err := testutil.InitializeCacheTest()
	require.NoError(t, err)

	publisher := events.NewDocumentEventPublisher(redisClient)
	watcher := NewDocumentWatcher(publisher)
	defer watcher.Close()

	// Test concurrent access to GetStats (read lock)
	done := make(chan bool)

	for i := 0; i < 10; i++ {
		go func() {
			stats := watcher.GetStats()
			assert.NotNil(t, stats)
			done <- true
		}()
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}
}

func TestDocumentWatcher_BroadcastEvent_Concurrency(t *testing.T) {
	redisClient, err := testutil.InitializeCacheTest()
	require.NoError(t, err)

	publisher := events.NewDocumentEventPublisher(redisClient)
	watcher := NewDocumentWatcher(publisher)
	defer watcher.Close()

	documentID := uuid.New()

	// Test concurrent broadcasts
	done := make(chan bool)

	for i := 0; i < 10; i++ {
		go func(idx int) {
			event := events.DocumentEvent{
				DocumentID: documentID,
				EventType:  events.EventTypeProcessingSuccess,
				NewStatus:  models.DocumentStatusReady,
			}
			watcher.broadcastEvent(event)
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}

	// Should not panic and connections should still be empty
	stats := watcher.GetStats()
	assert.Equal(t, 0, stats["active_connections"])
}
