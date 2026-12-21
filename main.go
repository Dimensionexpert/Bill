package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/Dimensionexpert/Bills/internal/config"
	"github.com/Dimensionexpert/Bills/internal/database"
	"github.com/Dimensionexpert/Bills/internal/excel"
	"github.com/Dimensionexpert/Bills/internal/middleware"
	"github.com/Dimensionexpert/Bills/internal/models/data"
	"github.com/xuri/excelize/v2"
	"golang.org/x/sync/errgroup"
)

func main() {
	if err := run(); err != nil {
		fmt.Println("ShapoBill:", err)
		os.Exit(1)
	}
}

func run() error {
	year := 2026
	month := 11

	// Initialize application paths.
	path, err := config.NewPaths()
	if err != nil {
		return fmt.Errorf("initialize paths: %w", err)
	}

	// Load persistent configuration.
	outputDir, err := config.LoadConfig(path.ConfigFile, path.OutputDir)
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}
	path.OutputDir = outputDir

	// Open database.
	db, err := database.Open(path.DatabaseFile)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()

	// Import bank information.
	if err := middleware.ImportBankInformation(db, path.BankInfoDir); err != nil {
		return fmt.Errorf("import bank information: %w", err)
	}

	// Select monthly CSV files.
	files, err := middleware.PickFiles()
	if err != nil {
		return err
	}

	if len(files) != 4 {
		return fmt.Errorf("expected 4 CSV files, got %d", len(files))
	}

	// Parse monthly CSV files concurrently.
	g, ctx := errgroup.WithContext(context.Background())
	results := make([]data.ImportResult, len(files))

	for i, file := range files {
		g.Go(func() error {
			result, err := middleware.ParseCsv(ctx, file)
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
	dbCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := database.InsertMonthlyData(db, dbCtx, results, year, month); err != nil {
		return fmt.Errorf("insert monthly data: %w", err)
	}

	// Open Excel template.
	template, err := excelize.OpenFile("templates/template.xlsx")
	if err != nil {
		return fmt.Errorf("open Excel template: %w", err)
	}
	defer template.Close()

	// Retrieve final billing data.
	finalData, err := database.GetFinal(db, year, month)
	if err != nil {
		return fmt.Errorf("retrieve final billing data: %w", err)
	}

	// Generate Excel output.
	if err := excel.GetBill(template, finalData, path.OutputDir); err != nil {
		return fmt.Errorf("generate Excel bill: %w", err)
	}

	return nil
}
