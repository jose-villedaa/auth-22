package user

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

type fakeRepository struct {
	user *User
	err  error
}

func (f fakeRepository) Save(ctx context.Context, u *User) error {
	return nil
}

func (f fakeRepository) GetByID(ctx context.Context, id uuid.UUID) (*User, error) {
	return f.user, f.err
}

func (f fakeRepository) GetByEmail(ctx context.Context, email string) (*User, error) {
	return nil, ErrNotFound
}

func (f fakeRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return nil
}

func TestService_GetByID_NotFound(t *testing.T) {
	svc := NewService(fakeRepository{err: ErrNotFound})

	_, err := svc.GetByID(context.Background(), uuid.New())
	if err == nil {
		t.Fatal("GetByID() error = nil, want non-nil")
	}
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("errors.Is(err, ErrNotFound) = false, want true (err: %v)", err)
	}
}

func TestService_GetByID_UnexpectedError(t *testing.T) {
	original := errors.New("connection reset")
	svc := NewService(fakeRepository{err: original})

	_, err := svc.GetByID(context.Background(), uuid.New())
	if err == nil {
		t.Fatal("GetByID() error = nil, want non-nil")
	}
	if errors.Is(err, ErrNotFound) {
		t.Error("errors.Is(err, ErrNotFound) = true, want false for a non-not-found error")
	}
	if !errors.Is(err, original) {
		t.Errorf("errors.Is(err, original) = false, want true (root cause must survive for logs) (err: %v)", err)
	}
}

func TestService_GetByID_Success(t *testing.T) {
	want := &User{ID: uuid.New(), Email: "jose@example.com"}
	svc := NewService(fakeRepository{user: want})

	got, err := svc.GetByID(context.Background(), want.ID)
	if err != nil {
		t.Fatalf("GetByID() error = %v, want nil", err)
	}
	if got.ID != want.ID || got.Email != want.Email {
		t.Errorf("GetByID() = %+v, want %+v", got, want)
	}
}

func TestService_Register_EmailTaken(t *testing.T) {
	existing := &User{ID: uuid.New(), Email: "jose@example.com"}
	svc := NewService(&registerFakeRepo{existing: existing})

	_, err := svc.Register(context.Background(), "jose@example.com", "hash")
	if !errors.Is(err, ErrEmailTaken) {
		t.Errorf("errors.Is(err, ErrEmailTaken) = false, want true (err: %v)", err)
	}
}

type registerFakeRepo struct {
	existing *User
	saved    *User
}

func (f *registerFakeRepo) Save(ctx context.Context, u *User) error {
	f.saved = u
	u.ID = uuid.New()
	return nil
}

func (f *registerFakeRepo) GetByID(ctx context.Context, id uuid.UUID) (*User, error) {
	return nil, ErrNotFound
}

func (f *registerFakeRepo) GetByEmail(ctx context.Context, email string) (*User, error) {
	if f.existing != nil && f.existing.Email == email {
		return f.existing, nil
	}
	return nil, ErrNotFound
}

func (f *registerFakeRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return nil
}

func TestService_Register_Success(t *testing.T) {
	repo := &registerFakeRepo{}
	svc := NewService(repo)

	u, err := svc.Register(context.Background(), "  Jose@Example.com ", "hash")
	if err != nil {
		t.Fatalf("Register() error = %v, want nil", err)
	}
	if u.Email != "jose@example.com" {
		t.Errorf("Email = %q, want jose@example.com", u.Email)
	}
	if repo.saved == nil || repo.saved.PasswordHash != "hash" {
		t.Errorf("Save not called with hashed password, got %+v", repo.saved)
	}
}
