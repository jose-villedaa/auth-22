package session

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Service is the domain service for session business rules (creation
// invariants, usability checks on read).
type Service interface {
	Create(ctx context.Context, userID uuid.UUID, refreshTokenHash string, expiresAt time.Time, meta Meta) (*Session, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Session, error)
	GetUsableByRefreshTokenHash(ctx context.Context, hash string, now time.Time) (*Session, error)
}

// Meta carries optional client metadata attached to a new session.
type Meta struct {
	IPAddress  string
	UserAgent  string
	DeviceName string
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

// Create builds and persists a new session.
func (s *service) Create(ctx context.Context, userID uuid.UUID, refreshTokenHash string, expiresAt time.Time, meta Meta) (*Session, error) {
	sess, err := NewSession(userID, refreshTokenHash, expiresAt)
	if err != nil {
		return nil, err
	}
	sess.IPAddress = meta.IPAddress
	sess.UserAgent = meta.UserAgent
	sess.DeviceName = meta.DeviceName

	if err := s.repo.Save(ctx, sess); err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}
	return sess, nil
}

// GetByID returns the session as stored, without usability checks.
func (s *service) GetByID(ctx context.Context, id uuid.UUID) (*Session, error) {
	sess, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get session by id: %w", err)
	}
	return sess, nil
}

// GetUsableByRefreshTokenHash loads a session by token hash and rejects
// expired or revoked ones.
func (s *service) GetUsableByRefreshTokenHash(ctx context.Context, hash string, now time.Time) (*Session, error) {
	sess, err := s.repo.GetByRefreshTokenHash(ctx, hash)
	if err != nil {
		return nil, fmt.Errorf("get session by refresh token: %w", err)
	}
	if err := sess.CanUse(now); err != nil {
		return nil, err
	}
	return sess, nil
}
