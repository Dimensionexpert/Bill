package middleware

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	models "github.com/Dimensionexpert/Bills/internal/models/config"
	"github.com/roffe/browse"
)

func PickFiles() ([]string, error) {
	var monthly models.MonthlyFiles
	count := 0

	files, err := browse.OpenFiles(browse.Options{
		Title:   "Select monthly billing CSV files",
		Filters: []browse.Filter{{Name: "CSV files", Extensions: []string{"csv"}}},
	})
	if err != nil {
		if errors.Is(err, browse.ErrCancelled) {
			return nil, err
		}
		return nil, fmt.Errorf("picking file: %w", err)
	}

	for _, file := range files {
		switch filepath.Base(file) {
		case "c15.csv":
			if monthly.C15 == "" {
				monthly.C15 = file
				count++
			}
		case "c68.csv":
			if monthly.C68 == "" {
				monthly.C68 = file
				count++
			}
		case "s15.csv":
			if monthly.S15 == "" {
				monthly.S15 = file
				count++
			}
		case "s68.csv":
			if monthly.S68 == "" {
				monthly.S68 = file
				count++
			}
		default:
			return nil, fmt.Errorf("unexpected file: %s", filepath.Base(file))
		}
	}
	if count != 4 {
		return nil, fmt.Errorf("expected 4 distinct monthly CSV files, found %d", count)
	}
	return files, nil
}

func FolderExists(path string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	return info.IsDir(), nil
}

func PickFolder() (string, error) {
	dir, err := browse.OpenFolder(browse.Options{
		Title: "Select Output folder",
	})

	if err != nil {
		if errors.Is(err, browse.ErrCancelled) {
			return "", err
		}

		return "", fmt.Errorf("Selecting folder:%w", err)
	}

	info, err := os.Stat(dir)
	if err != nil {
		return "", fmt.Errorf("checking output folder: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("selected path is not a directory")
	}
	return dir, nil
}
