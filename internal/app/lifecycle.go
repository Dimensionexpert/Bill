package app

import (
	"fmt"

	"github.com/Dimensionexpert/Bills/internal/config"
	"github.com/Dimensionexpert/Bills/internal/database"
)

func New() (*App, error) {
	// Initialize paths.
	path, err := config.NewPaths()
	if err != nil {
		return nil, fmt.Errorf("initialize paths: %w", err)
	}

	// Load persistent configuration.
	outputDir, err := config.LoadConfig(path.ConfigFile, path.OutputDir)
	if err != nil {
		return nil, fmt.Errorf("load configuration: %w", err)
	}
	path.OutputDir = outputDir

	// Open database.
	db, err := database.Open(path.DatabaseFile)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	app := &App{
		DB:   db,
		Path: path,
	}

	return app, nil
}

func (a *App) Close() error {
	if a == nil || a.DB == nil {
		return nil
	}
	return a.DB.Close()
}
