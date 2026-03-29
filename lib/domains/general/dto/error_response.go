package dto

// ErrorInfo contains error details
type ErrorInfo struct {
	Code        int    `json:"code"`
	Description string `json:"description"`
}

// ErrorDetail contains individual validation error details
type ErrorDetail struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// BaseErrorResponse is the base error response structure
type BaseErrorResponse struct {
	Success       bool           `json:"success"`
	Status        int            `json:"status"`
	Message       string         `json:"message"`
	Error         ErrorInfo      `json:"error"`
	ErrorDetails  []ErrorDetail  `json:"error_details,omitempty"`
}
