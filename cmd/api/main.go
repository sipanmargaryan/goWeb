package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"goWeb/docs"

	"goWeb/internal/config"
	"goWeb/internal/database"
	"goWeb/internal/middleware"
	"goWeb/internal/routes"
)

func main() {

	godotenv.Load()
	cfg := config.Load()

	db, err := database.ConnectDB(cfg)
	if err != nil {
		log.Fatal(err)
	}

	router := gin.Default()
	router.Use(middleware.ErrorHandler()) //Error handling moddleware
	router.SetTrustedProxies(nil)         // For local development

	if cfg.Enviroment == "local" {
		docs.SwaggerInfo.BasePath = "/api/v1"
		router.GET(
			"/swagger/*any",
			ginSwagger.WrapHandler(swaggerFiles.Handler),
		)
	}

	app := &config.App{
		DB:     db,
		Config: cfg,
	}

	routes.Register(router, app)

	router.Run(":8080")
}
