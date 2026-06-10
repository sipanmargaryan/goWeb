package auth

import (
	"context"
	"goWeb/internal/apperrors"
	"goWeb/internal/config"
	"goWeb/internal/user"
)

type AuthService interface {
	Registration(
		ctx context.Context,
		req CreateUserRequest,
	) (*user.User, error)
}

type authService struct {
	repo   user.UserRepository
	config *config.Config
}

func NewAuthService(repo user.UserRepository, config *config.Config) AuthService {
	return &authService{
		repo:   repo,
		config: config,
	}
}

func (service *authService) Registration(
	ctx context.Context,
	req CreateUserRequest,
) (*user.User, error) {

	_, err := service.repo.GetUserByEmail(ctx, req.Email)

	if err == nil {
		return nil, apperrors.ErrEmailAlreadyExists
	}

	hashedPassword, err := HashPassword(req.Password)

	user := user.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: hashedPassword,
	}

	return service.repo.Create(ctx, &user)
}
