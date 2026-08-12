package postgres

import (
	"context"
	"database/sql"
	_ "embed"

	"github.com/ahrinze/habit-tracker/internal/domain/auth"
	"github.com/google/uuid"
)

//go:embed queries/auth.sql
var authQueries string

type AuthRepository struct {
	db *sql.DB
}

func NewAuthRepository(db *sql.DB) *AuthRepository {
	return &AuthRepository{
		db: db,
	}
}

func (a *AuthRepository) FindUserbyID(ctx context.Context, id uuid.UUID) (*auth.Auth, error) {
	row := a.db.QueryRowContext(ctx, authQueries, id)

	auth := &auth.Auth{}

	err := row.Scan(
		&auth.UserID,
		&auth.PasswordHash,
	)

	if err != nil {
		return nil, err
	}

	return auth, nil
}
