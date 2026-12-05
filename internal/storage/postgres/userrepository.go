package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/pre-deploy/user-service/internal/domain"
	"github.com/pre-deploy/user-service/internal/storage/postgres/db"
)

// Конвертация одного объекта
func toDomainUser(u db.User) domain.User {
	return domain.User{
		ID:        u.ID,
		Username:  u.Username,
		Email:     u.Email.String,
		Phone:     u.Phone.String,
		CreatedAt: u.CreatedAt,
	}
}

func (s *PostgresStorage) CreateUser(ctx context.Context, username string) (domain.User, error) {
	row, err := s.q.CreateUser(ctx, username)
	if err != nil {
		return domain.User{}, err
	}
	return toDomainUser(row), nil
}

func (s *PostgresStorage) GetUserByID(ctx context.Context, id int64) (domain.User, error) {
	row, err := s.q.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrNotFound
		}
		return domain.User{}, err
	}
	return toDomainUser(row), nil
}

// Конвертация среза []db.User -> []domain.User
func toDomainUsers(dbUsers []db.User) []domain.User {
	// Предварительно выделяем память нужного размера (оптимизация)
	users := make([]domain.User, len(dbUsers))

	for i, u := range dbUsers {
		users[i] = toDomainUser(u)
	}

	return users
}

func (s *PostgresStorage) ListUsersByCursor(ctx context.Context, id int64) ([]domain.User, error) {
	if id < 1 {
		return []domain.User{}, domain.ErrNotFound
	}
	users, err := s.q.ListUsersByCursor(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []domain.User{}, domain.ErrNotFound
		}
		return []domain.User{}, err
	}

	return toDomainUsers(users), nil
}
