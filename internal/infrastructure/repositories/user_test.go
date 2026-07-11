package repositories

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	domainuser "github.com/jose-villedaa/auth-22/internal/domain/user"
	"github.com/jose-villedaa/auth-22/internal/sqlcgen"
)

// fakeRow is a minimal pgx.Row that always returns a fixed error from Scan,
// regardless of the destinations passed in.
type fakeRow struct{ err error }

func (r fakeRow) Scan(dest ...any) error { return r.err }

// fakeDBTX is a minimal sqlcgen.DBTX that hands back a fixed row/error
// for every query, letting us exercise the generated repository code (and
// therefore this adapter's translation on top of it) without a real database.
type fakeDBTX struct{ row pgx.Row }

func (f fakeDBTX) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}

func (f fakeDBTX) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	return nil, nil
}

func (f fakeDBTX) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	return f.row
}

func TestUserRepository_GetByID_TranslatesNoRowsToDomainError(t *testing.T) {
	repo := NewUserRepository(sqlcgen.New(fakeDBTX{row: fakeRow{err: pgx.ErrNoRows}}))

	_, err := repo.GetByID(context.Background(), uuid.New())
	if !errors.Is(err, domainuser.ErrNotFound) {
		t.Errorf("errors.Is(err, user.ErrNotFound) = false, want true (err: %v)", err)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("errors.Is(err, pgx.ErrNoRows) = false, want true (root cause must survive for logs) (err: %v)", err)
	}
}

func TestUserRepository_Save_TranslatesUniqueViolationToDomainError(t *testing.T) {
	pgErr := &pgconn.PgError{Code: pgUniqueViolation, ConstraintName: "users_email_key"}
	repo := NewUserRepository(sqlcgen.New(fakeDBTX{row: fakeRow{err: pgErr}}))

	u := &domainuser.User{Email: "jose@example.com", PasswordHash: "hash"}
	err := repo.Save(context.Background(), u)
	if !errors.Is(err, domainuser.ErrEmailTaken) {
		t.Errorf("errors.Is(err, user.ErrEmailTaken) = false, want true (err: %v)", err)
	}
}

func TestUserRepository_GetByID_PropagatesUnexpectedError(t *testing.T) {
	original := errors.New("connection reset")
	repo := NewUserRepository(sqlcgen.New(fakeDBTX{row: fakeRow{err: original}}))

	_, err := repo.GetByID(context.Background(), uuid.New())
	if errors.Is(err, domainuser.ErrNotFound) {
		t.Error("errors.Is(err, user.ErrNotFound) = true, want false for an unrelated error")
	}
	if !errors.Is(err, original) {
		t.Errorf("errors.Is(err, original) = false, want true (root cause must survive for logs) (err: %v)", err)
	}
}
