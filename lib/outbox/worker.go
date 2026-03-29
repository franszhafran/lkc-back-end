package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/franszhafran/lkc-back-end/lib/log"
	"github.com/franszhafran/lkc-back-end/lib/models"
	"github.com/google/uuid"
)

// ProcessorFunc is a function that processes an outbox message
type ProcessorFunc func(ctx context.Context, aggregateID uuid.UUID, payload json.RawMessage) error

// Worker polls the outbox table and processes messages
type Worker struct {
	outboxService *OutboxService
	processors    map[models.OutboxEventType]ProcessorFunc
	pollInterval  time.Duration
	batchSize     int
	stopCh        chan struct{}
	running       bool
}

// NewWorker creates a new outbox worker
func NewWorker(outboxService *OutboxService, pollInterval time.Duration, batchSize int) *Worker {
	return &Worker{
		outboxService: outboxService,
		processors:    make(map[models.OutboxEventType]ProcessorFunc),
		pollInterval:  pollInterval,
		batchSize:     batchSize,
		stopCh:        make(chan struct{}),
	}
}

// RegisterProcessor registers a processor for a specific event type
func (w *Worker) RegisterProcessor(eventType models.OutboxEventType, processor ProcessorFunc) {
	w.processors[eventType] = processor
}

// Start starts the worker
func (w *Worker) Start(ctx context.Context) {
	isAlreadyRunning := w.running
	if isAlreadyRunning {
		log.Info("Outbox worker is already running")
		return
	}

	w.running = true
	log.Info("Starting outbox worker...")

	ticker := time.NewTicker(w.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Info("Outbox worker stopped by context")
			w.running = false
			return
		case <-w.stopCh:
			log.Info("Outbox worker stopped")
			w.running = false
			return
		case <-ticker.C:
			w.processBatch(ctx)
		}
	}
}

// Stop stops the worker
func (w *Worker) Stop() {
	close(w.stopCh)
}

// processBatch processes a batch of pending messages
func (w *Worker) processBatch(ctx context.Context) {
	messages, err := w.outboxService.GetPendingMessages(w.batchSize)
	if err != nil {
		log.Error(err, "Failed to fetch pending outbox messages")
		return
	}

	noMessages := len(messages) == 0
	if noMessages {
		return
	}

	log.Info(fmt.Sprintf("Processing %d outbox messages", len(messages)))

	for _, message := range messages {
		w.processMessage(ctx, message)
	}
}

// processMessage processes a single message
func (w *Worker) processMessage(ctx context.Context, message models.Outbox) {
	// Mark as processing
	if err := w.outboxService.MarkAsProcessing(message.ID); err != nil {
		log.Error(err, fmt.Sprintf("Failed to mark outbox message %s as processing", message.ID))
		return
	}

	// Get processor for this event type
	processor, exists := w.processors[message.EventType]
	if !exists {
		errMsg := fmt.Sprintf("No processor registered for event type: %s", message.EventType)
		log.Info(errMsg)
		_ = w.outboxService.MarkAsFailed(message.ID, errMsg)
		return
	}

	// Process the message
	if err := processor(ctx, message.AggregateID, json.RawMessage(message.Payload)); err != nil {
		errMsg := fmt.Sprintf("Processor failed: %v", err)
		log.Error(err, fmt.Sprintf("Failed to process outbox message %s", message.ID))
		_ = w.outboxService.MarkAsFailed(message.ID, errMsg)
		return
	}

	// Mark as completed
	if err := w.outboxService.MarkAsCompleted(message.ID); err != nil {
		log.Error(err, fmt.Sprintf("Failed to mark outbox message %s as completed", message.ID))
		return
	}

	log.Info(fmt.Sprintf("Successfully processed outbox message %s (event: %s, aggregate: %s)",
		message.ID, message.EventType, message.AggregateID))
}
