package user

import (
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/jose-villedaa/auth-22/internal/domain/shared"
)

// User is the business entity for an account. It is deliberately distinct
// from the sqlc-generated internal/sqlcgen.User: usecases and handlers
// depend on this type, never on the generated one, so persistence details
// (column names, driver types) never leak past infrastructure.
type User struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	FirstName    string
	LastName     string
	AvatarURL    string
	IsVerified   bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// NewUser constructs a User enforcing construction invariants. email is
// normalized (trimmed + lowercased); passwordHash must already be hashed
// by the application layer — the entity never sees plaintext passwords.
func NewUser(email, passwordHash string) (*User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return nil, shared.NewValidationError(shared.FieldError{
			Field: "email", Message: "is required",
		})
	}
	if passwordHash == "" {
		return nil, shared.NewValidationError(shared.FieldError{
			Field: "password", Message: "is required",
		})
	}
	return &User{
		Email:        email,
		PasswordHash: passwordHash,
	}, nil
}

// CanLogin reports whether the account is allowed to authenticate.
// Today every stored user may log in; extend here when account states
// (locked, disabled, unverified-only, …) land.
func (u User) CanLogin() bool {
	return true
}
