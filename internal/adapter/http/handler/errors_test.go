package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	domainsession "github.com/jose-villedaa/auth-22/internal/domain/session"
	"github.com/jose-villedaa/auth-22/internal/domain/shared"
	domainuser "github.com/jose-villedaa/auth-22/internal/domain/user"
)

func TestMapError(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{"user not found", domainuser.ErrNotFound, http.StatusNotFound, "USER_NOT_FOUND"},
		{"email taken", domainuser.ErrEmailTaken, http.StatusConflict, "EMAIL_ALREADY_EXISTS"},
		{"invalid credentials", domainuser.ErrInvalidCredentials, http.StatusUnauthorized, "INVALID_CREDENTIALS"},
		{"session not found", domainsession.ErrNotFound, http.StatusUnauthorized, "SESSION_NOT_FOUND"},
		{"session expired", domainsession.ErrExpired, http.StatusUnauthorized, "SESSION_EXPIRED"},
		{"session revoked", domainsession.ErrRevoked, http.StatusUnauthorized, "SESSION_REVOKED"},
		{"domain timeout", shared.ErrTimeout, http.StatusGatewayTimeout, "REQUEST_TIMEOUT"},
		{"deadline exceeded", context.DeadlineExceeded, http.StatusGatewayTimeout, "REQUEST_TIMEOUT"},
		{"invalid body", ErrInvalidBody, http.StatusBadRequest, "INVALID_BODY"},
		{"wrapped chain", fmt.Errorf("get user by id: %w", domainuser.ErrNotFound), http.StatusNotFound, "USER_NOT_FOUND"},
		{"unmapped error", errors.New("boom"), http.StatusInternalServerError, genericCode},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, code, _ := mapError(tt.err)
			if status != tt.wantStatus || code != tt.wantCode {
				t.Errorf("mapError(%v) = (%d, %q), want (%d, %q)", tt.err, status, code, tt.wantStatus, tt.wantCode)
			}
		})
	}
}

func TestWriteError_UnmappedErrorNeverLeaksMessage(t *testing.T) {
	secret := `pq: duplicate key value violates unique constraint "users_email_key"`
	err := errors.New(secret)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	WriteError(rec, req, err)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if strings.Contains(rec.Body.String(), secret) {
		t.Fatalf("response body leaked internal error text: %s", rec.Body.String())
	}

	var got ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if got.Error.Code != genericCode || got.Error.Message != genericMessage {
		t.Errorf("got %+v, want code=%q message=%q", got.Error, genericCode, genericMessage)
	}
}

func TestWriteError_ValidationError(t *testing.T) {
	ve := shared.NewValidationError(shared.FieldError{Field: "email", Message: "is required"})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/", nil)

	WriteError(rec, req, ve)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}

	var got ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if got.Error.Code != "VALIDATION_ERROR" || len(got.Error.Fields) != 1 || got.Error.Fields[0].Field != "email" {
		t.Errorf("got %+v, want VALIDATION_ERROR with email field", got.Error)
	}
}
