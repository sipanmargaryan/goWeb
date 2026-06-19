// @title Go Web API
// @version 1.0
// @BasePath /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

package main

import (
	"log"
	"time"

	"github.com/gin-contrib/pprof"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "goWeb/docs"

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

	// *sql.DB is not a single connection. It's a connection pool manager. under the hood gorm uses sql/database package
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(50)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(time.Hour)

	router := gin.Default()
	router.Use(middleware.ErrorHandler()) //Error handling moddleware

	if cfg.Environment == "local" {
		router.SetTrustedProxies(nil) // For local development
		pprof.Register(router)        // to check if we have goruotine leak, heap etc..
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

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
