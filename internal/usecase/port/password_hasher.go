package port

// PasswordHasher is an application port for password hashing and
// verification. Domain services stay free of crypto details;
// use-case flows (e.g. Register, Login) depend on this.
// internal/infrastructure/security implements it with Argon2id.
type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(encodedHash, password string) (bool, error)
}
