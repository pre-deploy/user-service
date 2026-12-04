package domain

import (
	"context"
	"errors"
)

var ErrNotFound = errors.New("entity not found")
var ErrInvalidUserName = errors.New("invalid username")

type UserRepository interface {
	CreateUser(ctx context.Context, username string) (User, error)
	GetUserByID(ctx context.Context, id int64) (User, error)
}

type Storage interface {
	UserRepository
	ExecTx(ctx context.Context, fn func(Storage) error) error
}
