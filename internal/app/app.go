package app

import (
	"database/sql"

	models "github.com/Dimensionexpert/Bills/internal/models/config"
	"github.com/Dimensionexpert/Bills/internal/tui"
)

type App struct {
	DB   *sql.DB
	Path models.Path
}

func Run() error {
	application, err := New()
	if err != nil {
		return err
	}
	defer application.Close()

	return tui.Run(application)
}
