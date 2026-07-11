package shared

import (
	"errors"
	"fmt"
	"testing"
)

func TestNewValidationError(t *testing.T) {
	if got := NewValidationError(); got != nil {
		t.Fatalf("NewValidationError() with no fields = %v, want nil", got)
	}
}

func TestValidationError_Error(t *testing.T) {
	tests := []struct {
		name   string
		fields []FieldError
		want   string
	}{
		{
			name:   "single field",
			fields: []FieldError{{Field: "email", Message: "is required"}},
			want:   "validation failed: email: is required",
		},
		{
			name: "multiple fields",
			fields: []FieldError{
				{Field: "email", Message: "is required"},
				{Field: "password", Message: "too short"},
			},
			want: "validation failed: email: is required; password: too short",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ve := NewValidationError(tt.fields...)
			if ve == nil {
				t.Fatal("NewValidationError() = nil, want non-nil")
			}
			if got := ve.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestValidationError_AddField(t *testing.T) {
	ve := &ValidationError{}
	ve.AddField("email", "is required")
	ve.AddField("password", "too short")

	want := "validation failed: email: is required; password: too short"
	if got := ve.Error(); got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestValidationError_ErrorsAsThroughWrappedChain(t *testing.T) {
	ve := NewValidationError(FieldError{Field: "email", Message: "is required"})
	wrapped := fmt.Errorf("register user: %w", error(ve))

	var target *ValidationError
	if !errors.As(wrapped, &target) {
		t.Fatal("errors.As() = false, want true")
	}
	if len(target.Fields) != 1 || target.Fields[0].Field != "email" {
		t.Errorf("unwrapped ValidationError = %+v, want Fields[0].Field = email", target)
	}
}

// returnsEmptyValidationErrorAsError mirrors the real footgun shape: a
// function whose return type is the error interface, handing back an
// empty (no-fields) *ValidationError instead of a literal nil.
func returnsEmptyValidationErrorAsError() error {
	ve := &ValidationError{} // no fields added
	return ve
}

// TestNilTypedPointerFootgun documents why usecase validation code must
// explicitly check len(ve.Fields) == 0 before returning ve as an error,
// instead of relying on ve itself being nil: a nil *ValidationError boxed
// into an error interface is a non-nil interface value.
func TestNilTypedPointerFootgun(t *testing.T) {
	if err := returnsEmptyValidationErrorAsError(); err == nil {
		t.Fatal("err == nil, want non-nil (documenting the footgun failed)")
	}
}
