package user

import (
	"context"

	"github.com/google/uuid"
)

// Repository is the persistence port for User. Infrastructure adapters
// (e.g. internal/infrastructure/repositories/postgres) implement this
// contract; domain services depend only on the interface.
type Repository interface {
	Save(ctx context.Context, u *User) error
	GetByID(ctx context.Context, id uuid.UUID) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
