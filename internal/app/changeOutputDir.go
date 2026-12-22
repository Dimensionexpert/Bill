package app

import (
	"github.com/Dimensionexpert/Bills/internal/config"
	"github.com/Dimensionexpert/Bills/internal/middleware"
	models "github.com/Dimensionexpert/Bills/internal/models/config"
)

func (a *App) ChangeOutputDirectory() error {
	dir, err := middleware.PickFolder()
	if err != nil {
		return err
	}

	conf := models.Config{
		OutputDir:   dir,
		BankInfoDir: a.Path.BankInfoDir,
	}

	if err := config.SaveConfig(a.Path.ConfigFile, conf); err != nil {
		return err
	}

	a.Path.OutputDir = dir
	return nil
}
