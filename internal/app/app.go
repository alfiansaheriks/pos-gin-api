package app

import (
	"fmt"

	"pos-gin-api/internal/config"
	"pos-gin-api/internal/container"
	"pos-gin-api/internal/infra/database"
	"pos-gin-api/internal/router"
)

type App struct {
	config *config.Config
	sr     *router.Server
}

func NewApp() (*App, error) {
	// Load configuration
	cfg := config.LoadConfig()

	// Initialize database
	db := database.NewDatabase(cfg.DbUrl)

	// Initialize service container with all dependencies
	svc, err := container.New(db, cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize container: %w", err)
	}

	// Setup router
	sr := router.NewServer()
	router.RegisterRoutes(sr.Engine, svc.GetRouterContainer())

	return &App{
		config: cfg,
		sr:     sr,
	}, nil
}

func (a *App) Run() error {
	return a.sr.Run(":" + a.config.Port)
}
