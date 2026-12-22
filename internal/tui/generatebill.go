package tui

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"charm.land/huh/v2"
)

func GenerateBill(a App) error {
	var blockcode string
	var yearInput string
	var month int

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Block Code").
				Placeholder("eg. 272509").
				Value(&blockcode).
				Validate(func(s string) error {
					if strings.TrimSpace(s) == "" {
						return fmt.Errorf("block code cannot be empty")
					}
					return nil
				}),

			huh.NewInput().
				Title("Year").
				Placeholder("eg. 2026").
				Value(&yearInput).
				Validate(func(s string) error {
					year, err := strconv.Atoi(strings.TrimSpace(s))
					if err != nil {
						return fmt.Errorf("year must be a number")
					}
					if year < 2020 || year > 2040 {
						return fmt.Errorf("invalid year")
					}
					return nil
				}),

			huh.NewSelect[int]().
				Title("Month").
				Options(
					huh.NewOption("January", 1),
					huh.NewOption("February", 2),
					huh.NewOption("March", 3),
					huh.NewOption("April", 4),
					huh.NewOption("May", 5),
					huh.NewOption("June", 6),
					huh.NewOption("July", 7),
					huh.NewOption("August", 8),
					huh.NewOption("September", 9),
					huh.NewOption("October", 10),
					huh.NewOption("November", 11),
					huh.NewOption("December", 12),
				).
				Value(&month),
		),
	)

	if err := form.Run(); err != nil {
		return err
	}

	blockcode = strings.TrimSpace(blockcode)
	year, err := strconv.Atoi(strings.TrimSpace(yearInput))
	if err != nil {
		return fmt.Errorf("parse year: %w", err)
	}

	if err := a.GenerateMonthlyBill(
		context.Background(),
		year,
		month,
		blockcode,
	); err != nil {
		return err
	}

	return ShowMessage(
		"Success",
		"Bill generated successfully.",
	)
}
