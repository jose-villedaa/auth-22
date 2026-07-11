package port

import "time"

// TokenService is an application port for issuing access and refresh
// tokens. Domain services stay free of JWT/session mechanics;
// use-case flows (e.g. Login, Refresh) depend on this.
// internal/infrastructure/security implements it.
type TokenService interface {
	GenerateAccessToken(userID string) (token string, ttl time.Duration, err error)
	GenerateRefreshToken() (rawToken string, err error)
	HashRefreshToken(rawToken string) string
}
