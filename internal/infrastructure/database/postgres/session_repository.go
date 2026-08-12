package postgres

import (
	"context"
	"database/sql"

	"github.com/ahrinze/habit-tracker/internal/domain/auth"
	"github.com/google/uuid"
)

type SessionRepository struct {
	db *sql.DB
}

func NewSessionRepoitory(db *sql.DB) *SessionRepository {
	return &SessionRepository{
		db: db,
	}
}

func (a *SessionRepository) FindUserbyID(ctx context.Context, id uuid.UUID) (*auth.Session, error) {
	return &auth.Session{}, nil
}
