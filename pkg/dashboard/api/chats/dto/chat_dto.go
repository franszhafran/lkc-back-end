package dto

import (
	"time"

	"github.com/google/uuid"
)

type ChatResponse struct {
	ID          uuid.UUID   `json:"id"`
	Title       string      `json:"title"`
	UserID      uuid.UUID   `json:"user_id"`
	DocumentIDs []uuid.UUID `json:"document_ids,omitempty"`
	Model       string      `json:"model"`
	Settings    any         `json:"settings"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

type CreateChatRequest struct {
	Title       string                 `json:"title" validate:"required,min=1,max=500"`
	DocumentIDs []uuid.UUID            `json:"document_ids"`
	Model       string                 `json:"model"`
	Settings    map[string]interface{} `json:"settings"`
}

type MessageResponse struct {
	ID        uuid.UUID `json:"id"`
	ChatID    uuid.UUID `json:"chat_id"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	Metadata  any       `json:"metadata"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateMessageRequest struct {
	Content  string                 `json:"content" validate:"required,min=1"`
	Role     string                 `json:"role" validate:"required,oneof=user assistant"`
	Metadata map[string]interface{} `json:"metadata"`
}

type ListChatsQuery struct {
	Page   int    `query:"page" validate:"omitempty,min=1"`
	Limit  int    `query:"limit" validate:"omitempty,min=1,max=100"`
	UserID string `query:"user_id"`
	Search string `query:"search"`
}

type ListMessagesQuery struct {
	Page  int    `query:"page" validate:"omitempty,min=1"`
	Limit int    `query:"limit" validate:"omitempty,min=1,max=100"`
	After string `query:"after"`
}

type ListChatsResponse struct {
	Data       []ChatResponse     `json:"data"`
	Pagination PaginationResponse `json:"pagination"`
}

type ListMessagesResponse struct {
	Data       []MessageResponse  `json:"data"`
	Pagination PaginationResponse `json:"pagination"`
}

type PaginationResponse struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

// LLM Chat API DTOs (complies with test_chat/chat_client.py)

type LLMChatRequest struct {
	Query              string      `json:"query" validate:"required,min=1"`
	PrivateDocumentIDs []uuid.UUID `json:"private_document_ids,omitempty"`
	PublicDocumentIDs  []string    `json:"public_document_ids,omitempty"` // Can be ["*"] for all or specific UUIDs
}

type LLMChatResponse struct {
	Success bool                   `json:"success"`
	Data    map[string]interface{} `json:"data"`
	Message string                 `json:"message,omitempty"`
}

type LLMChatTaskResponse struct {
	TaskID string `json:"task_id"`
}

type LLMStatusResponse struct {
	Success bool                   `json:"success"`
	Data    map[string]interface{} `json:"data"`
	Message string                 `json:"message,omitempty"`
}

type LLMStatusData struct {
	Status string         `json:"status"` // pending, processing, completed, error
	Result *LLMResult     `json:"result,omitempty"`
	Error  string         `json:"error,omitempty"`
}

type LLMResult struct {
	Answer     string          `json:"answer"`
	Sources    []LLMSource     `json:"sources"`
	WebSources []LLMWebSource  `json:"web_sources"`
	Metadata   LLMMetadata     `json:"metadata"`
}

type LLMSource struct {
	DocumentName string  `json:"document_name"`
	Score        float64 `json:"score"`
	Content      string  `json:"content"`
}

type LLMWebSource struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

type LLMMetadata struct {
	NumInternalResults int     `json:"num_internal_results"`
	NumWebResults      int     `json:"num_web_results"`
	WebSearchTriggered bool    `json:"web_search_triggered"`
	ProcessingTime     float64 `json:"processing_time"`
	HydeAnswer         string  `json:"hyde_answer,omitempty"`
}

// New Chat API DTOs (complies with chat_flow_and_endpoints.md)

// SendMessageRequest - POST /api/chat/message
type SendMessageRequest struct {
	SessionID          *uuid.UUID  `json:"session_id,omitempty"` // Optional: if not provided, creates new session
	Query              string      `json:"query" validate:"required,min=1"`
	PrivateDocumentIDs []uuid.UUID `json:"private_document_ids,omitempty"`
	PublicDocumentIDs  []string    `json:"public_document_ids,omitempty"` // Can be ["*"] for all
}

// SendMessageResponse - Response for POST /api/chat/message
type SendMessageResponse struct {
	SessionID uuid.UUID `json:"session_id"` // Existing or newly created session
	TaskID    uuid.UUID `json:"task_id"`    // Task ID for polling result
}

// ChatResultResponse - GET /api/chat/result?task_id=xxx
type ChatResultResponse struct {
	Status  string `json:"status"`  // processing, completed
	Content string `json:"content"` // Partial or final assistant response
}

// ChatHistoryMessage - Message in chat history
type ChatHistoryMessage struct {
	Role      string    `json:"role"`       // user, assistant
	Content   string    `json:"content"`    // Message content
	CreatedAt time.Time `json:"created_at"` // Timestamp
}

// ChatHistoryResponse - GET /api/chat/session/{session_id}
type ChatHistoryResponse struct {
	SessionID uuid.UUID            `json:"session_id"`
	Messages  []ChatHistoryMessage `json:"messages"`
}

// ChatSessionSummary - Summary for list endpoint
type ChatSessionSummary struct {
	SessionID   uuid.UUID `json:"session_id"`
	Title       string    `json:"title"`
	LastMessage string    `json:"last_message,omitempty"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ListSessionsResponse - GET /api/chat/sessions
type ListSessionsResponse []ChatSessionSummary

// UpdateSessionTitleRequest - PATCH /api/chat/session/{session_id}
type UpdateSessionTitleRequest struct {
	Title string `json:"title" validate:"required,min=1,max=200"`
}
