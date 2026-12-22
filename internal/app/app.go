package app

import (
	"context"
	"database/sql"
	"fmt"

	models "github.com/Dimensionexpert/Bills/internal/models/config"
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

	ctx := context.Background()

	// Temporary test values.
	year := 2026
	month := 11
	blockCode := "272509"

	if err := application.GenerateMonthlyBill(
		ctx,
		year,
		month,
		blockCode,
	); err != nil {
		return fmt.Errorf("generate monthly bill: %w", err)
	}

	return nil
}
