package handler

import (
	"context"
	"errors"
	"net/http"

	domainsession "github.com/jose-villedaa/auth-22/internal/domain/session"
	"github.com/jose-villedaa/auth-22/internal/domain/shared"
	domainuser "github.com/jose-villedaa/auth-22/internal/domain/user"
	"github.com/jose-villedaa/auth-22/internal/infrastructure/requestctx"
)

type errorMapping struct {
	sentinel error
	status   int
	code     string
	message  string
}

// errorMappings is the single source of truth translating domain (and
// transport-level) errors into a client-facing (status, code, message)
// triple. Anything not listed here falls back to a generic 500 in
// mapError, so the client never sees internal error text.
var errorMappings = []errorMapping{
	{domainuser.ErrNotFound, http.StatusNotFound, "USER_NOT_FOUND", "User not found."},
	{domainuser.ErrEmailTaken, http.StatusConflict, "EMAIL_ALREADY_EXISTS", "An account with this email already exists."},
	{domainuser.ErrInvalidCredentials, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid email or password."},
	{domainsession.ErrNotFound, http.StatusUnauthorized, "SESSION_NOT_FOUND", "Session not found."},
	{domainsession.ErrExpired, http.StatusUnauthorized, "SESSION_EXPIRED", "Your session has expired, please log in again."},
	{domainsession.ErrRevoked, http.StatusUnauthorized, "SESSION_REVOKED", "Your session has been revoked, please log in again."},
	{shared.ErrTimeout, http.StatusGatewayTimeout, "REQUEST_TIMEOUT", "The request took too long to complete."},
	{context.DeadlineExceeded, http.StatusGatewayTimeout, "REQUEST_TIMEOUT", "The request took too long to complete."},
	{ErrInvalidBody, http.StatusBadRequest, "INVALID_BODY", "The request body could not be parsed."},
}

const (
	genericCode    = "INTERNAL_ERROR"
	genericMessage = "Something went wrong. Please try again later."
)

// mapError walks errorMappings looking for a match via errors.Is, so wrapped
// chains (e.g. fmt.Errorf("%w: %w", user.ErrNotFound, pgx.ErrNoRows))
// still match on the domain sentinel. Anything unmatched maps to a fixed
// generic 500 — never the original error's message.
func mapError(err error) (status int, code, message string) {
	for _, m := range errorMappings {
		if errors.Is(err, m.sentinel) {
			return m.status, m.code, m.message
		}
	}
	return http.StatusInternalServerError, genericCode, genericMessage
}

// WriteError is the single place that turns any error returned by a Handler
// into a client response. Validation errors get their field details back;
// everything else goes through mapError. 500-class errors are logged here
// with full context — this is the only place in the stack that logs an
// error, so failures aren't logged once per layer as they propagate up.
func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	requestID := requestctx.RequestIDFromContext(r.Context())

	var ve *shared.ValidationError
	if errors.As(err, &ve) {
		WriteJSON(w, http.StatusBadRequest, ErrorResponse{Error: ErrorBody{
			Code:      "VALIDATION_ERROR",
			Message:   "Request validation failed.",
			Fields:    ve.Fields,
			RequestID: requestID,
		}})
		return
	}

	status, code, message := mapError(err)
	if status == http.StatusInternalServerError {
		requestctx.LoggerFromContext(r.Context()).Error("unhandled error",
			"error", err,
			"method", r.Method,
			"path", r.URL.Path,
			"request_id", requestID,
		)
	}
	WriteJSON(w, status, ErrorResponse{Error: ErrorBody{
		Code:      code,
		Message:   message,
		RequestID: requestID,
	}})
}

// WriteInternalError writes the generic 500 response body directly, bypassing
// mapError. It is exported for the middleware package's panic recovery, which
// has only a recovered panic value — not a typed error — so there is nothing
// for WriteError's mapping to key off.
func WriteInternalError(w http.ResponseWriter, requestID string) {
	WriteJSON(w, http.StatusInternalServerError, ErrorResponse{Error: ErrorBody{
		Code:      genericCode,
		Message:   genericMessage,
		RequestID: requestID,
	}})
}
