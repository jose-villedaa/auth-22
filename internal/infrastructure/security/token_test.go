package security

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestTokenService_GenerateRefreshToken_ProducesDistinctTokens(t *testing.T) {
	s := NewTokenService("test-secret", 15*time.Minute)

	a, err := s.GenerateRefreshToken()
	if err != nil {
		t.Fatalf("GenerateRefreshToken() error = %v, want nil", err)
	}
	b, err := s.GenerateRefreshToken()
	if err != nil {
		t.Fatalf("GenerateRefreshToken() error = %v, want nil", err)
	}

	if a == b {
		t.Error("GenerateRefreshToken() returned identical tokens twice, want distinct values")
	}
}

func TestTokenService_HashRefreshToken_IsDeterministic(t *testing.T) {
	s := NewTokenService("test-secret", 15*time.Minute)

	raw := "some-raw-refresh-token"
	first := s.HashRefreshToken(raw)
	second := s.HashRefreshToken(raw)
	if first != second {
		t.Errorf("HashRefreshToken() is not deterministic for the same input: got %q then %q", first, second)
	}
}

func TestTokenService_HashRefreshToken_NeverReturnsTheRawToken(t *testing.T) {
	s := NewTokenService("test-secret", 15*time.Minute)

	raw := "some-raw-refresh-token"
	if s.HashRefreshToken(raw) == raw {
		t.Error("HashRefreshToken() returned the raw token unchanged")
	}
}

func TestTokenService_GenerateAccessToken(t *testing.T) {
	ttl := 15 * time.Minute
	s := NewTokenService("test-secret-at-least-32-chars!!", ttl)

	token, gotTTL, err := s.GenerateAccessToken("user-123")
	if err != nil {
		t.Fatalf("GenerateAccessToken() error = %v", err)
	}
	if gotTTL != ttl {
		t.Errorf("ttl = %v, want %v", gotTTL, ttl)
	}
	if token == "" {
		t.Fatal("token is empty")
	}

	parsed, err := jwt.Parse(token, func(tok *jwt.Token) (any, error) {
		if tok.Method != jwt.SigningMethodHS256 {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte("test-secret-at-least-32-chars!!"), nil
	})
	if err != nil {
		t.Fatalf("parse token: %v", err)
	}
	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok || !parsed.Valid {
		t.Fatal("token claims invalid")
	}
	if sub, _ := claims.GetSubject(); sub != "user-123" {
		t.Errorf("sub = %q, want user-123", sub)
	}
}
