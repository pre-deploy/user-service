package domain

import "context"

type UserRepository interface {
	CreateUser(ctx context.Context, username string) (User, error)
	GetUserByID(ctx context.Context, id int64) (User, error)
	ListUsersByCursor(ctx context.Context, id int64) ([]User, error)
}
