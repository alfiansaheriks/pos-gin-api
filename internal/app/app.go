package app

import (
	"fmt"

	"pos-gin-api/internal/config"
	"pos-gin-api/internal/infra/database"
	"pos-gin-api/internal/module/category"
	"pos-gin-api/internal/router"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type App struct {
	config *config.Config
	db     *gorm.DB
	router *gin.Engine
}

func NewApp() (*App, error) {
	cfg := config.LoadConfig()

	db := database.NewDatabase(cfg.DbUrl)

	// Migrate models
	if err := db.AutoMigrate(&category.Category{}); err != nil {
		return nil, fmt.Errorf("failed to migrate: %w", err)
	}

	// Initialize dependencies
	categoryRepo := category.NewRepository(db)
	categoryService := category.NewService(categoryRepo)
	categoryHandler := category.NewHandler(categoryService)

	// Setup router
	cont := &router.Container{
		CategoryHandler: categoryHandler,
	}
	gr := router.SetupRouter(cont)

	return &App{
		config: cfg,
		db:     db,
		router: gr,
	}, nil
}

func (a *App) Run() error {
	return a.router.Run(":" + a.config.Port)
}
