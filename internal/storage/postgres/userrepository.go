//go:build !goverter

package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/pre-deploy/user-service/internal/domain"
)

var conv = &ConverterImpl{}

// должно соответствовать интерфейсу domain.Storage.UserRepository

func (s *PostgresStorage) CreateUser(ctx context.Context, username string) (domain.User, error) {
	row, err := s.q.CreateUser(ctx, username)
	if err != nil {
		return domain.User{}, err
	}
	return conv.ToDomainUser(row), nil
}

func (s *PostgresStorage) GetUserByID(ctx context.Context, id int64) (domain.User, error) {
	row, err := s.q.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrNotFound
		}
		return domain.User{}, err
	}
	return conv.ToDomainUser(row), nil
}

func (s *PostgresStorage) ListUsersByCursor(ctx context.Context, id int64) ([]domain.User, error) {
	if id < 1 {
		return nil, domain.ErrNotFound
	}
	users, err := s.q.ListUsersByCursor(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	return conv.ToDomainUserList(users), nil
}
