package postgres

import (
	"context"
	"database/sql"
	_ "embed"

	"github.com/ahrinze/habit-tracker/internal/domain/auth"
)

type UserRepository struct {
	db *sql.DB
}

//go:embed queries/users.sql
var userQueries string

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (p *UserRepository) FindUserByUsername(ctx context.Context, username string) (*auth.User, error) {
	row := p.db.QueryRowContext(ctx, userQueries, username)

	user := &auth.User{}

	if err := row.Scan(
		&user.ID,
		&user.Username,
		&user.CreatedAt,
		&user.UpdatedAt,
	); err != nil {
		return nil, err
	}

	return user, auth.ErrUsernameNotFound
}
