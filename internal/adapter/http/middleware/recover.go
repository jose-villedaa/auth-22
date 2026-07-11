package middleware

import (
	"net/http"
	"runtime/debug"

	"github.com/jose-villedaa/auth-22/internal/adapter/http/handler"
	"github.com/jose-villedaa/auth-22/internal/infrastructure/requestctx"
)

// Recover turns a panicking handler into a logged error and a generic 500
// instead of crashing the process.
//
// It must run inside RequestID — i.e. RequestID wraps Recover, not the
// other way around — so Recover's deferred recover() operates on the
// request that already carries the request id and scoped logger in its
// context. If the order were reversed, a panic would be logged and reported
// without a request id, defeating the point of correlating it.
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				requestctx.LoggerFromContext(r.Context()).Error("panic recovered",
					"panic", rec,
					"stack", string(debug.Stack()),
					"method", r.Method,
					"path", r.URL.Path,
				)
				handler.WriteInternalError(w, requestctx.RequestIDFromContext(r.Context()))
			}
		}()
		next.ServeHTTP(w, r)
	})
}
