package domain

import "context"

type Storage interface {
	UserRepository
	OtherRepository
	ExecTx(ctx context.Context, fn func(Storage) error) error
	Close()
}
