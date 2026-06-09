package user

import (
	"context"
	"gorm.io/gorm"
)

type UserRepository interface {
	Create(ctx context.Context, user User) (User, error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{
		db: db,
	}
}

func (repo *userRepository) Create(
	ctx context.Context,
	user User,
) (User, error) {

	err := repo.db.
		WithContext(ctx).
		Create(&user).
		Error

	if err != nil {
		return User{}, err
	}

	return user, nil
}
