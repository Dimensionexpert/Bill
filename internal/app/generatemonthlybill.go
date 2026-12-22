package app

import (
	"bytes"
	"context"
	"fmt"
	"time"

	"github.com/Dimensionexpert/Bills/internal/assets"
	"github.com/Dimensionexpert/Bills/internal/database"
	"github.com/Dimensionexpert/Bills/internal/excel"
	"github.com/Dimensionexpert/Bills/internal/middleware"
	"github.com/Dimensionexpert/Bills/internal/models/data"
	"github.com/xuri/excelize/v2"
	"golang.org/x/sync/errgroup"
)

func (a *App) GenerateMonthlyBill(ctx context.Context, year, month int, blockCode string) error {
	// Select monthly CSV files.
	files, err := middleware.PickFiles()
	if err != nil {
		return err
	}

	if len(files) != 4 {
		return fmt.Errorf("expected 4 CSV files, got %d", len(files))
	}

	// Parse monthly CSV files concurrently.
	g, parsectx := errgroup.WithContext(ctx)
	results := make([]data.ImportResult, len(files))

	for i, file := range files {
		g.Go(func() error {
			result, err := middleware.ParseCsv(parsectx, file)
			if err != nil {
				return fmt.Errorf("parse %s: %w", file, err)
			}

			results[i] = result
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return fmt.Errorf("parse monthly files: %w", err)
	}

	// Insert monthly billing data atomically.
	dbCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	if err := database.InsertMonthlyData(a.DB, dbCtx, results, year, month); err != nil {
		return fmt.Errorf("insert monthly data: %w", err)
	}

	// Open Excel template.
	template, err := excelize.OpenReader(bytes.NewReader(assets.Template))
	if err != nil {
		return fmt.Errorf("open Excel template: %w", err)
	}
	defer template.Close()

	// Retrieve final billing data.
	finalData, err := database.GetFinal(a.DB, year, month, blockCode)
	if err != nil {
		return fmt.Errorf("retrieve final billing data: %w", err)
	}

	// Generate Excel output.
	if err := excel.GetBill(template, finalData, a.Path.OutputDir,year,month); err != nil {
		return fmt.Errorf("generate Excel bill: %w", err)
	}
	return nil
}
