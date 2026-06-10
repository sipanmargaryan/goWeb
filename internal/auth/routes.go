package auth

import "github.com/gin-gonic/gin"

func RegisterRoutes(
	router *gin.RouterGroup,
	handler *AuthHandler,
) {
	router.POST("/registration", handler.Registration)
}
