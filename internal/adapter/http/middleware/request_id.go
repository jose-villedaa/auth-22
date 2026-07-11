package middleware

import (
	"log/slog"
	"net/http"

	"github.com/google/uuid"

	"github.com/jose-villedaa/auth-22/internal/infrastructure/requestctx"
)

const requestIDHeader = "X-Request-Id"

// RequestID assigns each request a correlation id (reusing an incoming
// X-Request-Id if present), echoes it back on the response, and stores it
// plus a logger scoped with it on the request context for downstream
// handlers, WriteError, and Recover to use.
func RequestID(base *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := r.Header.Get(requestIDHeader)
			if id == "" {
				id = uuid.NewString()
			}
			w.Header().Set(requestIDHeader, id)

			ctx := requestctx.WithRequestID(r.Context(), id)
			ctx = requestctx.WithLogger(ctx, base.With("request_id", id))
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
