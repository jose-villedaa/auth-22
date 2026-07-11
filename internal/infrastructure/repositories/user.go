// Package repositories adapts the sqlc-generated internal/sqlcgen layer to
// the repository contracts the domain defines, translating between
// generated models and domain entities at the boundary.
package repositories

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/jose-villedaa/auth-22/internal/domain/shared"
	domainuser "github.com/jose-villedaa/auth-22/internal/domain/user"
	"github.com/jose-villedaa/auth-22/internal/infrastructure/db"
	"github.com/jose-villedaa/auth-22/internal/sqlcgen"
)

// UserRepository implements user.Repository on top of sqlcgen.Queries.
// When a transaction is present on the context (see TxManager), queries
// join that transaction; otherwise they use the pool-backed Queries.
type UserRepository struct {
	q *sqlcgen.Queries
}

func NewUserRepository(q *sqlcgen.Queries) *UserRepository {
	return &UserRepository{q: q}
}

var _ domainuser.Repository = (*UserRepository)(nil)

func (r *UserRepository) Save(ctx context.Context, u *domainuser.User) error {
	row, err := db.QueriesFrom(ctx, r.q).CreateUser(ctx, sqlcgen.CreateUserParams{
		Email:        u.Email,
		PasswordHash: u.PasswordHash,
	})
	if err != nil {
		return translateUserErr(err, "users_email_key")
	}
	*u = toDomainUser(row)
	return nil
}

func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*domainuser.User, error) {
	row, err := db.QueriesFrom(ctx, r.q).GetUserByID(ctx, id)
	if err != nil {
		return nil, translateUserErr(err, "")
	}
	u := toDomainUser(row)
	return &u, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*domainuser.User, error) {
	row, err := db.QueriesFrom(ctx, r.q).GetUserByEmail(ctx, email)
	if err != nil {
		return nil, translateUserErr(err, "")
	}
	u := toDomainUser(row)
	return &u, nil
}

func (r *UserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := db.QueriesFrom(ctx, r.q).DeleteUser(ctx, id); err != nil {
		return translateUserErr(err, "")
	}
	return nil
}

func translateUserErr(err error, uniqueConstraint string) error {
	switch {
	case isTimeout(err):
		return fmt.Errorf("%w: %w", shared.ErrTimeout, err)
	case isNoRows(err):
		return fmt.Errorf("%w: %w", domainuser.ErrNotFound, err)
	case uniqueConstraint != "" && isUniqueViolation(err, uniqueConstraint):
		return fmt.Errorf("%w: %w", domainuser.ErrEmailTaken, err)
	default:
		return err
	}
}

func toDomainUser(u sqlcgen.User) domainuser.User {
	return domainuser.User{
		ID:           u.ID,
		Email:        u.Email,
		PasswordHash: u.PasswordHash,
		FirstName:    u.FirstName,
		LastName:     u.LastName,
		AvatarURL:    u.AvatarUrl,
		IsVerified:   u.IsVerified,
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
	}
}
