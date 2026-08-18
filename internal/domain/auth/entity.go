package auth

import (
	"time"

	"github.com/google/uuid"
)

const (
	TokenTypeAccess  = "access"
	TokenTypeRefresh = "refresh"
)

type User struct {
	ID        uuid.UUID
	Username  string
	CreatedAt time.Time
	UpdatedAt *time.Time
}

type Auth struct {
	UserID       uuid.UUID
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Session struct {
	UserID                uuid.UUID
	RefreshTokenHash      string
	RefreshTokenExpiresAt time.Duration
	CreatedAt             time.Duration
	UpdatedAt             time.Duration
}

type TokenClaims struct {
	UserID    uuid.UUID
	ExpiresAt time.Duration
	TokenType string
}
