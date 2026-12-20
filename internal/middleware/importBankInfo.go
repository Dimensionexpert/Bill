package middleware

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Dimensionexpert/Bills/internal/database"
	"github.com/Dimensionexpert/Bills/internal/helpers"
)

func ImportBankInformation(db *sql.DB, sourceDir string) error {

	dir, err := os.ReadDir(sourceDir)
	if err != nil {
		return fmt.Errorf("Opening source dir :%w", err)
	}

	if len(dir) == 0 {
		return fmt.Errorf("No files for BankInfo")
	}

	for _, file := range dir {
		if file.IsDir() {
			continue
		}

		if filepath.Ext(file.Name()) != ".csv" {
			continue
		}

		path := filepath.Join(sourceDir, file.Name())
		bank, err := helpers.OpenCsv(path)
		if err != nil {
			return fmt.Errorf("open bank information: %w", err)
		}

		bankInfo, err := helpers.GetBankInfo(bank)
		if err != nil {
			return fmt.Errorf("parse bank information: %w", err)
		}

		// Insert/update bank information.
		if err := database.InsertBankInfo(db, bankInfo); err != nil {
			return fmt.Errorf("insert bank information: %w", err)
		}

	}

	return nil
}
