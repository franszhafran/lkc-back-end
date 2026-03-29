package worker

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/franszhafran/lkc-back-end/lib/events"
	"github.com/franszhafran/lkc-back-end/lib/log"
	"github.com/franszhafran/lkc-back-end/lib/models"
	"github.com/franszhafran/lkc-back-end/lib/providers"
	"github.com/franszhafran/lkc-back-end/lib/storage"
	"gorm.io/gorm"
)

type DocumentWorker struct {
	db              *gorm.DB
	eventPublisher  *events.DocumentEventPublisher
	storageProvider storage.StorageProvider
	llmClient       *providers.LLMServiceClient
}

func NewDocumentWorker(db *gorm.DB, eventPublisher *events.DocumentEventPublisher, storageProvider storage.StorageProvider, llmClient *providers.LLMServiceClient) *DocumentWorker {
	return &DocumentWorker{
		db:              db,
		eventPublisher:  eventPublisher,
		storageProvider: storageProvider,
		llmClient:       llmClient,
	}
}

// ProcessDocument processes a document from the queue
func (w *DocumentWorker) ProcessDocument(documentID uuid.UUID) error {
	ctx := context.Background()

	log.Info(fmt.Sprintf("Processing document: %s", documentID))

	// Get document from database
	var document models.Document
	if err := w.db.Where("id = ?", documentID).First(&document).Error; err != nil {
		return fmt.Errorf("failed to get document: %w", err)
	}

	// Publish processing started event
	if err := w.eventPublisher.PublishEvent(ctx, events.DocumentEvent{
		DocumentID: documentID,
		EventType:  events.EventTypeProcessingStarted,
		NewStatus:  models.DocumentStatusProcessing,
		Message:    "Document processing started",
	}); err != nil {
		log.Error(err, "Failed to publish processing started event")
	}

	// Download file from storage
	fileData, err := w.storageProvider.Download(document.StoragePath)
	if err != nil {
		// Update document status to failed
		errorMessage := fmt.Sprintf("failed to download file: %v", err)
		document.Status = models.DocumentStatusFailed
		document.ErrorMessage = &errorMessage

		if updateErr := w.db.Save(&document).Error; updateErr != nil {
			log.Error(updateErr, "Failed to update document status to failed")
		}

		// Publish failed event
		if publishErr := w.eventPublisher.PublishEvent(ctx, events.DocumentEvent{
			DocumentID: documentID,
			EventType:  events.EventTypeProcessingFailed,
			OldStatus:  models.DocumentStatusProcessing,
			NewStatus:  models.DocumentStatusFailed,
			Message:    fmt.Sprintf("Processing failed: %s", errorMessage),
		}); publishErr != nil {
			log.Error(publishErr, "Failed to publish processing failed event")
		}

		return fmt.Errorf("failed to download file from storage: %w", err)
	}

	// Call LLM service using shared client
	err = w.llmClient.ProcessDocumentFromModel(ctx, &document, fileData)
	if err != nil {
		// Update document status to failed
		errorMessage := err.Error()
		document.Status = models.DocumentStatusFailed
		document.ErrorMessage = &errorMessage

		if updateErr := w.db.Save(&document).Error; updateErr != nil {
			log.Error(updateErr, "Failed to update document status to failed")
		}

		// Publish failed event
		if publishErr := w.eventPublisher.PublishEvent(ctx, events.DocumentEvent{
			DocumentID: documentID,
			EventType:  events.EventTypeProcessingFailed,
			OldStatus:  models.DocumentStatusProcessing,
			NewStatus:  models.DocumentStatusFailed,
			Message:    fmt.Sprintf("Processing failed: %s", errorMessage),
		}); publishErr != nil {
			log.Error(publishErr, "Failed to publish processing failed event")
		}

		return err
	}

	// Update document status to ready
	oldStatus := document.Status
	document.Status = models.DocumentStatusReady
	document.ErrorMessage = nil

	if err := w.db.Save(&document).Error; err != nil {
		return fmt.Errorf("failed to update document status: %w", err)
	}

	// Publish success event
	if err := w.eventPublisher.PublishStatusChange(
		ctx,
		documentID,
		oldStatus,
		models.DocumentStatusReady,
		"Document processed successfully",
	); err != nil {
		log.Error(err, "Failed to publish success event")
	}

	log.Info(fmt.Sprintf("Successfully processed document: %s", documentID))
	return nil
}
