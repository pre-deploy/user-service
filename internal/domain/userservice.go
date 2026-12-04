package domain

import (
	"context"
	"fmt"
)

type UserService struct {
	repo Storage
}

func NewUserService(st Storage) *UserService {
	return &UserService{
		repo: st,
	}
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
