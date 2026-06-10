package user

import "github.com/gin-gonic/gin"

func RegisterRoutes(
	router *gin.RouterGroup,
	handler *UserHandler,
) {
	router.GET(":id", handler.GetUserById)
}
