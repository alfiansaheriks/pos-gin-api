package app

import (
	"fmt"

	"pos-gin-api/internal/config"
	"pos-gin-api/internal/container"
	persistence "pos-gin-api/internal/infrastructure/persistence"
	http "pos-gin-api/internal/interfaces/http"
)

type App struct {
	config *config.Config
	sr     *http.Server
}

func NewApp() (*App, error) {
	// Load configuration
	cfg := config.LoadConfig()

	// Initialize database
	db := persistence.NewDatabase(cfg.DbUrl)

	// Initialize clean architecture container
	svc, err := container.NewContainer(db, cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize container: %w", err)
	}

	// Setup router
	sr := http.NewServer()
	http.RegisterRoutes(sr.Engine, svc.GetHTTPContainer())

	return &App{
		config: cfg,
		sr:     sr,
	}, nil
}

func (a *App) Run() error {
	return a.sr.Run(":" + a.config.Port)
}
