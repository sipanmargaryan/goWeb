package user

import (
	"context"
	"gorm.io/gorm"
)

type UserRepository interface {
	Create(ctx context.Context, user *User) (*User, error)
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	GetUserById(ctx context.Context, userId uint) (*User, error)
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
	user *User,
) (*User, error) {

	err := repo.db.
		WithContext(ctx).
		Create(user).
		Error

	return user, err
}

func (repo *userRepository) GetUserByEmail(
	ctx context.Context,
	email string,
) (*User, error) {

	var user User

	err := repo.db.WithContext(ctx).
		Where("email = ?", email).
		First(&user).
		Error

	return &user, err
}

func (repo *userRepository) GetUserById(
	ctx context.Context,
	userID uint,
) (*User, error) {

	var user User

	err := repo.db.
		WithContext(ctx).
		First(&user, userID).
		Error

	return &user, err
}
