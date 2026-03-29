package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"mime/multipart"
	"time"

	"github.com/franszhafran/lkc-back-end/lib/commons"
	"github.com/franszhafran/lkc-back-end/lib/events"
	"github.com/franszhafran/lkc-back-end/lib/models"
	"github.com/franszhafran/lkc-back-end/lib/outbox"
	"github.com/franszhafran/lkc-back-end/lib/providers"
	"github.com/franszhafran/lkc-back-end/lib/storage"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/api/documents/dto"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/api/documents/repository"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/config"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DocumentService interface {
	CreateWithFile(file *multipart.FileHeader, userID uuid.UUID) (*dto.DocumentResponse, error)
	CreatePublicDocument(file *multipart.FileHeader) (*dto.DocumentResponse, error)
	GetByID(id uuid.UUID) (*dto.DocumentResponse, error)
	GetForUser(id uuid.UUID, userID uuid.UUID) (*dto.DocumentResponse, error)
	List(query *dto.ListDocumentsQuery) (*dto.ListDocumentsResponse, error)
	Delete(id uuid.UUID, userID uuid.UUID) error
	UpdateTitle(id uuid.UUID, userID uuid.UUID, title string) error
	SetPublicStatus(id uuid.UUID, userID uuid.UUID, isPublic bool) error
	Download(id uuid.UUID, userID uuid.UUID) (*dto.DocumentFileResponse, error)
	GetStatus(id uuid.UUID) (*dto.DocumentResponse, error)
	GetEventsSince(id uuid.UUID, since time.Time) ([]events.DocumentEvent, error)
	RemoveFromRecentList(userID, documentID uuid.UUID) error
}

type documentService struct {
	repo            repository.DocumentRepository
	db              *gorm.DB
	storageProvider storage.StorageProvider
	outboxService   *outbox.OutboxService
	eventPublisher  *events.DocumentEventPublisher
	llmClient       *providers.LLMServiceClient
 	recentRepo      repository.RecentDocumentRepository
}

func NewDocumentService(repo repository.DocumentRepository, recentRepo repository.RecentDocumentRepository, db *gorm.DB, storageProvider storage.StorageProvider, outboxService *outbox.OutboxService, eventPublisher *events.DocumentEventPublisher, llmClient *providers.LLMServiceClient) DocumentService {
 return &documentService{
 	repo:            repo,
 	recentRepo:      recentRepo,
 	db:              db,
 	storageProvider: storageProvider,
 	outboxService:   outboxService,
 	eventPublisher:  eventPublisher,
 	llmClient:       llmClient,
 }
}

func (s *documentService) RemoveFromRecentList(userID, documentID uuid.UUID) error {
 return s.recentRepo.Remove(userID, documentID)
}

