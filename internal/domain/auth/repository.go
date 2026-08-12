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
}

type Tokenizer interface {
	GenerateAccessToken(ctx context.Context) (string, error)
	GenerateRefreshToken(ctx context.Context) (string, error)
	VerifyAccessToken(ctx context.Context, token string) error
	VerifyRefreshToken(ctx context.Context, token string) error
}

type Hasher interface {
	Hash(ctx context.Context, text string) (string, error)
	Compare(ctx context.Context, hash string, text string) error
}
