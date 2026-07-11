package user

import (
	"context"

	domainuser "github.com/jose-villedaa/auth-22/internal/domain/user"
	"github.com/jose-villedaa/auth-22/internal/usecase/port"
	"github.com/jose-villedaa/auth-22/internal/usecase/validation"
)

// RegisterInput is the form-level input for account registration.
type RegisterInput struct {
	Email    string `validate:"required,email"`
	Password string `validate:"required,min=8"` // plaintext — hashed inside the use case
}

func (in RegisterInput) Validate() error {
	return validation.Struct(in)
}

// RegisterOutput is the use-case result for Register.
type RegisterOutput struct {
	User *domainuser.User
}

// RegisterUseCase creates a new user account.
type RegisterUseCase struct {
	users  domainuser.Service
	hasher port.PasswordHasher
}

func NewRegisterUseCase(users domainuser.Service, hasher port.PasswordHasher) *RegisterUseCase {
	return &RegisterUseCase{users: users, hasher: hasher}
}

func (uc *RegisterUseCase) Execute(ctx context.Context, in RegisterInput) (RegisterOutput, error) {
	if err := in.Validate(); err != nil {
		return RegisterOutput{}, err
	}
	hashed, err := uc.hasher.Hash(in.Password)
	if err != nil {
		return RegisterOutput{}, err
	}
	u, err := uc.users.Register(ctx, in.Email, hashed)
	if err != nil {
		return RegisterOutput{}, err
	}
	return RegisterOutput{User: u}, nil
}
