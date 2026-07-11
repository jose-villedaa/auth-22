package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/jose-villedaa/auth-22/internal/domain/shared"
)

// ErrInvalidBody is a transport-level error: the request body could not be
// decoded. It lives here (not in domain) because it describes a wire-format
// failure, not a business rule.
var ErrInvalidBody = errors.New("invalid request body")

// ErrorBody is the wire shape of an error response.
type ErrorBody struct {
	Code      string              `json:"code"`
	Message   string              `json:"message"`
	Fields    []shared.FieldError `json:"fields,omitempty"`
	RequestID string              `json:"request_id,omitempty"`
}

// ErrorResponse is the wire shape of every non-2xx JSON response body.
type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

// WriteJSON writes v as a JSON response body with the given status. It is
// exported so per-entity handler subpackages (e.g. ./user) can write their
// success responses without duplicating this plumbing.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// DecodeJSON decodes the request body into dst. Failures wrap ErrInvalidBody
// so WriteError maps them to 400.
func DecodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidBody, err)
	}
	return nil
}
