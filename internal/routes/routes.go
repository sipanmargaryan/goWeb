package routes

import (
	"github.com/gin-gonic/gin"

	"goWeb/internal/auth"
	"goWeb/internal/config"
	"goWeb/internal/user"
)

func Register(router *gin.Engine, app *config.App) {
	api := router.Group("/api/v1")

	userRepo := user.NewUserRepository(app.DB)
	userService := user.NewUserService(userRepo, app.Config)
	userHandler := user.NewUserHandler(userService)

	user.RegisterRoutes(
		api.Group("/users/"),
		userHandler,
	)

	authService := auth.NewAuthService(userRepo, app.Config)
	authHandler := auth.NewAuthHandler(authService)

	auth.RegisterRoutes(
		api.Group("/auth"),
		authHandler,
	)

	// Other routes registry by following this pattern
}
