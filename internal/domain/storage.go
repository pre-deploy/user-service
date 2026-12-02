package domain

import (
	"context"
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("entity not found")

type UserRepository interface {
	CreateUser(ctx context.Context, username string) (User, error)
	GetUserByID(ctx context.Context, id int64) (User, error)
}

type Storage interface {
	UserRepository
	ExecTx(ctx context.Context, fn func(Storage) error) error
}

// Create содержит бизнес-валидацию, нормализацию данных и вызов репозитория
func (s *UserService) Create(ctx context.Context, name string) (User, error) {
	// Бизнес-валидация
	if len(name) < 2 {
		//		return User{}, ErrInvalidUserName
	}

	// Сохранение через интерфейс репозитория
	user, err := s.repo.CreateUser(ctx, name)
	if err != nil {
		return User{}, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}
