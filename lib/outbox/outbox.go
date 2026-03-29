package outbox

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/franszhafran/lkc-back-end/lib/models"
	"gorm.io/gorm"
)

// OutboxService handles transactional outbox pattern operations
type OutboxService struct {
	db *gorm.DB
}

func NewOutboxService(db *gorm.DB) *OutboxService {
	return &OutboxService{db: db}
}

// CreateInTransaction creates an outbox message within a transaction
// This should be called within the same transaction as the business operation
func (s *OutboxService) CreateInTransaction(tx *gorm.DB, eventType models.OutboxEventType, aggregateID uuid.UUID, payload interface{}) error {
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	outbox := &models.Outbox{
		EventType:   eventType,
		AggregateID: aggregateID,
		Payload:     payloadJSON,
		Status:      models.OutboxStatusPending,
		MaxRetries:  3,
	}

	return tx.Create(outbox).Error
}

// Create creates an outbox message (standalone, not in transaction)
func (s *OutboxService) Create(eventType models.OutboxEventType, aggregateID uuid.UUID, payload interface{}) error {
	return s.CreateInTransaction(s.db, eventType, aggregateID, payload)
}

// GetPendingMessages retrieves pending outbox messages for processing
func (s *OutboxService) GetPendingMessages(limit int) ([]models.Outbox, error) {
	var messages []models.Outbox
	err := s.db.Where("status = ?", models.OutboxStatusPending).
		Order("created_at ASC").
		Limit(limit).
		Find(&messages).Error
	return messages, err
}

// MarkAsProcessing marks a message as being processed
func (s *OutboxService) MarkAsProcessing(id uuid.UUID) error {
	return s.db.Model(&models.Outbox{}).
		Where("id = ? AND status = ?", id, models.OutboxStatusPending).
		Updates(map[string]interface{}{
			"status":     models.OutboxStatusProcessing,
			"updated_at": time.Now(),
		}).Error
}

// MarkAsCompleted marks a message as successfully processed
func (s *OutboxService) MarkAsCompleted(id uuid.UUID) error {
	now := time.Now()
	return s.db.Model(&models.Outbox{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":       models.OutboxStatusCompleted,
			"processed_at": now,
			"updated_at":   now,
		}).Error
}

// MarkAsFailed marks a message as failed and increments retry count
func (s *OutboxService) MarkAsFailed(id uuid.UUID, errorMessage string) error {
	var outbox models.Outbox
	if err := s.db.Where("id = ?", id).First(&outbox).Error; err != nil {
		return err
	}

	outbox.Retries++
	outbox.ErrorMessage = &errorMessage

	shouldRetry := outbox.Retries < outbox.MaxRetries
	if shouldRetry {
		outbox.Status = models.OutboxStatusPending
	} else {
		outbox.Status = models.OutboxStatusFailed
	}

	return s.db.Save(&outbox).Error
}

// CleanupOldMessages removes old completed messages (older than retention days)
func (s *OutboxService) CleanupOldMessages(retentionDays int) error {
	cutoff := time.Now().AddDate(0, 0, -retentionDays)
	return s.db.Where("status = ? AND processed_at < ?", models.OutboxStatusCompleted, cutoff).
		Delete(&models.Outbox{}).Error
}
