package events

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/franszhafran/lkc-back-end/lib/models"
)

// DocumentEvent represents a status change event for a document
type DocumentEvent struct {
	DocumentID uuid.UUID             `json:"document_id"`
	EventType  string                `json:"event_type"` // "status_changed", "processing_started", etc.
	OldStatus  models.DocumentStatus `json:"old_status,omitempty"`
	NewStatus  models.DocumentStatus `json:"new_status"`
	Message    string                `json:"message,omitempty"`
	Timestamp  time.Time             `json:"timestamp"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}

const (
	EventTypeStatusChanged     = "status_changed"
	EventTypeProcessingStarted = "processing_started"
	EventTypeProcessingFailed  = "processing_failed"
	EventTypeProcessingSuccess = "processing_success"
)

const (
	// Redis Pub/Sub channel for broadcasting events
	DocumentEventChannel = "document-events"

	// Event history TTL (7 days)
	EventHistoryTTL = 7 * 24 * time.Hour
)

// DocumentEventPublisher handles publishing document events to Redis
type DocumentEventPublisher struct {
	redis *redis.Client
}

// NewDocumentEventPublisher creates a new event publisher
func NewDocumentEventPublisher(redisClient *redis.Client) *DocumentEventPublisher {
	return &DocumentEventPublisher{redis: redisClient}
}

// PublishStatusChange publishes a document status change event
func (p *DocumentEventPublisher) PublishStatusChange(ctx context.Context, documentID uuid.UUID, oldStatus, newStatus models.DocumentStatus, message string) error {
	event := DocumentEvent{
		DocumentID: documentID,
		EventType:  EventTypeStatusChanged,
		OldStatus:  oldStatus,
		NewStatus:  newStatus,
		Message:    message,
		Timestamp:  time.Now(),
	}

	return p.publish(ctx, event)
}

// PublishEvent publishes a generic document event
func (p *DocumentEventPublisher) PublishEvent(ctx context.Context, event DocumentEvent) error {
	hasNoTimestamp := event.Timestamp.IsZero()
	if hasNoTimestamp {
		event.Timestamp = time.Now()
	}

	return p.publish(ctx, event)
}

// publish publishes event to Redis Pub/Sub and stores in sorted set for history
func (p *DocumentEventPublisher) publish(ctx context.Context, event DocumentEvent) error {
	// Serialize event
	eventData, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	// 1. Publish to Pub/Sub channel for real-time delivery
	if err := p.redis.Publish(ctx, DocumentEventChannel, eventData).Err(); err != nil {
		return fmt.Errorf("failed to publish event: %w", err)
	}

	// 2. Store in sorted set for event history (score = timestamp)
	eventKey := fmt.Sprintf("document:%s:events", event.DocumentID)
	score := float64(event.Timestamp.Unix())

	if err := p.redis.ZAdd(ctx, eventKey, redis.Z{
		Score:  score,
		Member: eventData,
	}).Err(); err != nil {
		return fmt.Errorf("failed to store event in history: %w", err)
	}

	// 3. Set TTL on event history (7 days)
	if err := p.redis.Expire(ctx, eventKey, EventHistoryTTL).Err(); err != nil {
		return fmt.Errorf("failed to set TTL on event history: %w", err)
	}

	return nil
}

// GetEventsSince retrieves events for a document since a given timestamp
func (p *DocumentEventPublisher) GetEventsSince(ctx context.Context, documentID uuid.UUID, since time.Time) ([]DocumentEvent, error) {
	eventKey := fmt.Sprintf("document:%s:events", documentID)

	// Query sorted set by score (timestamp)
	minScore := float64(since.Unix())
	maxScore := "+inf"

	results, err := p.redis.ZRangeByScore(ctx, eventKey, &redis.ZRangeBy{
		Min: fmt.Sprintf("%f", minScore),
		Max: maxScore,
	}).Result()

	if err != nil {
		return nil, fmt.Errorf("failed to get events: %w", err)
	}

	// Deserialize events
	events := make([]DocumentEvent, 0, len(results))
	for _, result := range results {
		var event DocumentEvent
		if err := json.Unmarshal([]byte(result), &event); err != nil {
			continue // Skip malformed events
		}
		events = append(events, event)
	}

	return events, nil
}

// GetLatestEvent retrieves the most recent event for a document
func (p *DocumentEventPublisher) GetLatestEvent(ctx context.Context, documentID uuid.UUID) (*DocumentEvent, error) {
	eventKey := fmt.Sprintf("document:%s:events", documentID)

	// Get last element from sorted set
	results, err := p.redis.ZRevRange(ctx, eventKey, 0, 0).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get latest event: %w", err)
	}

	hasNoEvents := len(results) == 0
	if hasNoEvents {
		return nil, nil
	}

	var event DocumentEvent
	if err := json.Unmarshal([]byte(results[0]), &event); err != nil {
		return nil, fmt.Errorf("failed to unmarshal event: %w", err)
	}

	return &event, nil
}

// Subscribe subscribes to document events and calls handler for each event
func (p *DocumentEventPublisher) Subscribe(ctx context.Context, handler func(DocumentEvent) error) error {
	pubsub := p.redis.Subscribe(ctx, DocumentEventChannel)
	defer pubsub.Close()

	// Wait for subscription confirmation
	_, err := pubsub.Receive(ctx)
	if err != nil {
		return fmt.Errorf("failed to subscribe: %w", err)
	}

	// Listen for messages
	ch := pubsub.Channel()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case msg := <-ch:
			var event DocumentEvent
			if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
				continue // Skip malformed events
			}

			if err := handler(event); err != nil {
				// Log error but continue processing
				continue
			}
		}
	}
}
