package validate

import (
	"fmt"
	"strconv"

	"github.com/Dimensionexpert/Bills/internal/models/data"
)

func GetTotalAmountsCluster(
	schoolsByclusterInfo []data.SchoolsByCluster,
) (clusterWiseAmountTotal []int, err error) {
	var clusterWiseTotalAmount []int

	for i := range schoolsByclusterInfo {
		amountTotal := 0
		school := schoolsByclusterInfo[i].Schools

		for j := range school {
			amount, err := strconv.Atoi(school[j].Amount)
			if err != nil {
				return nil, fmt.Errorf(
					":( invalid amount for school %s in cluster %s: %w",
					school[j].UDISECode,
					schoolsByclusterInfo[i].ClusterName,
					err,
				)
			}

			amountTotal += amount
		}

		clusterWiseTotalAmount = append(clusterWiseTotalAmount, amountTotal)
	}

	return clusterWiseTotalAmount, nil
}

func ValidateClusterTotals(
	clusterServedAmount []data.Amount,
	clusterWiseAmountTotal []int,
) (bool, error) {
	// since clusterServedAmount stores a struct that holds Served and Amount respectively
	// {2377 3684} like this. here {Served:2377 Amount:3684} as strings and this data is extracted from CSV.
	// we're comparing this with our totals calculated by GetTotalAmountsCluster()

	if len(clusterServedAmount) != len(clusterWiseAmountTotal) {
		return false, fmt.Errorf(
			":( cluster totals length mismatch: source=%d, calculated amount=%d",
			len(clusterServedAmount),
			len(clusterWiseAmountTotal),
		)
	}

	for i := range clusterServedAmount {
		amount, err := strconv.Atoi(clusterServedAmount[i].Amount)
		if err != nil {
			return false, fmt.Errorf(
				":( invalid amount value %q at cluster idx %d: %w",
				clusterServedAmount[i].Amount, i, err,
			)
		}

		if clusterWiseAmountTotal[i] != amount {
			return false, fmt.Errorf(
				":( amount mismatch at cluster idx %d: calculated %d, got %d",
				i, clusterWiseAmountTotal[i], amount,
			)
		}
	}

	return true, nil
}
