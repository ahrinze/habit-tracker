package auth

import (
	"context"

	"github.com/google/uuid"
)

type UserRepository interface {
	FindUserByUsername(ctx context.Context, username string) (*User, error)
}

type AuthRepository interface {
	FindUserbyID(ctx context.Context, id uuid.UUID) (*Auth, error)
}

type SessionRepository interface {
	FindUserbyID(ctx context.Context, id uuid.UUID) (*Session, error)
	CreateSession(ctx context.Context, id uuid.UUID, refreshToken string) error
}

type Tokenizer interface {
	GenerateAccessToken(id uuid.UUID) (string, error)
	GenerateRefreshToken(id uuid.UUID) (string, error)
	VerifyAccessToken(tokenString string) (*TokenClaims, error)
	VerifyRefreshToken(tokenString string) (*TokenClaims, error)
}

type Hasher interface {
	Hash(password string) (string, error)
	Compare(encodedHash string, password string) error
}
