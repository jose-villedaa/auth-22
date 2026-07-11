package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	domainsession "github.com/jose-villedaa/auth-22/internal/domain/session"
	"github.com/jose-villedaa/auth-22/internal/domain/shared"
	"github.com/jose-villedaa/auth-22/internal/infrastructure/db"
	"github.com/jose-villedaa/auth-22/internal/sqlcgen"
)

// SessionRepository implements session.Repository on top of sqlcgen.Queries.
type SessionRepository struct {
	q *sqlcgen.Queries
}

func NewSessionRepository(q *sqlcgen.Queries) *SessionRepository {
	return &SessionRepository{q: q}
}

var _ domainsession.Repository = (*SessionRepository)(nil)

func (r *SessionRepository) Save(ctx context.Context, s *domainsession.Session) error {
	row, err := db.QueriesFrom(ctx, r.q).CreateSession(ctx, sqlcgen.CreateSessionParams{
		UserID:           s.UserID,
		RefreshTokenHash: s.RefreshTokenHash,
		IpAddress:        s.IPAddress,
		UserAgent:        s.UserAgent,
		DeviceName:       s.DeviceName,
		ExpiresAt:        s.ExpiresAt,
	})
	if err != nil {
		return translateSessionErr(err)
	}
	*s = toDomainSession(row)
	return nil
}

func (r *SessionRepository) GetByID(ctx context.Context, id uuid.UUID) (*domainsession.Session, error) {
	row, err := db.QueriesFrom(ctx, r.q).GetSessionByID(ctx, id)
	if err != nil {
		return nil, translateSessionErr(err)
	}
	s := toDomainSession(row)
	return &s, nil
}

func (r *SessionRepository) GetByRefreshTokenHash(ctx context.Context, hash string) (*domainsession.Session, error) {
	row, err := db.QueriesFrom(ctx, r.q).GetSessionByRefreshTokenHash(ctx, hash)
	if err != nil {
		return nil, translateSessionErr(err)
	}
	s := toDomainSession(row)
	return &s, nil
}

func translateSessionErr(err error) error {
	switch {
	case isTimeout(err):
		return fmt.Errorf("%w: %w", shared.ErrTimeout, err)
	case isNoRows(err):
		return fmt.Errorf("%w: %w", domainsession.ErrNotFound, err)
	default:
		return err
	}
}

func toDomainSession(s sqlcgen.Session) domainsession.Session {
	var revokedAt *time.Time
	if s.RevokedAt.Valid {
		t := s.RevokedAt.Time
		revokedAt = &t
	}
	return domainsession.Session{
		ID:               s.ID,
		UserID:           s.UserID,
		RefreshTokenHash: s.RefreshTokenHash,
		IPAddress:        s.IpAddress,
		UserAgent:        s.UserAgent,
		DeviceName:       s.DeviceName,
		ExpiresAt:        s.ExpiresAt,
		LastUsedAt:       s.LastUsedAt,
		RevokedAt:        revokedAt,
		CreatedAt:        s.CreatedAt,
	}
}
