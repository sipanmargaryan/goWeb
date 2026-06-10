package auth

import (
	"errors"
	"github.com/gin-gonic/gin"
	"goWeb/internal/user"
	"net/http"
)

type AuthHandler struct {
	service AuthService
}

func NewAuthHandler(
	service AuthService,
) *AuthHandler {
	return &AuthHandler{
		service: service,
	}
}

// Registration godoc
//
//	@Summary		Register a new user
//	@Description	Create a new user account
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		CreateUserRequest	true	"Registration payload"
//	@Success		201		{object}	RegisterResponse
//	@Failure		400		{object}	response.ErrorResponse
//	@Failure		500		{object}	response.ErrorResponse
//	@Router			/auth/registration [post]
func (handler *AuthHandler) Registration(c *gin.Context) {
	var req CreateUserRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	newUser, err := handler.service.Registration(
		c.Request.Context(),
		req,
	)

	if errors.Is(err, user.ErrEmailAlreadyExists) {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, RegisterResponse{
		ID:    newUser.ID,
		Name:  newUser.Name,
		Email: newUser.Email,
	})
}
