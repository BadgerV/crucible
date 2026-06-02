package lab

import "errors"

var (
	ErrEnvironmentNotFound = errors.New("lab environment not found")
	ErrSessionNotFound     = errors.New("lab session not found")
	ErrSessionNotActive    = errors.New("lab session is not active")
	ErrSessionNotOwned     = errors.New("session does not belong to this user")
)
