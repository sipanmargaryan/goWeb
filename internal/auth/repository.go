package auth

import (
	"context"

	"gorm.io/gorm"
)

type RefreshTokenRepository interface {
	Create(
		ctx context.Context,
		token *RefreshToken,
	) error

	GetByJTI(
		ctx context.Context,
		jti string,
	) (*RefreshToken, error)

	DeleteByJTI(
		ctx context.Context,
		jti string,
	) error

	DeleteByUserIDAndDevice(
		ctx context.Context,
		userID uint,
		deviceName string,
	) error
}

type refreshTokenRepository struct {
	db *gorm.DB
}

func NewRefreshTokenRepository(
	db *gorm.DB,
) RefreshTokenRepository {
	return &refreshTokenRepository{
		db: db,
	}
}

func (repo *refreshTokenRepository) Create(
	ctx context.Context,
	token *RefreshToken,
) error {

	return repo.db.
		WithContext(ctx).
		Create(token).
		Error
}

func (repo *refreshTokenRepository) GetByJTI(
	ctx context.Context,
	jti string,
) (*RefreshToken, error) {

	var token RefreshToken

	err := repo.db.
		WithContext(ctx).
		Where("jti = ?", jti).
		First(&token).
		Error

	if err != nil {
		return nil, err
	}

	return &token, nil
}

func (repo *refreshTokenRepository) DeleteByJTI(
	ctx context.Context,
	jti string,
) error {

	return repo.db.
		WithContext(ctx).
		Where("jti = ?", jti).
		Delete(&RefreshToken{}).
		Error
}

func (repo *refreshTokenRepository) DeleteByUserIDAndDevice(
	ctx context.Context,
	userID uint,
	deviceName string,
) error {

	return repo.db.
		WithContext(ctx).
		Where(
			"user_id = ? AND device_name = ?",
			userID,
			deviceName,
		).
		Delete(&RefreshToken{}).
		Error
}
