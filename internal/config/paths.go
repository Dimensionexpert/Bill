package config

import (
	"fmt"
	"os"
	"path/filepath"

	models "github.com/Dimensionexpert/Bills/internal/models/config"
)

func NewPaths() (models.Path, error) {
	root, err := os.UserConfigDir()
	if err != nil {
		return models.Path{}, fmt.Errorf("get user config directory: %w", err)
	}

	baseDir := filepath.Join(root, "ShapoBill")

	path := models.Path{
		BaseDir:      baseDir,
		ConfigFile:   filepath.Join(baseDir, "config.json"),
		DatabaseFile: filepath.Join(baseDir, "database", "bill.db"),
		SourceDir:    filepath.Join(baseDir, "source"),
		BankInfoDir:  filepath.Join(baseDir, "source", "bankinfo"),
		MonthlyDir:   filepath.Join(baseDir, "source", "monthly"),
		OutputDir:    filepath.Join(baseDir, "output"),
	}

	dirs := []string{
		filepath.Dir(path.DatabaseFile),
		path.BankInfoDir,
		path.MonthlyDir,
		path.OutputDir,
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return models.Path{}, fmt.Errorf("create directory %s: %w", dir, err)
		}
	}

	return path, nil
}
