package user

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jose-villedaa/auth-22/internal/domain/session"
	domainuser "github.com/jose-villedaa/auth-22/internal/domain/user"
	"github.com/jose-villedaa/auth-22/internal/usecase/port"
	"github.com/jose-villedaa/auth-22/internal/usecase/validation"
)

// LoginInput is the form-level input for authentication.
type LoginInput struct {
	Email      string `validate:"required"`
	Password   string `validate:"required"`
	IPAddress  string
	UserAgent  string
	DeviceName string
}

func (in LoginInput) Validate() error {
	return validation.Struct(in)
}

// LoginOutput is the use-case result for Login.
type LoginOutput struct {
	User         *domainuser.User
	AccessToken  string
	RefreshToken string
	ExpiresIn    time.Duration
	SessionID    string
}

// LoginUseCase authenticates a user and opens a refresh-token session.
// It orchestrates domain services and technical ports; it owns no business rules.
type LoginUseCase struct {
	users           domainuser.Service
	sessions        session.Service
	hasher          port.PasswordHasher
	tokens          port.TokenService
	tx              port.TxManager
	refreshTokenTTL time.Duration
}

func NewLoginUseCase(
	users domainuser.Service,
	sessions session.Service,
	hasher port.PasswordHasher,
	tokens port.TokenService,
	tx port.TxManager,
	refreshTokenTTL time.Duration,
) *LoginUseCase {
	return &LoginUseCase{
		users:           users,
		sessions:        sessions,
		hasher:          hasher,
		tokens:          tokens,
		tx:              tx,
		refreshTokenTTL: refreshTokenTTL,
	}
}

func (uc *LoginUseCase) Execute(ctx context.Context, in LoginInput) (LoginOutput, error) {
	if err := in.Validate(); err != nil {
		return LoginOutput{}, err
	}

	email := strings.ToLower(strings.TrimSpace(in.Email))

	u, err := uc.users.GetByEmail(ctx, email)
	if err != nil {
		// Don't leak whether the email exists.
		if errors.Is(err, domainuser.ErrNotFound) {
			return LoginOutput{}, domainuser.ErrInvalidCredentials
		}
		return LoginOutput{}, err
	}
	if !u.CanLogin() {
		return LoginOutput{}, domainuser.ErrInvalidCredentials
	}

	ok, err := uc.hasher.Compare(u.PasswordHash, in.Password)
	if err != nil || !ok {
		return LoginOutput{}, domainuser.ErrInvalidCredentials
	}

	accessToken, accessTTL, err := uc.tokens.GenerateAccessToken(u.ID.String())
	if err != nil {
		return LoginOutput{}, err
	}

	rawRefresh, err := uc.tokens.GenerateRefreshToken()
	if err != nil {
		return LoginOutput{}, err
	}
	refreshHash := uc.tokens.HashRefreshToken(rawRefresh)

	var sess *session.Session
	err = uc.tx.WithinTx(ctx, func(txCtx context.Context) error {
		var createErr error
		sess, createErr = uc.sessions.Create(
			txCtx,
			u.ID,
			refreshHash,
			time.Now().UTC().Add(uc.refreshTokenTTL),
			session.Meta{
				IPAddress:  in.IPAddress,
				UserAgent:  in.UserAgent,
				DeviceName: in.DeviceName,
			},
		)
		return createErr
	})
	if err != nil {
		return LoginOutput{}, err
	}

	return LoginOutput{
		User:         u,
		AccessToken:  accessToken,
		RefreshToken: rawRefresh,
		ExpiresIn:    accessTTL,
		SessionID:    sess.ID.String(),
	}, nil
}
