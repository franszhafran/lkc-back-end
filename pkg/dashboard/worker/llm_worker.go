package worker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/franszhafran/lkc-back-end/lib/log"
	"github.com/franszhafran/lkc-back-end/lib/models"
	"github.com/franszhafran/lkc-back-end/pkg/dashboard/api/chats/repository"
)

type LLMWorker struct {
	taskRepo          repository.LLMTaskRepository
	aiServiceURL      string
	aiServiceKey      string
	aiPollInterval    time.Duration // How often to poll AI service for task status
	aiPollTimeout     time.Duration // Max time to wait for AI service task completion
	workerPollInterval time.Duration // How often to poll our DB for pending tasks
	batchSize         int
	stopChan          chan struct{}
}

func NewLLMWorker(
	taskRepo repository.LLMTaskRepository,
	aiServiceURL string,
	aiServiceKey string,
	aiPollInterval time.Duration,
	aiPollTimeout time.Duration,
	workerPollInterval time.Duration,
	batchSize int,
) *LLMWorker {
	return &LLMWorker{
		taskRepo:          taskRepo,
		aiServiceURL:      aiServiceURL,
		aiServiceKey:      aiServiceKey,
		aiPollInterval:    aiPollInterval,
		aiPollTimeout:     aiPollTimeout,
		workerPollInterval: workerPollInterval,
		batchSize:         batchSize,
		stopChan:          make(chan struct{}),
	}
}

// Start begins polling for pending LLM tasks
func (w *LLMWorker) Start(ctx context.Context) {
	log.Info("LLM Worker started")
	ticker := time.NewTicker(w.workerPollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Info("LLM Worker stopped")
			return
		case <-w.stopChan:
			log.Info("LLM Worker stopped")
			return
		case <-ticker.C:
			w.processBatch(ctx)
		}
	}
}

// Stop gracefully stops the worker
func (w *LLMWorker) Stop() {
	close(w.stopChan)
}

// processBatch processes a batch of pending tasks
func (w *LLMWorker) processBatch(ctx context.Context) {
	tasks, err := w.taskRepo.GetPendingTasks(w.batchSize)
	if err != nil {
		log.Error(err, "Failed to get pending LLM tasks")
		return
	}

	if len(tasks) == 0 {
		return
	}

	log.Info(fmt.Sprintf("Processing %d LLM tasks", len(tasks)))

	for _, task := range tasks {
		if err := w.processTask(ctx, &task); err != nil {
			log.Error(err, fmt.Sprintf("Failed to process task %s", task.ID))
		}
	}
}

// processTask processes a single LLM task
func (w *LLMWorker) processTask(ctx context.Context, task *models.LLMChatTask) error {
	startTime := time.Now()

	// Update status to processing
	if err := w.taskRepo.UpdateStatus(task.ID, "processing"); err != nil {
		return fmt.Errorf("failed to update task status: %w", err)
	}

	log.Info(fmt.Sprintf("Processing LLM task: %s", task.ID))

	// Call AI service
	result, err := w.callAIService(ctx, task)
	if err != nil {
		// Update task with error
		errorMsg := err.Error()
		if updateErr := w.taskRepo.UpdateError(task.ID, errorMsg); updateErr != nil {
			log.Error(updateErr, "Failed to update task error")
		}
		return err
	}

	// Calculate processing time
	processingTime := time.Since(startTime).Seconds()
	result.Metadata.ProcessingTime = processingTime

	// Update task with result
	if err := w.taskRepo.UpdateResult(task.ID, result); err != nil {
		return fmt.Errorf("failed to update task result: %w", err)
	}

	log.Info(fmt.Sprintf("Successfully processed LLM task: %s (%.2fs)", task.ID, processingTime))
	return nil
}

// callAIService calls the external AI service for LLM chat using async polling pattern
func (w *LLMWorker) callAIService(ctx context.Context, task *models.LLMChatTask) (*models.LLMTaskResult, error) {
	// Step 1: Submit task to AI service and get remote task ID
	remoteTaskID, err := w.submitTaskToAI(ctx, task)
	if err != nil {
		return nil, fmt.Errorf("failed to submit task to AI service: %w", err)
	}

	log.Info(fmt.Sprintf("Submitted task to AI service, remote task ID: %s", remoteTaskID))

	// Step 2: Poll AI service for result
	result, err := w.pollAITaskStatus(ctx, remoteTaskID)
	if err != nil {
		return nil, fmt.Errorf("failed to poll AI service task status: %w", err)
	}

	return result, nil
}

