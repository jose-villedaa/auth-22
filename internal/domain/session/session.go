package session

import (
	"time"

	"github.com/google/uuid"
)

// Session is the business entity for a refresh-token-backed login session.
type Session struct {
	ID               uuid.UUID
	UserID           uuid.UUID
	RefreshTokenHash string
	IPAddress        string
	UserAgent        string
	DeviceName       string
	ExpiresAt        time.Time
	LastUsedAt       time.Time
	RevokedAt        *time.Time
	CreatedAt        time.Time
}

// NewSession constructs a Session with the required identity and expiry.
// refreshTokenHash must already be hashed — the entity never sees the raw token.
func NewSession(userID uuid.UUID, refreshTokenHash string, expiresAt time.Time) (*Session, error) {
	if userID == uuid.Nil {
		return nil, ErrInvalid
	}
	if refreshTokenHash == "" {
		return nil, ErrInvalid
	}
	if expiresAt.IsZero() {
		return nil, ErrInvalid
	}
	return &Session{
		UserID:           userID,
		RefreshTokenHash: refreshTokenHash,
		ExpiresAt:        expiresAt,
	}, nil
}

// IsExpired reports whether the session is past its expiry at now.
func (s Session) IsExpired(now time.Time) bool {
	return !now.Before(s.ExpiresAt)
}

// IsRevoked reports whether the session has been explicitly revoked.
func (s Session) IsRevoked() bool {
	return s.RevokedAt != nil
}

// CanUse returns nil if the session may be used at now, or ErrExpired /
// ErrRevoked otherwise.
func (s Session) CanUse(now time.Time) error {
	if s.IsRevoked() {
		return ErrRevoked
	}
	if s.IsExpired(now) {
		return ErrExpired
	}
	return nil
}

// Revoke marks the session revoked at now. Idempotent if already revoked.
func (s *Session) Revoke(now time.Time) {
	if s.RevokedAt == nil {
		s.RevokedAt = &now
	}
}
