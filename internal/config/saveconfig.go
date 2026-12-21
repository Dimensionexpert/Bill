package config

import (
	"encoding/json"
	"fmt"
	"os"

	models "github.com/Dimensionexpert/Bills/internal/models/config"
)

func SaveConfig(configPath string, outputdir string) error {
	conf := models.Config{
		OutputDir: outputdir,
	}

	data, err := json.MarshalIndent(conf, "", "  ")
	if err != nil {
		return fmt.Errorf("marshalling config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("writing config: %w", err)
	}

	return nil
}
