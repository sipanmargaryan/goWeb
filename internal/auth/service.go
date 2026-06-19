package auth

import (
	"context"
	"time"

	"goWeb/internal/apperrors"
	"goWeb/internal/config"
	"goWeb/internal/user"
)

type AuthService interface {
	Registration(
		ctx context.Context,
		req CreateUserRequest,
	) (*user.User, error)

	Login(
		ctx context.Context,
		req LoginRequest,
	) (*TokenPair, error)

	ValidateAccessToken(
		token string,
	) (*AccessClaims, error)

	Refresh(
		ctx context.Context,
		refreshToken string,
		deviceName string,
	) (*TokenPair, error)

	Logout(
		ctx context.Context,
		refreshToken string,
	) error
}

type authService struct {
	repo             user.UserRepository
	refreshTokenRepo RefreshTokenRepository
	config           *config.Config
}

func NewAuthService(
	repo user.UserRepository,
	refreshTokenRepo RefreshTokenRepository,
	config *config.Config,
) AuthService {
	return &authService{
		repo:             repo,
		refreshTokenRepo: refreshTokenRepo,
		config:           config,
	}
}

func (service *authService) Registration(
	ctx context.Context,
	req CreateUserRequest,
) (*user.User, error) {

	_, err := service.repo.GetUserByEmail(
		ctx,
		req.Email,
	)

	if err == nil {
		return nil, apperrors.ErrEmailAlreadyExists
	}

	hashedPassword, err := HashPassword(
		req.Password,
	)
	if err != nil {
		return nil, err
	}

	userModel := user.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: hashedPassword,
	}

	return service.repo.Create(
		ctx,
		&userModel,
	)
}

func (service *authService) Login(
	ctx context.Context,
	req LoginRequest,
) (*TokenPair, error) {

	userModel, err := service.repo.GetUserByEmail(
		ctx,
		req.Email,
	)

	if err != nil {
		return nil, apperrors.ErrUnauthorized
	}

	if !CheckPassword(
		req.Password,
		userModel.Password,
	) {
		return nil, apperrors.ErrUnauthorized
	}

	tokens, err := service.GenerateTokenPair(
		userModel.ID,
		userModel.Email,
	)
	if err != nil {
		return nil, err
	}

	err = service.refreshTokenRepo.DeleteByUserIDAndDevice(
		ctx,
		userModel.ID,
		req.DeviceName,
	)

	if err != nil {
		return nil, err
	}

	err = service.refreshTokenRepo.Create(
		ctx,
		&RefreshToken{
			UserID:     userModel.ID,
			JTI:        tokens.RefreshJTI,
			DeviceName: req.DeviceName,
			ExpiresAt: time.Now().
				Add(refreshTokenTTL),
		},
	)

	if err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
	}, nil

}

func (service *authService) Refresh(
	ctx context.Context,
	refreshToken string,
	deviceName string,
) (*TokenPair, error) {

	claims, err := service.ValidateRefreshToken(
		refreshToken,
	)

	if err != nil {
		return nil, apperrors.ErrUnauthorized
	}

	_, err = service.refreshTokenRepo.GetByJTI(
		ctx,
		claims.ID,
	)

	if err != nil {
		return nil, apperrors.ErrUnauthorized
	}

	err = service.refreshTokenRepo.DeleteByJTI(
		ctx,
		claims.ID,
	)

	if err != nil {
		return nil, err
	}

	userModel, err := service.repo.GetUserById(
		ctx,
		claims.UserID,
	)

	if err != nil {
		return nil, apperrors.ErrUnauthorized
	}

	tokens, err := service.GenerateTokenPair(
		userModel.ID,
		userModel.Email,
	)

	if err != nil {
		return nil, err
	}

	err = service.refreshTokenRepo.Create(
		ctx,
		&RefreshToken{
			UserID:     userModel.ID,
			JTI:        tokens.RefreshJTI,
			DeviceName: deviceName,
			ExpiresAt:  time.Now().Add(refreshTokenTTL),
		},
	)

	if err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
	}, nil
}

func (service *authService) Logout(
	ctx context.Context,
	refreshToken string,
) error {

	claims, err := service.ValidateRefreshToken(
		refreshToken,
	)

	if err != nil {
		return apperrors.ErrUnauthorized
	}

	return service.refreshTokenRepo.DeleteByJTI(
		ctx,
		claims.ID,
	)
}
