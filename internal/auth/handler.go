package auth

import (
	"github.com/gin-gonic/gin"
	"net/http"

	"goWeb/internal/apperrors"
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

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, RegisterResponse{
		ID:    newUser.ID,
		Name:  newUser.Name,
		Email: newUser.Email,
	})
}

// Login godoc
//
//	@Summary		User login
//	@Description	Authenticate user and return access/refresh tokens
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		LoginRequest	true	"Login request"
//	@Success		200		{object}	TokenPair
//	@Failure		400		{object}	response.ErrorResponse
//	@Failure		401		{object}	response.ErrorResponse
//	@Failure		500		{object}	response.ErrorResponse
//	@Router			/auth/login [post]
func (handler *AuthHandler) Login(
	c *gin.Context,
) {

	var req LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperrors.ErrValidation)
		return
	}

	tokens, err := handler.service.Login(
		c.Request.Context(),
		req,
	)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(
		http.StatusOK,
		tokens,
	)
}

// Refresh godoc
//
//	@Summary		Refresh tokens
//	@Description	Generate new access and refresh tokens
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		RefreshTokenRequest	true	"Refresh token"
//	@Success		200		{object}	TokenPair
//	@Failure		400		{object}	response.ErrorResponse
//	@Failure		401		{object}	response.ErrorResponse
//	@Failure		500		{object}	response.ErrorResponse
//	@Router			/auth/refresh [post]
func (handler *AuthHandler) Refresh(
	c *gin.Context,
) {

	var req RefreshTokenRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperrors.ErrValidation)
		return
	}

	tokens, err := handler.service.Refresh(
		c.Request.Context(),
		req.RefreshToken,
		req.DeviceName,
	)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(
		http.StatusOK,
		tokens,
	)
}

// Logout godoc
//
//	@Summary		Logout user
//	@Description	Invalidate refresh token
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		LogoutRequest	true	"Logout request"
//	@Success		204
//	@Failure		400	{object}	response.ErrorResponse
//	@Failure		401	{object}	response.ErrorResponse
//	@Failure		500	{object}	response.ErrorResponse
//	@Router			/auth/logout [post]
func (handler *AuthHandler) Logout(
	c *gin.Context,
) {

	var req LogoutRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperrors.ErrValidation)
		return
	}

	err := handler.service.Logout(
		c.Request.Context(),
		req.RefreshToken,
	)

	if err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}
