package excel

import (
	"fmt"
	"path/filepath"

	"github.com/Dimensionexpert/Bills/internal/models/data"
	"github.com/xuri/excelize/v2"
)

func GetBill(f *excelize.File, data []data.Fdata, outputDir string, year, month int) error {
	s := "sheet1"
	lastrow := len(data) + 2

	for i, school := range data {
		row := i + 2

		if err := f.SetCellValue(s, fmt.Sprintf("A%d", row), school.BlockCode); err != nil {
			return err
		}

		if err := f.SetCellValue(s, fmt.Sprintf("B%d", row), school.BlockName); err != nil {
			return err
		}

		if err := f.SetCellValue(s, fmt.Sprintf("C%d", row), school.ClusterCode); err != nil {
			return err
		}

		if err := f.SetCellValue(s, fmt.Sprintf("D%d", row), school.ClusterName); err != nil {
			return err
		}
		if err := f.SetCellValue(s, fmt.Sprintf("E%d", row), school.SchoolCode); err != nil {
			return err
		}

		if err := f.SetCellValue(s, fmt.Sprintf("F%d", row), school.SchoolName.String); err != nil {
			return err
		}

		if err := f.SetCellValue(s, fmt.Sprintf("I%d", row), school.PanNo.String); err != nil {
			return err
		}

		if err := f.SetCellValue(s, fmt.Sprintf("K%d", row), school.TanNo.String); err != nil {
			return err
		}

		if err := f.SetCellValue(s, fmt.Sprintf("N%d", row), school.Address.String); err != nil {
			return err
		}

		if err := f.SetCellValue(s, fmt.Sprintf("Q%d", row), school.City.String); err != nil {
			return err
		}

		if err := f.SetCellValue(s, fmt.Sprintf("R%d", row), school.Country.String); err != nil {
			return err
		}

		if err := f.SetCellValue(s, fmt.Sprintf("S%d", row), school.State.String); err != nil {
			return err
		}
		if err := f.SetCellValue(s, fmt.Sprintf("T%d", row), school.District.String); err != nil {
			return err
		}

		if err := f.SetCellValue(s, fmt.Sprintf("U%d", row), school.PinCode.String); err != nil {
			return err
		}

		if err := f.SetCellValue(s, fmt.Sprintf("V%d", row), school.Mobile.String); err != nil {
			return err
		}

		if err := f.SetCellValue(s, fmt.Sprintf("X%d", row), school.Email.String); err != nil {
			return err
		}

		if err := f.SetCellValue(s, fmt.Sprintf("Y%d", row), school.BankName.String); err != nil {
			return err
		}

		if err := f.SetCellValue(s, fmt.Sprintf("Z%d", row), school.IFSCCode.String); err != nil {
			return err
		}

		if err := f.SetCellValue(s, fmt.Sprintf("AA%d", row), school.AccountNumber.String); err != nil {
			return err
		}
		if err := f.SetCellValue(s, fmt.Sprintf("AB%d", row), school.CentralPrimaryAmount.Float64); err != nil {
			return err
		}

		if err := f.SetCellValue(s, fmt.Sprintf("AC%d", row), school.CentralUpperPrimaryAmount.Float64); err != nil {
			return err
		}

		if err := f.SetCellValue(s, fmt.Sprintf("AD%d", row), school.CentralTotal); err != nil {
			return err
		}

		if err := f.SetCellValue(s, fmt.Sprintf("AE%d", row), school.StatePrimaryAmount.Float64); err != nil {
			return err
		}

		if err := f.SetCellValue(s, fmt.Sprintf("AF%d", row), school.StateUpperPrimaryAmount.Float64); err != nil {
			return err
		}
		if err := f.SetCellValue(s, fmt.Sprintf("AG%d", row), school.StateTotal); err != nil {
			return err
		}
		if err := f.SetCellValue(s, fmt.Sprintf("AH%d", row), school.GrossTotal); err != nil {
			return err
		}

		if err := f.SetCellValue(s, fmt.Sprintf("AK%d", row), school.Gen); err != nil {
			return err
		}

		if err := f.SetCellValue(s, fmt.Sprintf("AL%d", row), school.SC); err != nil {
			return err
		}

		if err := f.SetCellValue(s, fmt.Sprintf("AM%d", row), school.ST); err != nil {
			return err
		}

	}
	columnsT := []string{"AB", "AC", "AD", "AE", "AF", "AG", "AH"}
	columnsR := []string{"AK", "AL", "AM"}
	for _, col := range columnsT {
		formula := fmt.Sprintf("SUM(%s2:%s%d)", col, col, lastrow-1)

		if err := f.SetCellFormula(s, fmt.Sprintf("%s%d", col, lastrow), formula); err != nil {
			return fmt.Errorf("set total formula for column %s: %w", col, err)
		}
	}
	for _, col := range columnsR {
		formula := fmt.Sprintf("ROUND(SUM(%s2:%s%d),0)", col, col, lastrow-1)

		if err := f.SetCellFormula(s, fmt.Sprintf("%s%d", col, lastrow), formula); err != nil {
			return fmt.Errorf("set rounded total for column %s: %w", col, err)
		}
	}

	filename := fmt.Sprintf("%s_%d_%d.xlsx", data[0].BlockName, year, month)
	return f.SaveAs(filepath.Join(outputDir, filename))
}
