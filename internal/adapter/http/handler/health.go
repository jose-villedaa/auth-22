package handler

import "net/http"

// HealthHandler always returns 200 and has no dependencies, so it also
// proves the middleware chain (RequestID, Recover) runs even without a
// database connection.
//
//	@Summary		Health check
//	@Description	Reports service liveness.
//	@Tags			health
//	@Produce		json
//	@Success		200	{object}	map[string]string
//	@Router			/health [get]
func HealthHandler(w http.ResponseWriter, r *http.Request) error {
	WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}

// RegisterHealthRoutes mounts the /health route on mux.
func RegisterHealthRoutes(mux *http.ServeMux) {
	mux.Handle("GET /health", Handler(HealthHandler))
}
