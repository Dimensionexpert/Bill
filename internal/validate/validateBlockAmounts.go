package validate

import (
	"fmt"
	"strconv"

	"github.com/Dimensionexpert/Bills/internal/models/data"
)

func GetTotalAmountsBlock(
	clusterSeveredAmount []data.Amount,
) (blockWiseAmountTotal []int, err error) {
	// since block is only 1 element here (each pdf only has 1 block), but I'm so so genius I took the edge case into account and thought of some hypothetical situation where a pdf can have more than 1 block. Hence, stored it in []. Also, fortunately they don't have [][]struct thing, so the loop is easy.
	// I have to sum the clusterwise served and amount total and check it against the CSV-sourced totals for the block.

	amountTotal := 0

	for i, cluster := range clusterSeveredAmount {
		amount, err := strconv.Atoi(cluster.Amount)
		if err != nil {
			return nil, fmt.Errorf(
				":( invalid amount value %q at cluster index %d: %w",
				cluster.Amount, i, err,
			)
		}

		amountTotal += amount
	}

	blockWiseAmountTotal = append(blockWiseAmountTotal, amountTotal)

	return blockWiseAmountTotal, nil
}

func ValidateBlockTotals(
	blockSeveredAmount []data.Amount,
	blockWiseAmountTotal []int,
) (bool, error) {
	// using the same approach as ValidateClusterTotals() since the structure is the same

	if len(blockSeveredAmount) != len(blockWiseAmountTotal) {
		return false, fmt.Errorf(
			":( block totals length mismatch: source=%d, calculated amount=%d",
			len(blockSeveredAmount),
			len(blockWiseAmountTotal),
		)
	}

	for i := range blockSeveredAmount {
		amount, err := strconv.Atoi(blockSeveredAmount[i].Amount)
		if err != nil {
			return false, fmt.Errorf(
				":( invalid amount value %q at block index %d: %w",
				blockSeveredAmount[i].Amount, i, err,
			)
		}

		if blockWiseAmountTotal[i] != amount {
			return false, fmt.Errorf(
				":( amount mismatch at block index %d: calculated %d, source %d",
				i, blockWiseAmountTotal[i], amount,
			)
		}
	}

	return true, nil
}
