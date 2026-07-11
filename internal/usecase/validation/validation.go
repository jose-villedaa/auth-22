// Package validation adapts github.com/go-playground/validator struct-tag
// validation to shared.ValidationError, so use case Input types declare
// their rules as tags instead of hand-rolled field-by-field checks.
package validation

import (
	"errors"
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"

	"github.com/jose-villedaa/auth-22/internal/domain/shared"
)

// validate caches struct metadata per type internally, so it must be built
// once and reused rather than constructed per call.
var validate = validator.New()

// Struct validates s against its `validate` struct tags and translates any
// failure into a *shared.ValidationError. Returns nil when s is valid.
func Struct(s any) error {
	err := validate.Struct(s)
	if err == nil {
		return nil
	}

	var fieldErrs validator.ValidationErrors
	if !errors.As(err, &fieldErrs) {
		return err
	}

	fields := make([]shared.FieldError, 0, len(fieldErrs))
	for _, fe := range fieldErrs {
		fields = append(fields, shared.FieldError{
			Field:   strings.ToLower(fe.Field()),
			Message: fieldMessage(fe),
		})
	}
	return shared.NewValidationError(fields...)
}

// fieldMessage maps a validator tag to the client-facing message the HTTP
// layer previously produced by hand, so switching to struct-tag validation
// doesn't change the wire-visible error text.
func fieldMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "is required"
	case "email":
		return "must be a valid email"
	case "min":
		return fmt.Sprintf("must be at least %s characters", fe.Param())
	case "uuid":
		return "must be a valid UUID"
	default:
		return "is invalid"
	}
}
