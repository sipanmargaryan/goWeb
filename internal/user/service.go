package user

import "context"

type UserService interface {
	CreateUser(
		ctx context.Context,
		req CreateUserRequest,
	) (User, error)
}

type userService struct {
	repo UserRepository
}

func NewUserService(repo UserRepository) UserService {
	return &userService{
		repo: repo,
	}
}

func (service *userService) CreateUser(
	ctx context.Context,
	req CreateUserRequest,
) (User, error) {

	user := User{
		Name:  req.Name,
		Email: req.Email,
	}

	return service.repo.Create(ctx, user)
}
