package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"time"

	"github.com/franszhafran/lkc-back-end/lib/models"
)

// LLMServiceClient handles communication with the external LLM service
type LLMServiceClient struct {
	baseURL string
	apiKey  string
	client  *http.Client
}

// NewLLMServiceClient creates a new LLM service client
func NewLLMServiceClient(baseURL, apiKey string) *LLMServiceClient {
	return &LLMServiceClient{
		baseURL: baseURL,
		apiKey:  apiKey,
		client: &http.Client{
			Timeout: 10 * time.Minute, // 10 minute timeout for LLM processing
		},
	}
}

// ProcessDocumentRequest represents the request to process a document
type ProcessDocumentRequest struct {
	FileData     []byte
	Filename     string
	DocumentID   string
	UserID       string
	IsPublic     bool
}

// ProcessDocument sends a document to the LLM service for extraction and embedding
// API Spec: POST /embed/extract with multipart/form-data
func (c *LLMServiceClient) ProcessDocument(ctx context.Context, req ProcessDocumentRequest) error {
	// Create multipart form data
	var requestBody bytes.Buffer
	writer := multipart.NewWriter(&requestBody)

	// Add file field
	filePart, err := writer.CreateFormFile("file", req.Filename)
	if err != nil {
		return fmt.Errorf("failed to create form file: %w", err)
	}

	if _, err := filePart.Write(req.FileData); err != nil {
		return fmt.Errorf("failed to write file data: %w", err)
	}

	// Add user_id field
	if err := writer.WriteField("user_id", req.UserID); err != nil {
		return fmt.Errorf("failed to write user_id field: %w", err)
	}

	// Add document_id field
	if err := writer.WriteField("document_id", req.DocumentID); err != nil {
		return fmt.Errorf("failed to write document_id field: %w", err)
	}

	// Add is_public field
	isPublic := "false"
	if req.IsPublic {
		isPublic = "true"
	}
	if err := writer.WriteField("is_public", isPublic); err != nil {
		return fmt.Errorf("failed to write is_public field: %w", err)
	}

	// Close the writer to finalize the multipart form
	if err := writer.Close(); err != nil {
		return fmt.Errorf("failed to close multipart writer: %w", err)
	}

	// Create HTTP request
	endpoint := c.baseURL + "/embed/extract"
	httpReq, err := http.NewRequestWithContext(ctx, "POST", endpoint, &requestBody)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	httpReq.Header.Set("Content-Type", writer.FormDataContentType())

	// Execute request
	resp, err := c.client.Do(httpReq)
	if err != nil {
		return fmt.Errorf("failed to call LLM service: %w", err)
	}
	defer resp.Body.Close()

	// Check response status
	isNotSuccessful := resp.StatusCode < 200 || resp.StatusCode >= 300
	if isNotSuccessful {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("LLM service returned error (status %d): %s", resp.StatusCode, string(body))
	}

	// Read response
	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("failed to decode LLM service response: %w", err)
	}

	return nil
}

// ProcessDocumentFromModel is a convenience method that accepts a models.Document
// and prepares the request automatically
func (c *LLMServiceClient) ProcessDocumentFromModel(ctx context.Context, document *models.Document, fileData []byte) error {
	userID := "public"
	if document.CreatedBy != nil {
		userID = document.CreatedBy.String()
	}

	return c.ProcessDocument(ctx, ProcessDocumentRequest{
		FileData:   fileData,
		Filename:   document.Filename,
		DocumentID: document.ID.String(),
		UserID:     userID,
		IsPublic:   document.IsPublic,
	})
}
