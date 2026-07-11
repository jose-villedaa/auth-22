package user

import (
	"context"

	"github.com/google/uuid"

	domainuser "github.com/jose-villedaa/auth-22/internal/domain/user"
	"github.com/jose-villedaa/auth-22/internal/usecase/validation"
)

// GetInput is the form-level input for fetching a user by id.
type GetInput struct {
	ID string `validate:"required,uuid"`
}

func (in GetInput) Validate() error {
	return validation.Struct(in)
}

// GetOutput is the use-case result for Get.
type GetOutput struct {
	User *domainuser.User
}

// GetUseCase fetches a user by id.
type GetUseCase struct {
	users domainuser.Service
}

func NewGetUseCase(users domainuser.Service) *GetUseCase {
	return &GetUseCase{users: users}
}

func (uc *GetUseCase) Execute(ctx context.Context, in GetInput) (GetOutput, error) {
	if err := in.Validate(); err != nil {
		return GetOutput{}, err
	}
	id := uuid.MustParse(in.ID)
	u, err := uc.users.GetByID(ctx, id)
	if err != nil {
		return GetOutput{}, err
	}
	return GetOutput{User: u}, nil
}
