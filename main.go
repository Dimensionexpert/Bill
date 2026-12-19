package main

import (
	"context"
	"fmt"
	"time"

	"github.com/Dimensionexpert/Bills/internal/database"
	"github.com/Dimensionexpert/Bills/internal/excel"
	"github.com/Dimensionexpert/Bills/internal/helpers"
	"github.com/Dimensionexpert/Bills/internal/middleware"
	"github.com/Dimensionexpert/Bills/internal/models/data"
	"github.com/xuri/excelize/v2"
)

func main() {
	if err := run(); err != nil {
		fmt.Println("ShapoBill:", err)
	}
}

func run() error {
	files := []string{
		"./source/c15.csv",
		"./source/s15.csv",
		"./source/c68.csv",
		"./source/s68.csv",
	}

	// Parse monthly CSV files.
	results := make([]data.ImportResult, 0, len(files))

	for _, path := range files {
		result, err := middleware.ParseCsv(path)
		if err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
		results = append(results, result)
	}

	// Parse bank information.
	bank, err := helpers.Open("./source/sources/AmbegaonBankInfo.csv")
	if err != nil {
		return fmt.Errorf("open bank information: %w", err)
	}

	bankInfo, err := helpers.GetBankInfo(bank)
	if err != nil {
		return fmt.Errorf("parse bank information: %w", err)
	}

	// Open Excel template.
	template, err := excelize.OpenFile("templates/template.xlsx")
	if err != nil {
		return fmt.Errorf("open Excel template: %w", err)
	}
	defer template.Close()

	// Open database.
	db, err := database.Open("./database.db")
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()

	year := 2026
	month := 11

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Insert monthly billing data atomically.
	if err := database.InsertMonthlyData(db, ctx, results, year, month); err != nil {
		return fmt.Errorf("insert monthly data: %w", err)
	}

	// Insert/update bank information.
	if err := database.InsertBankInfo(db, bankInfo); err != nil {
		return fmt.Errorf("insert bank information: %w", err)
	}

	// Retrieve final data and generate Excel.
	finalData, err := database.GetFinal(db, year, month)
	if err != nil {
		return fmt.Errorf("retrieve final billing data: %w", err)
	}

	excel.GetBill(template, finalData)

	return nil
}
