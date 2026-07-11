package session

import (
	"context"

	"github.com/google/uuid"
)

// Repository is the persistence port for Session.
type Repository interface {
	Save(ctx context.Context, s *Session) error
	GetByID(ctx context.Context, id uuid.UUID) (*Session, error)
	GetByRefreshTokenHash(ctx context.Context, hash string) (*Session, error)
}
