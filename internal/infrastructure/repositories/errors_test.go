package repositories

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var errUnrelated = errors.New("some other error")

func TestIsNoRows(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"direct", pgx.ErrNoRows, true},
		{"wrapped", fmt.Errorf("get user by email: %w", pgx.ErrNoRows), true},
		{"unrelated", errUnrelated, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isNoRows(tt.err); got != tt.want {
				t.Errorf("isNoRows(%v) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}

func TestIsUniqueViolation(t *testing.T) {
	uniqueEmail := &pgconn.PgError{Code: pgUniqueViolation, ConstraintName: "users_email_key"}
	uniqueOther := &pgconn.PgError{Code: pgUniqueViolation, ConstraintName: "sessions_refresh_token_hash_key"}
	notUnique := &pgconn.PgError{Code: "23503", ConstraintName: "sessions_user_id_fkey"}

	tests := []struct {
		name           string
		err            error
		constraintName string
		want           bool
	}{
		{"matching constraint", uniqueEmail, "users_email_key", true},
		{"any unique violation when constraint unspecified", uniqueOther, "", true},
		{"mismatched constraint", uniqueEmail, "sessions_refresh_token_hash_key", false},
		{"different error code", notUnique, "", false},
		{"wrapped matching constraint", fmt.Errorf("create user: %w", uniqueEmail), "users_email_key", true},
		{"unrelated error", errUnrelated, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isUniqueViolation(tt.err, tt.constraintName); got != tt.want {
				t.Errorf("isUniqueViolation(%v, %q) = %v, want %v", tt.err, tt.constraintName, got, tt.want)
			}
		})
	}
}

func TestIsTimeout(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"deadline exceeded", context.DeadlineExceeded, true},
		{"canceled", context.Canceled, true},
		{"wrapped deadline exceeded", fmt.Errorf("query: %w", context.DeadlineExceeded), true},
		{"unrelated", errUnrelated, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isTimeout(tt.err); got != tt.want {
				t.Errorf("isTimeout(%v) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}
