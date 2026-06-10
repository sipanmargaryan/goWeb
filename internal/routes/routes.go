package routes

import (
	"github.com/gin-gonic/gin"

	"goWeb/internal/auth"
	"goWeb/internal/config"
	"goWeb/internal/middleware"
	"goWeb/internal/user"
)

func Register(router *gin.Engine, app *config.App) {
	api := router.Group("/api/v1")

	userRepo := user.NewUserRepository(app.DB)
	userService := user.NewUserService(userRepo, app.Config)
	userHandler := user.NewUserHandler(userService)

	refreshTokenRepo := auth.NewRefreshTokenRepository(app.DB)
	authService := auth.NewAuthService(userRepo, refreshTokenRepo, app.Config)
	authHandler := auth.NewAuthHandler(authService)

	authMiddleware := middleware.Auth(
		authService,
	)

	protectedUsers := api.Group("/users")
	protectedUsers.Use(authMiddleware)
	user.RegisterRoutes(
		protectedUsers,
		userHandler,
	)

	auth.RegisterRoutes(
		api.Group("/auth"),
		authHandler,
	)

	// Other routes registry by following this pattern
}
