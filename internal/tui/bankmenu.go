package tui

import "charm.land/huh/v2"

func BankMenu(a App) error {
	var choice string

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Bank Information").
				Options(
					huh.NewOption("Import / Update Bank Information", "import"),
					huh.NewOption("Change Bank Information Directory", "directory"),
					huh.NewOption("Back", "back"),
				).
				Value(&choice),
		),
	)

	if err := form.Run(); err != nil {
		return err
	}

	switch choice {
	case "import":
		return ImportBankInfo(a)

	case "directory":
		return a.ChangeBankInfoDirectory()

	case "back":
		return nil
	}

	return nil
}
