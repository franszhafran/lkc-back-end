package dto

type RequestValidation struct {
	FieldName      string              `json:"field_name"`
	Type           string              `json:"type"`
	Required       bool                `json:"required"`
	MinLength      *int                `json:"min_length"`
	MaxLength      *int                `json:"max_length"`
	AllowBackDate  *bool               `json:"allow_backdate"`
	MaxBackDateDay *int                `json:"max_backdate_day"`
	Children       []RequestValidation `json:"children,omitempty"`
	Child          *RequestValidation  `json:"child,omitempty"`
	MinRangeValue  *int                `json:"min_range_value"`
	MaxRangeValue  *int                `json:"max_range_value"`
}
