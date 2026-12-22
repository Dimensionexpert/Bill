package helpers

import (
	"fmt"
	"strings"

	"github.com/Dimensionexpert/Bills/internal/models/data"
)

func GetSchoolInfoIdx(record [][]string, blockCode string) ([]int, error) {
	var index []int
	for i, row := range record {
		if len(row) == 0 {
			continue
		}

		if strings.Contains(strings.ToLower(strings.TrimSpace(row[2])), blockCode) {
			index = append(index, i)
		}
	}

	return index, nil

}

func GetSchool(record [][]string, idx int) (data.School, error) {
	if idx < 0 || idx >= len(record) {
		return data.School{}, fmt.Errorf("invalid row index: %d", idx)
	}

	row := record[idx]

	if len(row) < 3 {
		return data.School{}, fmt.Errorf(
			"row %d has insufficient columns: got %d",
			idx, len(row),
		)
	}

	return data.School{
		UDISECode: strings.TrimSpace(row[2]),
		Amount:    strings.TrimSpace(row[8]),
	}, nil
}

func GetSchools(record [][]string, indexes []int) ([]data.School, error) {
	var schools []data.School

	for _, idx := range indexes {
		school, err := GetSchool(record, idx)
		if err != nil {
			return nil, fmt.Errorf("getting school at row %d: %w", idx, err)
		}

		schools = append(schools, school)
	}

	return schools, nil
}
