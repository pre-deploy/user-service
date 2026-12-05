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

func (s *UserService) Create(ctx context.Context, name string) (User, error) {
	// Бизнес-валидация
	if len(name) < 2 {
		return User{}, ErrInvalidUserName
	}

	user, err := s.repo.CreateUser(ctx, name)
	if err != nil {
		return User{}, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}

func (s *UserService) GetByID(ctx context.Context, id int64) (User, error) {
	// Бизнес-валидация
	if id < 1 {
		return User{}, ErrNotFound
	}

	user, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		return User{}, fmt.Errorf("find user: %w", err)
	}

	return user, nil
}

func (s *UserService) ListUsersByCursor(ctx context.Context, id int64) ([]User, error) {
	if id < 1 {
		return []User{}, ErrNotFound
	}
	users, err := s.repo.ListUsersByCursor(ctx, id)
	if err != nil {
		return []User{}, fmt.Errorf("list users: %w", err)
	}
	return users, nil
}
