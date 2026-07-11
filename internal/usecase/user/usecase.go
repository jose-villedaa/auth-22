package user

import "context"

// UserUseCase is the single contract the HTTP layer depends on for every
// user-related operation. Handlers take one UserUseCase instead of a
// concrete type per operation, so adding a new use case means extending
// this interface and userUseCase — not another constructor parameter
// threaded through Dependencies and the handler.
type UserUseCase interface {
	Get(ctx context.Context, in GetInput) (GetOutput, error)
	Register(ctx context.Context, in RegisterInput) (RegisterOutput, error)
	Login(ctx context.Context, in LoginInput) (LoginOutput, error)
}

type userUseCase struct {
	get      *GetUseCase
	register *RegisterUseCase
	login    *LoginUseCase
}

// NewUserUseCase composes the individual use cases behind a single
// UserUseCase implementation.
func NewUserUseCase(get *GetUseCase, register *RegisterUseCase, login *LoginUseCase) UserUseCase {
	return &userUseCase{get: get, register: register, login: login}
}

func (uc *userUseCase) Get(ctx context.Context, in GetInput) (GetOutput, error) {
	return uc.get.Execute(ctx, in)
}

func (uc *userUseCase) Register(ctx context.Context, in RegisterInput) (RegisterOutput, error) {
	return uc.register.Execute(ctx, in)
}

func (uc *userUseCase) Login(ctx context.Context, in LoginInput) (LoginOutput, error) {
	return uc.login.Execute(ctx, in)
}
