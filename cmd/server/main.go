package main

import (
	"log/slog"
	"os"

	"github.com/jose-villedaa/auth-22/internal/app"
	"github.com/jose-villedaa/auth-22/internal/infrastructure/config"
	"github.com/jose-villedaa/auth-22/internal/infrastructure/logger"
)

//	@title			auth-22 API
//	@version		1.0
//	@description	Authentication service: user registration, login, and account lookup.
//	@BasePath		/
//
//	@securityDefinitions.apikey	BearerAuth
//	@in							header
//	@name						Authorization
//	@description				Type "Bearer" followed by a space and the JWT access token.
func main() {
	log := logger.NewLogger(os.Stdout, slog.LevelInfo)

	cfg, err := config.Load()
	if err != nil {
		log.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	application, err := app.New(cfg, log)
	if err != nil {
		log.Error("failed to create app", "error", err)
		os.Exit(1)
	}
	defer application.Close()

	if err := application.Run(); err != nil {
		log.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
