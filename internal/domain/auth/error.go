package auth

import "errors"

var (
	ErrUsernameNotFound  = errors.New("username not found")
	ErrIDNotFound        = errors.New("userId not found")
	ErrUsernameMissing   = errors.New("username is required")
	ErrPasswordMissing   = errors.New("password is required")
	ErrInvalidCredential = errors.New("invalid credential")
)
