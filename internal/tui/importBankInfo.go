package tui

func ImportBankInfo(a App) error {

	if err := a.ImportBankInfo(); err != nil {
		return err
	}

	return ShowMessage(
		"Success",
		"Bank information imported successfully.",
	)
}
