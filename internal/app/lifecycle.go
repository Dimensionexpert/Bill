package app

import (
	"fmt"

	"github.com/Dimensionexpert/Bills/internal/config"
	"github.com/Dimensionexpert/Bills/internal/database"
	models "github.com/Dimensionexpert/Bills/internal/models/config"
)

func New() (*App, error) {
	path, err := config.NewPaths()
	if err != nil {
		return nil, fmt.Errorf("initialize paths: %w", err)
	}

	defaults := models.Config{
		OutputDir:   path.OutputDir,
		BankInfoDir: path.BankInfoDir,
	}

	conf, err := config.LoadConfig(path.ConfigFile, defaults)
	if err != nil {
		return nil, fmt.Errorf("load configuration: %w", err)
	}

	path.OutputDir = conf.OutputDir
	path.BankInfoDir = conf.BankInfoDir

	db, err := database.Open(path.DatabaseFile)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	application := &App{
		DB:   db,
		Path: path,
	}

	return application, nil
}

func (a *App) Close() error {
	if a == nil || a.DB == nil {
		return nil
	}
	return a.DB.Close()
}
