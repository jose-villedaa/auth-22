package shared

import (
	"errors"
	"strings"
)

// Shared cross-aggregate domain errors and validation types.
var (
	ErrTimeout = errors.New("request timed out")
)

// FieldError describes a single invalid request field.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationError carries one or more field-level validation failures.
type ValidationError struct {
	Fields []FieldError
}

// NewValidationError returns nil if no fields are given, so callers can do
// `return shared.NewValidationError(fields...)` without a separate nil check
// and never store a non-nil *ValidationError with an empty Fields slice in
// an error interface (which would compare != nil).
func NewValidationError(fields ...FieldError) *ValidationError {
	if len(fields) == 0 {
		return nil
	}
	return &ValidationError{Fields: fields}
}

func (e *ValidationError) AddField(field, message string) {
	e.Fields = append(e.Fields, FieldError{Field: field, Message: message})
}

func (e *ValidationError) Error() string {
	parts := make([]string, len(e.Fields))
	for i, f := range e.Fields {
		parts[i] = f.Field + ": " + f.Message
	}
	return "validation failed: " + strings.Join(parts, "; ")
}
