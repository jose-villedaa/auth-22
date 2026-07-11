// Package app is the composition root: it wires infrastructure, domain
// services, use cases, and the HTTP adapter into a runnable application.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	httpadapter "github.com/jose-villedaa/auth-22/internal/adapter/http"
	domainsession "github.com/jose-villedaa/auth-22/internal/domain/session"
	domainuser "github.com/jose-villedaa/auth-22/internal/domain/user"
	"github.com/jose-villedaa/auth-22/internal/infrastructure/config"
	"github.com/jose-villedaa/auth-22/internal/infrastructure/db"
	"github.com/jose-villedaa/auth-22/internal/infrastructure/repositories"
	"github.com/jose-villedaa/auth-22/internal/infrastructure/security"
	"github.com/jose-villedaa/auth-22/internal/sqlcgen"
	usecaseuser "github.com/jose-villedaa/auth-22/internal/usecase/user"
)

// App holds the running process dependencies.
type App struct {
	cfg    *config.Config
	log    *slog.Logger
	pool   *pgxpool.Pool
	server *http.Server
}

// New builds the full dependency graph from config.
func New(cfg *config.Config, log *slog.Logger) (*App, error) {
	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}

	queries := sqlcgen.New(pool)
	txManager := db.NewTxManager(pool)

	userRepo := repositories.NewUserRepository(queries)
	sessionRepo := repositories.NewSessionRepository(queries)

	userService := domainuser.NewService(userRepo)
	sessionService := domainsession.NewService(sessionRepo)

	hasher := security.NewArgon2Hasher()
	tokens := security.NewTokenService(cfg.JWTSecret, cfg.AccessTokenTTL)

	getUser := usecaseuser.NewGetUseCase(userService)
	registerUser := usecaseuser.NewRegisterUseCase(userService, hasher)
	loginUser := usecaseuser.NewLoginUseCase(
		userService, sessionService, hasher, tokens, txManager, cfg.RefreshTokenTTL,
	)
	userUseCase := usecaseuser.NewUserUseCase(getUser, registerUser, loginUser)

	handler := httpadapter.NewRouter(log, httpadapter.Dependencies{
		UserUseCase: userUseCase,
	})

	return &App{
		cfg:  cfg,
		log:  log,
		pool: pool,
		server: &http.Server{
			Addr:    ":" + cfg.Port,
			Handler: handler,
		},
	}, nil
}

// Run starts the HTTP server and blocks until it stops.
func (a *App) Run() error {
	a.log.Info("starting server", "port", a.cfg.Port)
	err := a.server.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// Close releases resources held by the app.
func (a *App) Close() {
	a.pool.Close()
}
