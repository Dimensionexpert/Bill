package app

import "github.com/Dimensionexpert/Bills/internal/middleware"

func (a *App) ImportBankInfo() error {
	return middleware.ImportBankInformation(a.DB, a.Path.BankInfoDir)
}
