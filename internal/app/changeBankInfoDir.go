package app

import (
	"github.com/Dimensionexpert/Bills/internal/config"
	"github.com/Dimensionexpert/Bills/internal/middleware"
	models "github.com/Dimensionexpert/Bills/internal/models/config"
)

func (a *App) ChangeBankInfoDirectory() error {
	dir, err := middleware.PickFolder()
	if err != nil {
		return err
	}

	conf := models.Config{
		OutputDir:   a.Path.OutputDir,
		BankInfoDir: dir,
	}

	if err := config.SaveConfig(a.Path.ConfigFile, conf); err != nil {
		return err
	}

	a.Path.BankInfoDir = dir
	return nil
}
