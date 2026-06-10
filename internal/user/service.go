package user

import (
	"context"
	"goWeb/internal/apperrors"
	"goWeb/internal/config"
)

type UserService interface {
	GetUserById(
		ctx context.Context,
		userId uint,
	) (*User, error)
}

type userService struct {
	repo   UserRepository
	config *config.Config
}

func NewUserService(repo UserRepository, config *config.Config) UserService {
	return &userService{
		repo:   repo,
		config: config,
	}
}

func (service *userService) GetUserById(
	ctx context.Context,
	userID uint,
) (*User, error) {

	user, err := service.repo.GetUserById(
		ctx,
		userID,
	)

	if err != nil {
		return nil, apperrors.ErrNotFound
	}

	return user, nil
}
