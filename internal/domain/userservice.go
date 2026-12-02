package domain

import "context"

type UserService struct {
	repo Storage
}

func NewUserService(st Storage) *UserService {
	return &UserService{
		repo: st,
	}
}

func (us *UserService) CreateUser(ctx context.Context, name string) error {
	_, err := us.repo.CreateUser(ctx, name)
	if err != nil {
		return err
	}
	return nil
}