func (s *documentService) CreateWithFile(file *multipart.FileHeader, userID uuid.UUID) (*dto.DocumentResponse, error) {
	// Upload file to storage
	storagePath, err := s.storageProvider.Upload(file)
	if err != nil {
		return nil, err
	}

	log.Println("user id:", userID, "uploaded file to storage path:", storagePath)

	var createdDocument *models.Document

	// Use transaction to ensure document + outbox message are created atomically
	err = s.db.Transaction(func(tx *gorm.DB) error {
		// Create document with file data merged into it
		document := &models.Document{
			Filename:         file.Filename,
			OriginalFilename: file.Filename,
			Size:             file.Size,
			MimeType:         file.Header.Get("Content-Type"),
			StoragePath:      storagePath,
			CreatedBy:        &userID,
			IsPublic:         false,
			Status:           models.DocumentStatusProcessing,
		}

		if err := tx.Create(document).Error; err != nil {
			return err
		}

		createdDocument = document

		// Create outbox message for async processing
		payload := map[string]interface{}{
			"document_id": document.ID,
			"action":      "process",
		}
		if err := s.outboxService.CreateInTransaction(tx, models.OutboxEventTypeDocumentProcessing, document.ID, payload); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return s.toResponse(createdDocument), nil
}

func (s *documentService) CreatePublicDocument(file *multipart.FileHeader) (*dto.DocumentResponse, error) {
	// Look up the admin user for public documents
	var adminUser models.User
	if err := s.db.Where("email = ?", "admin@dev.local").First(&adminUser).Error; err != nil {
		return nil, fmt.Errorf("failed to find admin user: %w", err)
	}

	// Read file binary directly without storage
	fileReader, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer fileReader.Close()

	fileData := make([]byte, file.Size)
	_, err = fileReader.Read(fileData)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	var createdDocument *models.Document

	// Use transaction to ensure database consistency
	err = s.db.Transaction(func(tx *gorm.DB) error {
		// Create document with file data (no storage path for public documents)
		document := &models.Document{
			Filename:         file.Filename,
			OriginalFilename: file.Filename,
			Size:             file.Size,
			MimeType:         file.Header.Get("Content-Type"),
			StoragePath:      "public-document", // Placeholder since storage is not used
			CreatedBy:        &adminUser.ID,
			IsPublic:         true,
			Status:           models.DocumentStatusProcessing,
		}

		if err := tx.Create(document).Error; err != nil {
			return err
		}

		createdDocument = document

		// Call LLM service directly (synchronous) with binary data
		ctx := context.Background()
		err = s.llmClient.ProcessDocumentFromModel(ctx, document, fileData)
		if err != nil {
			// Update status to failed
			errorMessage := err.Error()
			document.Status = models.DocumentStatusFailed
			document.ErrorMessage = &errorMessage

			if updateErr := tx.Save(document).Error; updateErr != nil {
				return updateErr
			}

			// Still return the document with failed status
			return nil
		}

		// Update status to ready on success
		document.Status = models.DocumentStatusReady
		document.ErrorMessage = nil

		if err := tx.Save(document).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return s.toResponse(createdDocument), nil
}

func (s *documentService) GetByID(id uuid.UUID) (*dto.DocumentResponse, error) {
	document, err := s.repo.GetByID(id)
	if err != nil {
		return nil, commons.NotFoundError
	}

	return s.toResponse(document), nil
}

func (s *documentService) GetForUser(id uuid.UUID, userID uuid.UUID) (*dto.DocumentResponse, error) {
	document, err := s.repo.GetByID(id)
	if err != nil {
		return nil, commons.NotFoundError
	}

		isOwner := document.CreatedBy != nil && *document.CreatedBy == userID
	       if !isOwner && !document.IsPublic {
		       return nil, commons.ForbiddenError
	       }

	return s.toResponse(document), nil
}

func (s *documentService) List(query *dto.ListDocumentsQuery) (*dto.ListDocumentsResponse, error) {
	shouldDefaultPage := query.Page == 0
	if shouldDefaultPage {
		query.Page = 1
	}

	shouldDefaultLimit := query.Limit == 0
	if shouldDefaultLimit {
		query.Limit = 20
	}

	var createdBy *uuid.UUID
	hasCreatedByFilter := query.CreatedBy != ""
	if hasCreatedByFilter {
		id, err := uuid.Parse(query.CreatedBy)
		if err == nil {
			createdBy = &id
		}
	}

	var isPublic *bool
	scope := query.Scope
	if scope == "lab" {
		v := true
		isPublic = &v
		createdBy = nil 
	}

	documents, total, err := s.repo.List(
		query.Page,
		query.Limit,
		createdBy,
		query.Status,
		isPublic,
	)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.DocumentResponse, len(documents))
	for i, doc := range documents {
		responses[i] = *s.toResponse(&doc)
	}

	totalPages := int(total) / query.Limit
	hasRemainder := int(total)%query.Limit != 0
	if hasRemainder {
		totalPages++
	}

	return &dto.ListDocumentsResponse{
		Data: responses,
		Pagination: dto.PaginationResponse{
			Page:       query.Page,
			Limit:      query.Limit,
			Total:      int(total),
			TotalPages: totalPages,
		},
	}, nil
}

func (s *documentService) Delete(id uuid.UUID, userID uuid.UUID) error {
	document, err := s.repo.GetByID(id)
	if err != nil {
		return commons.NotFoundError
	}

	// Check ownership - skip for public documents
	       isPrivateDocument := !document.IsPublic
	       if isPrivateDocument {
		       hasCreatedBy := document.CreatedBy != nil
		       if !hasCreatedBy {
			       return commons.ForbiddenError
		       }
			   isNotOwner := *document.CreatedBy != userID
		       if isNotOwner {
			       return commons.ForbiddenError
		       }
	       }

	return s.repo.Delete(id)
}

func (s *documentService) UpdateTitle(id uuid.UUID, userID uuid.UUID, title string) error {
	document, err := s.repo.GetByID(id)
	if err != nil {
		return commons.NotFoundError
	}

		isNotOwner := document.CreatedBy == nil || *document.CreatedBy != userID
	       if isNotOwner {
		       return commons.ForbiddenError
	       }

	return s.repo.UpdateTitle(id, title)
}

func (s *documentService) SetPublicStatus(id uuid.UUID, userID uuid.UUID, isPublic bool) error {
	document, err := s.repo.GetByID(id)
	if err != nil {
		return commons.NotFoundError
	}

		isNotOwner := document.CreatedBy == nil || *document.CreatedBy != userID
	       if isNotOwner {
		       return commons.ForbiddenError
	       }

	if err := s.repo.UpdatePublicStatus(id, isPublic); err != nil {
		return err
	}

	_ = s.toggleVDBPublic(context.Background(), id, isPublic)

	return nil
}

func (s *documentService) Download(id uuid.UUID, userID uuid.UUID) (*dto.DocumentFileResponse, error) {
	document, err := s.repo.GetByID(id)
	if err != nil {
		return nil, commons.NotFoundError
	}

		isOwner := document.CreatedBy != nil && *document.CreatedBy == userID
	       if !isOwner && !document.IsPublic {
		       return nil, commons.ForbiddenError
	       }

	data, err := s.storageProvider.Download(document.StoragePath)
	if err != nil {
		return nil, err
	}

	return &dto.DocumentFileResponse{
		Filename: document.Filename,
		MimeType: document.MimeType,
		Data:     data,
	}, nil
}

func (s *documentService) GetStatus(id uuid.UUID) (*dto.DocumentResponse, error) {
	document, err := s.repo.GetByID(id)
	if err != nil {
		return nil, commons.NotFoundError
	}

	return s.toResponse(document), nil
}

func (s *documentService) GetEventsSince(id uuid.UUID, since time.Time) ([]events.DocumentEvent, error) {
	// Verify document exists
	_, err := s.repo.GetByID(id)
	if err != nil {
		return nil, commons.NotFoundError
	}

	// Get events from Redis
	eventList, err := s.eventPublisher.GetEventsSince(context.Background(), id, since)
	if err != nil {
		return nil, err
	}

	return eventList, nil
}

func (s *documentService) toResponse(document *models.Document) *dto.DocumentResponse {
	return &dto.DocumentResponse{
		ID:               document.ID,
		Filename:         document.Filename,
		OriginalFilename: document.OriginalFilename,
		Size:             document.Size,
		MimeType:         document.MimeType,
		CreatedBy:        document.CreatedBy,
		IsPublic:         document.IsPublic,
		Status:           document.Status,
		ErrorMessage:     document.ErrorMessage,
		CreatedAt:        document.CreatedAt,
		UpdatedAt:        document.UpdatedAt,
	}
}

func (s *documentService) toggleVDBPublic(ctx context.Context, documentID uuid.UUID, isPublic bool) error {
	aiURL := config.AppConfig.AIServiceURL
	if aiURL == "" {
		return nil
	}

	payload := map[string]interface{}{
		"document_id": documentID.String(),
		"is_public":   isPublic,
	}
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	endpoint := aiURL + "/vdb/toggle-public"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if config.AppConfig.AIServiceKey != "" {
		req.Header.Set("Authorization", "Bearer "+config.AppConfig.AIServiceKey)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("AI service returned status %d for vdb/toggle-public", resp.StatusCode)
	}

	return nil
}
