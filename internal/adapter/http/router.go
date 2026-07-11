package http

import (
	"log/slog"
	"net/http"

	"github.com/jose-villedaa/auth-22/internal/adapter/http/handler"
	"github.com/jose-villedaa/auth-22/internal/adapter/http/handler/apidocs"
	"github.com/jose-villedaa/auth-22/internal/adapter/http/handler/user"
	"github.com/jose-villedaa/auth-22/internal/adapter/http/middleware"
	usecaseuser "github.com/jose-villedaa/auth-22/internal/usecase/user"
)

// Dependencies groups the use cases the HTTP layer needs. Adding a new
// resource means adding its use case(s) here and a RegisterRoutes call below.
type Dependencies struct {
	UserUseCase usecaseuser.UserUseCase
}

// NewRouter builds the application's http.Handler: every entity registers
// its own routes on a fresh mux, then the standard middleware chain
// (request id correlation, panic recovery) wraps the whole thing.
func NewRouter(log *slog.Logger, deps Dependencies) http.Handler {
	mux := http.NewServeMux()

	handler.RegisterHealthRoutes(mux)
	user.RegisterRoutes(mux, user.NewHandler(deps.UserUseCase))
	apidocs.RegisterRoutes(mux)

	return middleware.Chain(mux, middleware.RequestID(log), middleware.Recover)
}
