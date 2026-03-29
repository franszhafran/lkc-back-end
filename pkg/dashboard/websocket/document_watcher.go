package websocket

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/gofiber/contrib/websocket"
	"github.com/google/uuid"
	"github.com/franszhafran/lkc-back-end/lib/events"
	"github.com/franszhafran/lkc-back-end/lib/log"
)

// DocumentWatcher manages WebSocket connections for document watching
type DocumentWatcher struct {
	publisher   *events.DocumentEventPublisher
	connections map[uuid.UUID]map[*websocket.Conn]bool // documentID -> connections
	mu          sync.RWMutex
	ctx         context.Context
	cancel      context.CancelFunc
}

// NewDocumentWatcher creates a new document watcher
func NewDocumentWatcher(publisher *events.DocumentEventPublisher) *DocumentWatcher {
	ctx, cancel := context.WithCancel(context.Background())

	watcher := &DocumentWatcher{
		publisher:   publisher,
		connections: make(map[uuid.UUID]map[*websocket.Conn]bool),
		ctx:         ctx,
		cancel:      cancel,
	}

	// Start Redis subscriber in background
	go watcher.subscribeToEvents()

	return watcher
}

// HandleConnection handles a new WebSocket connection for a document
func (w *DocumentWatcher) HandleConnection(c *websocket.Conn, documentID uuid.UUID) {
	// Register connection
	w.registerConnection(documentID, c)
	defer w.unregisterConnection(documentID, c)

	// Send latest event on connect (if available)
	w.sendLatestEvent(c, documentID)

	// Keep connection alive and handle incoming messages (ping/pong)
	for {
		messageType, message, err := c.ReadMessage()
		if err != nil {
			// Connection closed or error
			break
		}

		// Handle ping/pong
		isPingMessage := messageType == websocket.PingMessage
		if isPingMessage {
			if err := c.WriteMessage(websocket.PongMessage, nil); err != nil {
				break
			}
		}

		// Handle client messages (e.g., ping to keep alive)
		var msg map[string]interface{}
		if err := json.Unmarshal(message, &msg); err == nil {
			msgType, ok := msg["type"].(string)
			isPing := ok && msgType == "ping"
			if isPing {
				response := map[string]string{"type": "pong", "timestamp": time.Now().Format(time.RFC3339)}
				if err := c.WriteJSON(response); err != nil {
					break
				}
			}
		}
	}
}

// registerConnection adds a connection to the watch list
func (w *DocumentWatcher) registerConnection(documentID uuid.UUID, conn *websocket.Conn) {
	w.mu.Lock()
	defer w.mu.Unlock()

	hasNoConnectionsForDocument := w.connections[documentID] == nil
	if hasNoConnectionsForDocument {
		w.connections[documentID] = make(map[*websocket.Conn]bool)
	}

	w.connections[documentID][conn] = true
	log.Info("WebSocket connection registered for document: " + documentID.String())
}

// unregisterConnection removes a connection from the watch list
func (w *DocumentWatcher) unregisterConnection(documentID uuid.UUID, conn *websocket.Conn) {
	w.mu.Lock()
	defer w.mu.Unlock()

	hasConnectionsForDocument := w.connections[documentID] != nil
	if hasConnectionsForDocument {
		delete(w.connections[documentID], conn)

		// Clean up empty maps
		hasNoMoreConnections := len(w.connections[documentID]) == 0
		if hasNoMoreConnections {
			delete(w.connections, documentID)
		}
	}

	conn.Close()
	log.Info("WebSocket connection closed for document: " + documentID.String())
}

// sendLatestEvent sends the most recent event to a newly connected client
func (w *DocumentWatcher) sendLatestEvent(conn *websocket.Conn, documentID uuid.UUID) {
	event, err := w.publisher.GetLatestEvent(context.Background(), documentID)
	if err != nil || event == nil {
		return
	}

	w.sendEventToConnection(conn, *event)
}

// subscribeToEvents subscribes to Redis Pub/Sub and broadcasts to WebSocket clients
func (w *DocumentWatcher) subscribeToEvents() {
	err := w.publisher.Subscribe(w.ctx, func(event events.DocumentEvent) error {
		w.broadcastEvent(event)
		return nil
	})

	if err != nil {
		log.Error(err, "Redis subscription error")
	}
}

// broadcastEvent sends an event to all connections watching the document
func (w *DocumentWatcher) broadcastEvent(event events.DocumentEvent) {
	w.mu.RLock()
	connections, exists := w.connections[event.DocumentID]
	w.mu.RUnlock()

	hasNoConnections := !exists
	if hasNoConnections {
		return
	}

	// Send to all connections for this document
	for conn := range connections {
		w.sendEventToConnection(conn, event)
	}
}

// sendEventToConnection sends an event to a specific connection
func (w *DocumentWatcher) sendEventToConnection(conn *websocket.Conn, event events.DocumentEvent) {
	if err := conn.WriteJSON(event); err != nil {
		log.Error(err, "Failed to send event to WebSocket client")
	}
}

// Close shuts down the watcher
func (w *DocumentWatcher) Close() {
	w.cancel()

	w.mu.Lock()
	defer w.mu.Unlock()

	// Close all connections
	for _, connections := range w.connections {
		for conn := range connections {
			conn.Close()
		}
	}

	w.connections = make(map[uuid.UUID]map[*websocket.Conn]bool)
}

// GetStats returns statistics about active connections
func (w *DocumentWatcher) GetStats() map[string]interface{} {
	w.mu.RLock()
	defer w.mu.RUnlock()

	totalConnections := 0
	documentsWatched := make([]string, 0, len(w.connections))

	for docID, connections := range w.connections {
		totalConnections += len(connections)
		documentsWatched = append(documentsWatched, docID.String())
	}

	return map[string]interface{}{
		"active_connections": totalConnections,
		"documents_watched":  documentsWatched,
		"unique_documents":   len(w.connections),
	}
}
