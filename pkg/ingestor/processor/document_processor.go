package processor

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/franszhafran/lkc-back-end/lib/log"
	"github.com/franszhafran/lkc-back-end/lib/models"
	"github.com/franszhafran/lkc-back-end/pkg/ingestor/ai"
	"gorm.io/gorm"
)

type DocumentProcessor struct {
	db       *gorm.DB
	aiClient *ai.Client
}

func NewDocumentProcessor(db *gorm.DB, aiClient *ai.Client) *DocumentProcessor {
	return &DocumentProcessor{
		db:       db,
		aiClient: aiClient,
	}
}

func (p *DocumentProcessor) Process(documentID uuid.UUID) error {
	// Fetch document from database
	var document models.Document
	if err := p.db.Where("id = ?", documentID).First(&document).Error; err != nil {
		return fmt.Errorf("failed to fetch document: %w", err)
	}

	log.Info(fmt.Sprintf("Processing document: %s", document.ID))

	// Update status to processing
	document.Status = models.DocumentStatusProcessing
	if err := p.db.Save(&document).Error; err != nil {
		log.Error(err, "Failed to update document status to processing")
	}

	// Prepare file information
	fileIDs := []uuid.UUID{document.ID}
	filePaths := []string{document.StoragePath}
	filename := document.Filename

	// Prepare metadata
	metadata := make(map[string]interface{})
	if document.Metadata != nil {
		if err := json.Unmarshal(document.Metadata, &metadata); err != nil {
			log.Error(err, "Failed to unmarshal document metadata")
		}
	}

	// Call AI service
	aiRequest := &ai.ProcessDocumentRequest{
		DocumentID: document.ID,
		Title:      filename,
		Content:    "",
		FileIDs:    fileIDs,
		FilePaths:  filePaths,
		Metadata:   metadata,
	}

	aiResponse, err := p.aiClient.ProcessDocument(aiRequest)
	if err != nil {
		// Update status to failed
		errorMsg := err.Error()
		document.Status = models.DocumentStatusFailed
		document.ErrorMessage = &errorMsg
		if saveErr := p.db.Save(&document).Error; saveErr != nil {
			log.Error(saveErr, "Failed to update document status to failed")
		}
		return fmt.Errorf("AI service processing failed: %w", err)
	}

	// Check AI service response
	if !aiResponse.Success {
		errorMsg := aiResponse.ErrorMessage
		noErrorMessage := errorMsg == ""
		if noErrorMessage {
			errorMsg = aiResponse.Message
		}
		document.Status = models.DocumentStatusFailed
		document.ErrorMessage = &errorMsg
		if saveErr := p.db.Save(&document).Error; saveErr != nil {
			log.Error(saveErr, "Failed to update document status to failed")
		}
		return fmt.Errorf("AI service returned failure: %s", errorMsg)
	}

	// Update status to ready
	document.Status = models.DocumentStatusReady
	document.ErrorMessage = nil
	if err := p.db.Save(&document).Error; err != nil {
		return fmt.Errorf("failed to update document status to ready: %w", err)
	}

	log.Info(fmt.Sprintf("Successfully processed document: %s", document.ID))
	return nil
}
