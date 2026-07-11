package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

// Service is the domain service for user business operations that need
// the repository or cross-entity rules (email uniqueness, login eligibility).
type Service interface {
	Register(ctx context.Context, email, hashedPassword string) (*User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

// Register enforces email uniqueness, then constructs and persists a User.
// The DB unique constraint remains the authoritative guard against races;
// this check is the friendly path that returns ErrEmailTaken before insert.
func (s *service) Register(ctx context.Context, email, hashedPassword string) (*User, error) {
	u, err := NewUser(email, hashedPassword)
	if err != nil {
		return nil, err
	}
	if err := s.ensureEmailAvailable(ctx, u.Email); err != nil {
		return nil, err
	}
	if err := s.repo.Save(ctx, u); err != nil {
		return nil, fmt.Errorf("register user: %w", err)
	}
	return u, nil
}

// GetByID looks up a single user by id. Repository implementations already
// translate not-found and other driver-level failures into domain errors,
// so this just adds call-site context to the chain.
func (s *service) GetByID(ctx context.Context, id uuid.UUID) (*User, error) {
	u, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get user by id: %w", err)
	}
	return u, nil
}

// GetByEmail looks up a user by email. Used by login orchestration.
func (s *service) GetByEmail(ctx context.Context, email string) (*User, error) {
	u, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("get user by email: %w", err)
	}
	return u, nil
}

func (s *service) ensureEmailAvailable(ctx context.Context, email string) error {
	_, err := s.repo.GetByEmail(ctx, email)
	switch {
	case err == nil:
		return ErrEmailTaken
	case errors.Is(err, ErrNotFound):
		return nil
	default:
		return fmt.Errorf("check email availability: %w", err)
	}
}
