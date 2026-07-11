package security

import "testing"

func TestArgon2Hasher_HashAndCompare_RoundTrip(t *testing.T) {
	h := NewArgon2Hasher()

	encoded, err := h.Hash("correct horse battery staple")
	if err != nil {
		t.Fatalf("Hash() error = %v, want nil", err)
	}

	ok, err := h.Compare(encoded, "correct horse battery staple")
	if err != nil {
		t.Fatalf("Compare() error = %v, want nil", err)
	}
	if !ok {
		t.Error("Compare() = false, want true for the correct password")
	}
}

func TestArgon2Hasher_Compare_WrongPassword(t *testing.T) {
	h := NewArgon2Hasher()

	encoded, err := h.Hash("correct horse battery staple")
	if err != nil {
		t.Fatalf("Hash() error = %v, want nil", err)
	}

	ok, err := h.Compare(encoded, "wrong password")
	if err != nil {
		t.Fatalf("Compare() error = %v, want nil", err)
	}
	if ok {
		t.Error("Compare() = true, want false for a wrong password")
	}
}

func TestArgon2Hasher_Hash_ProducesDistinctSaltsForSamePassword(t *testing.T) {
	h := NewArgon2Hasher()

	a, err := h.Hash("same password")
	if err != nil {
		t.Fatalf("Hash() error = %v, want nil", err)
	}
	b, err := h.Hash("same password")
	if err != nil {
		t.Fatalf("Hash() error = %v, want nil", err)
	}

	if a == b {
		t.Error("Hash() returned identical output twice, want distinct salts")
	}
}

func TestArgon2Hasher_Compare_InvalidFormat(t *testing.T) {
	h := NewArgon2Hasher()

	if _, err := h.Compare("not-a-valid-hash", "whatever"); err == nil {
		t.Error("Compare() error = nil, want non-nil for a malformed hash")
	}
}
