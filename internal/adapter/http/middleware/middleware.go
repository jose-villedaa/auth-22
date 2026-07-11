// Package middleware contains the HTTP middleware chain (request id
// correlation, panic recovery) shared across every route.
package middleware

import (
	"net/http"
	"slices"
)

type Middleware func(http.Handler) http.Handler

// Chain wraps h with mws in order, so the first middleware listed is the
// outermost — it runs first on the way in and last on the way out.
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for _, mw := range slices.Backward(mws) {
		h = mw(h)
	}
	return h
}
