package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "goWeb/docs"

	"goWeb/internal/config"
	"goWeb/internal/database"
	"goWeb/internal/user"
)

func main() {

	godotenv.Load()
	cfg := config.Load()

	db, err := database.ConnectDB(cfg)
	if err != nil {
		log.Fatal(err)
	}

	router := gin.Default()
	router.SetTrustedProxies(nil) // For local development
	router.GET(
		"/swagger/*any",
		ginSwagger.WrapHandler(swaggerFiles.Handler),
	)

	repo := user.NewUserRepository(db)
	service := user.NewUserService(repo)
	handler := user.NewUserHandler(service)

	router.POST("/users", handler.CreateUser)

	router.Run(":8080")
}
