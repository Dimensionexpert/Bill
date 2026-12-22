package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/Dimensionexpert/Bills/internal/middleware"
	models "github.com/Dimensionexpert/Bills/internal/models/config"
)

func LoadConfig(path string, defaults models.Config) (models.Config, error) {
	var conf models.Config

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return defaults, nil
		}
		return models.Config{}, fmt.Errorf("reading config: %w", err)
	}

	if err := json.Unmarshal(data, &conf); err != nil {
		return defaults, nil
	}

	// Empty output directory: use default.
	if conf.OutputDir == "" {
		conf.OutputDir = defaults.OutputDir
	}

	if conf.BankInfoDir == "" {
		conf.BankInfoDir = defaults.BankInfoDir
	}

	exists, err := middleware.FolderExists(conf.OutputDir)
	if err != nil {
		return models.Config{}, fmt.Errorf("checking output directory: %w", err)
	}
	if !exists {
		conf.OutputDir = defaults.OutputDir
	}

	exists, err = middleware.FolderExists(conf.BankInfoDir)
	if err != nil {
		return models.Config{}, fmt.Errorf("checking bank information directory: %w", err)
	}
	if !exists {
		conf.BankInfoDir = defaults.BankInfoDir
	}

	return conf, nil
}
