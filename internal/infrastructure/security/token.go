package security

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/jose-villedaa/auth-22/internal/usecase/port"
)

// TokenService implements port.TokenService.
//
// Access tokens are HS256 JWTs signed with JWT_SECRET. Refresh tokens are
// opaque random strings; only their SHA-256 hash is persisted.
type TokenService struct {
	secret         []byte
	accessTokenTTL time.Duration
}

func NewTokenService(secret string, accessTokenTTL time.Duration) *TokenService {
	return &TokenService{
		secret:         []byte(secret),
		accessTokenTTL: accessTokenTTL,
	}
}

var _ port.TokenService = (*TokenService)(nil)

type accessClaims struct {
	jwt.RegisteredClaims
}

func (s *TokenService) GenerateAccessToken(userID string) (string, time.Duration, error) {
	now := time.Now().UTC()
	claims := accessClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.accessTokenTTL)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.secret)
	if err != nil {
		return "", 0, fmt.Errorf("sign access token: %w", err)
	}
	return signed, s.accessTokenTTL, nil
}

func (s *TokenService) GenerateRefreshToken() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("generate refresh token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func (s *TokenService) HashRefreshToken(rawToken string) string {
	sum := sha256.Sum256([]byte(rawToken))
	return hex.EncodeToString(sum[:])
}
