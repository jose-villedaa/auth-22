package session

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestSession_CanUse(t *testing.T) {
	now := time.Now().UTC()
	s, err := NewSession(uuid.New(), "hash", now.Add(time.Hour))
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}
	if err := s.CanUse(now); err != nil {
		t.Fatalf("CanUse() = %v, want nil", err)
	}

	if err := s.CanUse(now.Add(2 * time.Hour)); err != ErrExpired {
		t.Errorf("CanUse(expired) = %v, want ErrExpired", err)
	}

	s.Revoke(now)
	if err := s.CanUse(now); err != ErrRevoked {
		t.Errorf("CanUse(revoked) = %v, want ErrRevoked", err)
	}
}

func TestNewSession_RejectsInvalid(t *testing.T) {
	if _, err := NewSession(uuid.Nil, "hash", time.Now()); err != ErrInvalid {
		t.Errorf("nil userID: got %v, want ErrInvalid", err)
	}
	if _, err := NewSession(uuid.New(), "", time.Now()); err != ErrInvalid {
		t.Errorf("empty hash: got %v, want ErrInvalid", err)
	}
}