// submitTaskToAI submits a task to the AI service and returns the remote task ID
func (w *LLMWorker) submitTaskToAI(ctx context.Context, task *models.LLMChatTask) (string, error) {
	// Prepare request payload
	payload := map[string]interface{}{
		"query": task.Query,
	}

	// Add private document IDs if present
	if task.PrivateDocumentIDs != nil && len(task.PrivateDocumentIDs) > 0 {
		payload["private_document_ids"] = task.PrivateDocumentIDs
	}

	// Add public document IDs if present
	if task.PublicDocumentIDs != nil && len(task.PublicDocumentIDs) > 0 {
		payload["public_document_ids"] = task.PublicDocumentIDs
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request to AI service
	aiServiceEndpoint := w.aiServiceURL + "/llm/chat"
	req, err := http.NewRequestWithContext(ctx, "POST", aiServiceEndpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if w.aiServiceKey != "" {
		req.Header.Set("Authorization", "Bearer "+w.aiServiceKey)
	}

	// Execute request
	client := &http.Client{
		Timeout: 30 * time.Second, // Short timeout for task submission
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to call AI service: %w", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("AI service returned error (status %d): %s", resp.StatusCode, string(body))
	}

	// Parse response to get task_id
	var submitResponse AISubmitResponse
	if err := json.NewDecoder(resp.Body).Decode(&submitResponse); err != nil {
		return "", fmt.Errorf("failed to decode AI service response: %w", err)
	}

	if !submitResponse.Success {
		return "", fmt.Errorf("AI service returned failure: %s", submitResponse.Message)
	}

	// Extract task_id from data map
	taskID, ok := submitResponse.Data["task_id"].(string)
	if !ok {
		return "", fmt.Errorf("AI service response missing task_id")
	}

	return taskID, nil
}

// pollAITaskStatus polls the AI service for task completion
func (w *LLMWorker) pollAITaskStatus(ctx context.Context, remoteTaskID string) (*models.LLMTaskResult, error) {
	deadline := time.Now().Add(w.aiPollTimeout)

	for {
		// Check if we've exceeded the timeout
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("timeout waiting for AI service task (exceeded %v)", w.aiPollTimeout)
		}

		// Check if context is cancelled
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("context cancelled while polling AI service")
		default:
		}

		// Get task status from AI service
		statusData, err := w.getAITaskStatus(ctx, remoteTaskID)
		if err != nil {
			return nil, err
		}

		// Handle based on status
		switch statusData.Status {
		case "completed":
			if statusData.Result == nil {
				return nil, fmt.Errorf("AI service task completed but result is nil")
			}
			return w.convertAIResponse(statusData.Result), nil

		case "error":
			return nil, fmt.Errorf("AI service task failed: %s", statusData.Error)

		case "pending", "processing":
			// Task still processing, wait and poll again
			log.Info(fmt.Sprintf("AI service task %s status: %s, polling again in %v", remoteTaskID, statusData.Status, w.aiPollInterval))
			time.Sleep(w.aiPollInterval)
			continue

		default:
			return nil, fmt.Errorf("unknown AI service task status: %s", statusData.Status)
		}
	}
}

// getAITaskStatus retrieves the current status of a task from the AI service
func (w *LLMWorker) getAITaskStatus(ctx context.Context, remoteTaskID string) (*AIStatusData, error) {
	// Create HTTP request
	aiServiceEndpoint := fmt.Sprintf("%s/llm/chat/status/%s", w.aiServiceURL, remoteTaskID)
	req, err := http.NewRequestWithContext(ctx, "GET", aiServiceEndpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if w.aiServiceKey != "" {
		req.Header.Set("Authorization", "Bearer "+w.aiServiceKey)
	}

	// Execute request
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call AI service: %w", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("AI service returned error (status %d): %s", resp.StatusCode, string(body))
	}

	// Parse response
	var statusResponse AIStatusResponse
	if err := json.NewDecoder(resp.Body).Decode(&statusResponse); err != nil {
		return nil, fmt.Errorf("failed to decode AI service response: %w", err)
	}

	if !statusResponse.Success {
		return nil, fmt.Errorf("AI service returned failure: %s", statusResponse.Message)
	}

	return &statusResponse.Data, nil
}

// AISubmitResponse matches POST /llm/chat response
type AISubmitResponse struct {
	Success bool                   `json:"success"`
	Data    map[string]interface{} `json:"data"`
	Message string                 `json:"message,omitempty"`
}

// AIStatusResponse matches GET /llm/chat/status/:task_id response
type AIStatusResponse struct {
	Success bool         `json:"success"`
	Data    AIStatusData `json:"data"`
	Message string       `json:"message,omitempty"`
}

// AIStatusData contains the status and optional result/error
type AIStatusData struct {
	Status string              `json:"status"`
	Result *AIServiceResponse  `json:"result,omitempty"`
	Error  string              `json:"error,omitempty"`
}

// AIServiceResponse matches the expected response from the Python AI service
type AIServiceResponse struct {
	Answer     string              `json:"answer"`
	Sources    []AIServiceSource   `json:"sources"`
	WebSources []AIServiceWebSource `json:"web_sources"`
	Metadata   AIServiceMetadata   `json:"metadata"`
}

type AIServiceSource struct {
	DocumentName string  `json:"document_name"`
	Score        float64 `json:"score"`
	Content      string  `json:"content"`
}

type AIServiceWebSource struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

type AIServiceMetadata struct {
	NumInternalResults int     `json:"num_internal_results"`
	NumWebResults      int     `json:"num_web_results"`
	WebSearchTriggered bool    `json:"web_search_triggered"`
	HydeAnswer         string  `json:"hyde_answer"`
}

// convertAIResponse converts AI service response to our model
func (w *LLMWorker) convertAIResponse(aiResp *AIServiceResponse) *models.LLMTaskResult {
	sources := make([]models.LLMSource, len(aiResp.Sources))
	for i, src := range aiResp.Sources {
		sources[i] = models.LLMSource{
			DocumentName: src.DocumentName,
			Score:        src.Score,
			Content:      src.Content,
		}
	}

	webSources := make([]models.LLMWebSource, len(aiResp.WebSources))
	for i, src := range aiResp.WebSources {
		webSources[i] = models.LLMWebSource{
			Title: src.Title,
			URL:   src.URL,
		}
	}

	return &models.LLMTaskResult{
		Answer:     aiResp.Answer,
		Sources:    sources,
		WebSources: webSources,
		Metadata: models.LLMMetadata{
			NumInternalResults: aiResp.Metadata.NumInternalResults,
			NumWebResults:      aiResp.Metadata.NumWebResults,
			WebSearchTriggered: aiResp.Metadata.WebSearchTriggered,
			HydeAnswer:         aiResp.Metadata.HydeAnswer,
			ProcessingTime:     0, // Will be set by processTask
		},
	}
}
