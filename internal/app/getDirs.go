package app

func (a *App) GetOutputDirectory() string {
	return a.Path.OutputDir
}

func (a *App) GetBankInfoDirectory() string {
	return a.Path.BankInfoDir
}
