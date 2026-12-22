package tui

import (
	"context"

	"charm.land/huh/v2"
)

type App interface {
	GenerateMonthlyBill(ctx context.Context, year, month int, blockCode string) error
	ImportBankInfo() error
	ChangeOutputDirectory() error
	ChangeBankInfoDirectory() error

	GetOutputDirectory() string
	GetBankInfoDirectory() string
}

func Run(a App) error {
	for {
		var choice string

		form := huh.NewForm(
			huh.NewGroup(
				huh.NewNote().
					Title("Configuration").
					Description(
						"Output Directory: "+a.GetOutputDirectory()+
							"\nBank CSV Directory"+a.GetBankInfoDirectory(),
					),

				huh.NewSelect[string]().
					Title("ShapoBill").
					Description("School Meal Billing System").
					Options(
						huh.NewOption("Generate Monthly Bill", "generate"),
						huh.NewOption("Bank Information", "bank"),
						huh.NewOption("Change Output Directory", "output"),
						huh.NewOption("Exit", "exit"),
					).
					Value(&choice),
			),
		)

		if err := form.Run(); err != nil {
			return err
		}

		switch choice {
		case "generate":
			if err := GenerateBill(a); err != nil {
				return err
			}

		case "bank":
			if err := BankMenu(a); err != nil {
				return err
			}

		case "output":
			if err := a.ChangeOutputDirectory(); err != nil {
				return err
			}

		case "exit":
			return nil
		}
	}
}
