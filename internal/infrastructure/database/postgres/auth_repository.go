package postgres

import (
	"context"
	"database/sql"

	"github.com/ahrinze/habit-tracker/internal/domain/auth"
	"github.com/google/uuid"
)

type AuthRepository struct {
	db *sql.DB
}

func NewAuthRepository(db *sql.DB) *AuthRepository {
	return &AuthRepository{
		db: db,
	}
}

func (a *AuthRepository) FindUserbyID(ctx context.Context, id uuid.UUID) (*auth.Auth, error) {
	return &auth.Auth{}, nil
}
