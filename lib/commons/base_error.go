package commons

import "github.com/pkg/errors"

var (
	ErrInvalidEnv      = errors.New("invalid environment variable")
	ErrValidationError = errors.New("validation error")
	ErrForbidden       = errors.New("forbidden")
)
