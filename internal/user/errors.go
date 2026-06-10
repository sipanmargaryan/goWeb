package user

import "errors"

var ErrUserNotFound = errors.New("User not found")
var ErrEmailAlreadyExists = errors.New(
	"Email already exists",
)
