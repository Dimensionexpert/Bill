package main

import (
	"context"
	"fmt"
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
	}
}

func run() error {
	year := 2026
	month := 11
	path, err := config.NewPaths()
	if err != nil {
		return err
	}
	// Open database.
	db, err := database.Open(path.DatabaseFile)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()

	// Parse bank information and insert into db.

	if err := middleware.ImportBankInformation(db, path.BankInfoDir); err != nil {
		return fmt.Errorf("import bank information: %w", err)
	}

	// Csv parsing pipeline
	g, ctx := errgroup.WithContext(context.Background())

	files, err := middleware.PickFiles()
	if err != nil {
		return err
	}
	if len(files) != 4 {
		return fmt.Errorf("expected 4 CSV files, got %d", len(files))
	}

	// Parse monthly CSV files.
	results := make([]data.ImportResult, len(files))

	for i, path := range files {

		g.Go(func() error {
			result, err := middleware.ParseCsv(ctx, path)
			if err != nil {
				return fmt.Errorf("parse %s: %w", path, err)
			}
			results[i] = result
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return err
	}

	// Insert monthly billing data atomically.
	dbCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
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

	// Retrieve final data and generate Excel.
	finalData, err := database.GetFinal(db, year, month)
	if err != nil {
		return fmt.Errorf("retrieve final billing data: %w", err)
	}

	if err := excel.GetBill(template, finalData); err != nil {
		return err
	}

	return nil
}
