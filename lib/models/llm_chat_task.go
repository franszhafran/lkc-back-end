package models

import (
	"database/sql/driver"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// LLMChatTask represents an asynchronous LLM chat task
type LLMChatTask struct {
	ID                 uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ChatID             *uuid.UUID      `gorm:"type:uuid;index" json:"chat_id,omitempty"` // Optional: links task to chat session
	Query              string          `gorm:"type:text;not null" json:"query"`
	PrivateDocumentIDs JSONArray       `gorm:"type:jsonb" json:"private_document_ids"`
	PublicDocumentIDs  JSONStringArray `gorm:"type:jsonb" json:"public_document_ids"`
	Status             string          `gorm:"type:varchar(50);not null;default:'pending'" json:"status"` // pending, processing, completed, error
	Result             *LLMTaskResult  `gorm:"type:jsonb" json:"result,omitempty"`
	Error              *string         `gorm:"type:text" json:"error,omitempty"`
	CreatedAt          time.Time       `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt          time.Time       `gorm:"autoUpdateTime" json:"updated_at"`
	CompletedAt        *time.Time      `json:"completed_at,omitempty"`
	AssistantSaved     bool            `gorm:"default:false" json:"assistant_saved"` // Track if assistant message was saved to chat
}

// LLMTaskResult stores the result of an LLM chat task
type LLMTaskResult struct {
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

// Scan implements sql.Scanner for LLMTaskResult
func (r *LLMTaskResult) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, r)
}

// Value implements driver.Valuer for LLMTaskResult
func (r LLMTaskResult) Value() (driver.Value, error) {
	return json.Marshal(r)
}

// JSONArray handles []uuid.UUID serialization for GORM
type JSONArray []uuid.UUID

func (j *JSONArray) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, j)
}

func (j JSONArray) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// JSONStringArray handles []string serialization for GORM
type JSONStringArray []string

func (j *JSONStringArray) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, j)
}

func (j JSONStringArray) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// TableName specifies the table name for LLMChatTask
func (LLMChatTask) TableName() string {
	return "llm_chat_tasks"
}

// BeforeCreate hook to set default values
func (t *LLMChatTask) BeforeCreate(tx *gorm.DB) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	if t.Status == "" {
		t.Status = "pending"
	}
	return nil
}
