package postgres

import (
	"context"
	"database/sql"
	_ "embed"

	"github.com/ahrinze/habit-tracker/internal/domain/auth"
	"github.com/google/uuid"
)

type SessionRepository struct {
	db *sql.DB
}

//go:embed queries/session.sql
var sessionQueries string

func NewSessionRepoitory(db *sql.DB) *SessionRepository {
	return &SessionRepository{
		db: db,
	}
}

func (a *SessionRepository) FindUserbyID(ctx context.Context, id uuid.UUID) (*auth.Session, error) {
	row := a.db.QueryRowContext(ctx, sessionQueries, id)

	session := &auth.Session{}

	if err := row.Scan(
		&session.UserID,
		&session.RefreshTokenHash,
		&session.RefreshTokenExpiresAt,
	); err != nil {
		return nil, err
	}

	return session, nil
}

func (a *SessionRepository) CreateSession(ctx context.Context, id uuid.UUID, refreshToken string) error {
	_, err := a.db.ExecContext(
		ctx,
		`
		INSERT INTO
			sessions (user_id, refresh_token)
		VALUES
			($1, $2);
		`,
		id,
		refreshToken,
	)
	return err
}
