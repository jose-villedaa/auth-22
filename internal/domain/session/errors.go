package session

import "errors"

var (
	ErrNotFound = errors.New("session not found")
	ErrExpired  = errors.New("session expired")
	ErrRevoked  = errors.New("session revoked")
	ErrInvalid  = errors.New("session invalid")
)
