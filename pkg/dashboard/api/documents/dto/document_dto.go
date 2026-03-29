package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/franszhafran/lkc-back-end/lib/models"
)

type DocumentResponse struct {
	ID               uuid.UUID             `json:"id"`
	Filename         string                `json:"filename"`
	OriginalFilename string                `json:"original_filename"`
	Size             int64                 `json:"size"`
	MimeType         string                `json:"mime_type"`
	CreatedBy        *uuid.UUID            `json:"created_by,omitempty"`
	IsPublic         bool                  `json:"is_public"`
	Status           models.DocumentStatus `json:"status"`
	ErrorMessage     *string               `json:"error_message,omitempty"`
	CreatedAt        time.Time             `json:"created_at"`
	UpdatedAt        time.Time             `json:"updated_at"`
}

type CreateDocumentRequest struct {
	// File is received as form data, not in JSON
	// The controller handles multipart/form-data parsing
}

type ListDocumentsQuery struct {
	Page      int    `query:"page" validate:"omitempty,min=1"`
	Limit     int    `query:"limit" validate:"omitempty,min=1,max=100"`
	Scope     string `query:"scope"`
	CreatedBy string `query:"created_by"`
	Status    string `query:"status"`
}

type ListDocumentsResponse struct {
	Data       []DocumentResponse `json:"data"`
	Pagination PaginationResponse `json:"pagination"`
}

type UpdateDocumentRequest struct {
	Title    *string `json:"title,omitempty"`
	IsPublic *bool   `json:"is_public,omitempty"`
}

type DocumentFileResponse struct {
	Filename string `json:"filename"`
	MimeType string `json:"mime_type"`
	Data     []byte `json:"data"`
}

type PaginationResponse struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}
