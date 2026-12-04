package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/pre-deploy/user-service/internal/domain"
)

func (s *PostgresStorage) CreateUser(ctx context.Context, username string) (domain.User, error) {
	row, err := s.q.CreateUser(ctx, username)
	if err != nil {
		return domain.User{}, err
	}
	return domain.User{
		ID:        row.ID,
		Username:  row.Username,
		CreatedAt: row.CreatedAt,
	}, nil
}

func (s *PostgresStorage) GetUserByID(ctx context.Context, id int64) (domain.User, error) {
	row, err := s.q.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrNotFound
		}
		return domain.User{}, err
	}
	return domain.User{
		ID:        row.ID,
		Username:  row.Username,
		CreatedAt: row.CreatedAt,
	}, nil
}
