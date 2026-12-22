package middleware

import (
	"context"
	"fmt"

	"github.com/Dimensionexpert/Bills/internal/helpers"
	"github.com/Dimensionexpert/Bills/internal/models/data"
	"github.com/Dimensionexpert/Bills/internal/validate"
)

func ParseCsv(ctx context.Context, path string) (data.ImportResult, error) {
	// Opening the CSV
	record, err := helpers.OpenCsv(path)
	if err != nil {
		return data.ImportResult{}, fmt.Errorf("opening CSV %q: %w", path, err)
	}

	// Scope and section
	section, scope, err := helpers.GetSectionScope(record)
	if err != nil {
		return data.ImportResult{}, fmt.Errorf("resolving section and scope: %w", err)
	}

	// Block code and name
	blockidx, err := helpers.GetBlockInfoIDs(record)
	if err != nil {
		return data.ImportResult{}, fmt.Errorf("getting block indices: %w", err)
	}

	blockNamenCode, err := helpers.GetBlockInfo(record, blockidx)
	if err != nil {
		return data.ImportResult{}, fmt.Errorf("getting block information: %w", err)
	}

	// Block totals
	blockSeveredAmountidx, err := helpers.GetBlockServedAmountIDs(record)
	if err != nil {
		return data.ImportResult{}, fmt.Errorf("getting block total indices: %w", err)
	}

	blockSeveredAmount, err := helpers.GetBlockServedAmount(record, blockSeveredAmountidx)
	if err != nil {
		return data.ImportResult{}, fmt.Errorf("getting block totals: %w", err)
	}

	// Cluster code and name
	clusterCodeNameidx, err := helpers.GetClusterCodeNameIDs(record)
	if err != nil {
		return data.ImportResult{}, fmt.Errorf("getting cluster indices: %w", err)
	}

	clusterNamenCode, err := helpers.GetClusterInfo(record, clusterCodeNameidx)
	if err != nil {
		return data.ImportResult{}, fmt.Errorf("getting cluster information: %w", err)
	}

	// Cluster totals
	clusterSeveredAmountidx, err := helpers.GetClusterServedAmountIDs(record)
	if err != nil {
		return data.ImportResult{}, fmt.Errorf("getting cluster total indices: %w", err)
	}

	clusterSeveredAmount, err := helpers.GetClusterServedAmount(record, clusterSeveredAmountidx)
	if err != nil {
		return data.ImportResult{}, fmt.Errorf("getting cluster totals: %w", err)
	}

	// School information
	schoolIdx, err := helpers.GetSchoolInfoIdx(record, blockNamenCode[0].BlockCode)
	if err != nil {
		return data.ImportResult{}, fmt.Errorf("getting school indices: %w", err)
	}

	schoolByClusteridx, err := helpers.SchoolsByClusterIdx(
		clusterCodeNameidx,
		clusterSeveredAmountidx,
		schoolIdx,
	)
	if err != nil {
		return data.ImportResult{}, fmt.Errorf("grouping school indices by cluster: %w", err)
	}

	schoolsByclusterInfo, err := helpers.SchoolsByClusterinfo(
		record,
		clusterNamenCode,
		schoolByClusteridx,
	)
	if err != nil {
		return data.ImportResult{}, fmt.Errorf("getting schools grouped by cluster: %w", err)
	}

	// Cluster-wise validation
	clusterWiseAmountTotal, err := validate.GetTotalAmountsCluster(schoolsByclusterInfo)
	if err != nil {
		return data.ImportResult{}, fmt.Errorf("calculating cluster totals: %w", err)
	}

	clusterOk, err := validate.ValidateClusterTotals(
		clusterSeveredAmount,
		clusterWiseAmountTotal,
	)
	if err != nil {
		return data.ImportResult{}, fmt.Errorf("validating cluster totals: %w", err)
	}

	if !clusterOk {
		return data.ImportResult{}, fmt.Errorf("cluster amount validation failed")
	}

	// Block-wise validation
	blockWiseAmountTotal, err := validate.GetTotalAmountsBlock(clusterSeveredAmount)
	if err != nil {
		return data.ImportResult{}, fmt.Errorf("calculating block totals: %w", err)
	}

	blockOk, err := validate.ValidateBlockTotals(
		blockSeveredAmount,
		blockWiseAmountTotal,
	)
	if err != nil {
		return data.ImportResult{}, fmt.Errorf("validating block totals: %w", err)
	}

	if !blockOk {
		return data.ImportResult{}, fmt.Errorf("block amount validation failed")
	}

	// Return parsed and validated data
	result := data.ImportResult{
		BlockInfo:           blockNamenCode,
		ClusterInfo:         clusterNamenCode,
		SchoolsByCluster:    schoolsByclusterInfo,
		BlockServedAmount:   blockSeveredAmount,
		ClusterServedAmount: clusterSeveredAmount,
		Scope:               scope,
		Section:             section,
	}

	return result, nil
}
