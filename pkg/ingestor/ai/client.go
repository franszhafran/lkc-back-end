package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/franszhafran/lkc-back-end/lib/log"
)

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

type ProcessDocumentRequest struct {
	DocumentID uuid.UUID              `json:"document_id"`
	Title      string                 `json:"title"`
	Content    string                 `json:"content"`
	FileIDs    []uuid.UUID            `json:"file_ids"`
	FilePaths  []string               `json:"file_paths"`
	Metadata   map[string]interface{} `json:"metadata"`
}

type ProcessDocumentResponse struct {
	Success      bool   `json:"success"`
	Message      string `json:"message"`
	ErrorMessage string `json:"error_message,omitempty"`
}

func NewClient(baseURL, apiKey string) *Client {
	return &Client{
		baseURL: baseURL,
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: 5 * time.Minute,
		},
	}
}

func (c *Client) ProcessDocument(req *ProcessDocumentRequest) (*ProcessDocumentResponse, error) {
	url := fmt.Sprintf("%s/process-document", c.baseURL)

	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	apiKeyProvided := c.apiKey != ""
	if apiKeyProvided {
		httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	log.Info(fmt.Sprintf("Calling AI service for document: %s", req.DocumentID))

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to call AI service: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	statusNotOK := resp.StatusCode < 200 || resp.StatusCode >= 300
	if statusNotOK {
		return nil, fmt.Errorf("AI service returned error: %d - %s", resp.StatusCode, string(body))
	}

	var result ProcessDocumentResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &result, nil
}

func (c *Client) HealthCheck() error {
	url := fmt.Sprintf("%s/health", c.baseURL)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return fmt.Errorf("failed to call health endpoint: %w", err)
	}
	defer resp.Body.Close()

	statusNotOK := resp.StatusCode != 200
	if statusNotOK {
		return fmt.Errorf("AI service health check failed: %d", resp.StatusCode)
	}

	return nil
}
