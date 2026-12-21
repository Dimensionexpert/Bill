package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	models "github.com/Dimensionexpert/Bills/internal/models/config"
)

func LoadConfig(path string, defaultOutputDir string) (string, error) {
	var conf models.Config

	config, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return defaultOutputDir, nil
		}
		return "", fmt.Errorf("reading config: %w", err)
	}

	if err := json.Unmarshal(config, &conf); err != nil {
		// Invalid config: fall back to default.
		return defaultOutputDir, nil
	}

	// Empty output directory: use default.
	if conf.OutputDir == "" {
		return defaultOutputDir, nil
	}

	info, err := os.Stat(conf.OutputDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return defaultOutputDir, nil
		}
		return "", fmt.Errorf("checking output directory: %w", err)
	}

	if !info.IsDir() {
		return defaultOutputDir, nil
	}

	return conf.OutputDir, nil
}
