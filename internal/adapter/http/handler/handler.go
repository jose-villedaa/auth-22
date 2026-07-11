// Package handler contains the HTTP handlers and per-entity route
// registration for the HTTP transport adapter.
package handler

import "net/http"

// Handler adapts a function that can return an error into an http.Handler,
// funneling every error through WriteError so response writing stays
// consistent across the whole HTTP layer. Handlers write a success response
// themselves and return nil, or skip writing anything and return an error.
type Handler func(w http.ResponseWriter, r *http.Request) error

func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := h(w, r); err != nil {
		WriteError(w, r, err)
	}
}
