package database

import (
	"context"
	"database/sql"
	"embed"
	"fmt"

	"github.com/Dimensionexpert/Bills/internal/models/data"
	"github.com/Dimensionexpert/Bills/internal/validate"
)

//go:embed queries/*
var que embed.FS

func InsertMonthlyData(
	db *sql.DB,
	ctx context.Context,
	results []data.ImportResult,
	year, month int,
) error {
	// Validate inputs for all four files.
	for _, result := range results {
		if err := validate.ValidateInputs(
			result.BlockInfo,
			result.ClusterInfo,
			result.SchoolsByCluster,
			result.BlockServedAmount,
			result.ClusterServedAmount,
			year,
			month,
		); err != nil {
			return fmt.Errorf(
				"validate input for section %s, scope %s: %w",
				result.Section,
				result.Scope,
				err,
			)
		}
	}

	// Begin transaction.
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Prepare statements.

	insertBlock, err := que.ReadFile("queries/insertBlocks.sql")
	if err != nil {
		return fmt.Errorf("read insertBlocks.sql: %w", err)
	}

	blockStmt, err := tx.PrepareContext(ctx, string(insertBlock))
	if err != nil {
		return fmt.Errorf("prepare block statement: %w", err)
	}
	defer blockStmt.Close()

	insertBlockTotal, err := que.ReadFile("queries/insertBlockTotal.sql")
	if err != nil {
		return fmt.Errorf("read insertBlockTotal.sql: %w", err)
	}

	blockTotalStmt, err := tx.PrepareContext(ctx, string(insertBlockTotal))
	if err != nil {
		return fmt.Errorf("prepare block total statement: %w", err)
	}
	defer blockTotalStmt.Close()

	insertCluster, err := que.ReadFile("queries/insertCluster.sql")
	if err != nil {
		return fmt.Errorf("read insertCluster.sql: %w", err)
	}

	clusterStmt, err := tx.PrepareContext(ctx, string(insertCluster))
	if err != nil {
		return fmt.Errorf("prepare cluster statement: %w", err)
	}
	defer clusterStmt.Close()

	insertClusterTotal, err := que.ReadFile("queries/insertClusterTotal.sql")
	if err != nil {
		return fmt.Errorf("read insertClusterTotal.sql: %w", err)
	}

	clusterTotalStmt, err := tx.PrepareContext(ctx, string(insertClusterTotal))
	if err != nil {
		return fmt.Errorf("prepare cluster total statement: %w", err)
	}
	defer clusterTotalStmt.Close()

	insertSchool, err := que.ReadFile("queries/insertSchool.sql")
	if err != nil {
		return fmt.Errorf("read insertSchool.sql: %w", err)
	}

	schoolStmt, err := tx.PrepareContext(ctx, string(insertSchool))
	if err != nil {
		return fmt.Errorf("prepare school statement: %w", err)
	}
	defer schoolStmt.Close()

	insertSchoolsTotal, err := que.ReadFile("queries/insertSchoolsTotal.sql")
	if err != nil {
		return fmt.Errorf("read insertSchoolsTotal.sql: %w", err)
	}

	schoolTotalStmt, err := tx.PrepareContext(ctx, string(insertSchoolsTotal))
	if err != nil {
		return fmt.Errorf("prepare school total statement: %w", err)
	}
	defer schoolTotalStmt.Close()

	// Execute statements.
	for _, result := range results {
		// Insert block information.
		for _, block := range result.BlockInfo {
			if _, err := blockStmt.ExecContext(
				ctx,
				block.BlockCode,
				block.BlockName,
			); err != nil {
				return fmt.Errorf(
					"insert block %s (%s): %w",
					block.BlockCode,
					block.BlockName,
					err,
				)
			}
		}

		// Insert block totals.
		for i, block := range result.BlockServedAmount {
			blockCode := result.BlockInfo[i].BlockCode

			if _, err := blockTotalStmt.ExecContext(
				ctx,
				result.Scope,
				result.Section,
				year,
				month,
				blockCode,
				block.Amount,
			); err != nil {
				return fmt.Errorf(
					"insert block total for %s: %w",
					blockCode,
					err,
				)
			}
		}

		// Insert cluster information.
		for _, cluster := range result.ClusterInfo {
			if _, err := clusterStmt.ExecContext(
				ctx,
				result.BlockInfo[0].BlockCode,
				cluster.ClusterCode,
				cluster.ClusterName,
			); err != nil {
				return fmt.Errorf(
					"insert cluster %s (%s): %w",
					cluster.ClusterCode,
					cluster.ClusterName,
					err,
				)
			}
		}

		// Insert cluster totals.
		for i, cluster := range result.ClusterServedAmount {
			clusterCode := result.ClusterInfo[i].ClusterCode

			if _, err := clusterTotalStmt.ExecContext(
				ctx,
				result.Scope,
				result.Section,
				year,
				month,
				clusterCode,
				cluster.Amount,
			); err != nil {
				return fmt.Errorf(
					"insert cluster total for %s: %w",
					clusterCode,
					err,
				)
			}
		}

		// Insert school information.
		for _, cluster := range result.SchoolsByCluster {
			clusterCode := cluster.CLusterCode

			for _, school := range cluster.Schools {
				if _, err := schoolStmt.ExecContext(
					ctx,
					clusterCode,
					school.UDISECode,
					school.SchoolName,
				); err != nil {
					return fmt.Errorf(
						"insert school %s in cluster %s: %w",
						school.UDISECode,
						clusterCode,
						err,
					)
				}
			}
		}

		// Insert school totals.
		for _, cluster := range result.SchoolsByCluster {
			for _, school := range cluster.Schools {
				if _, err := schoolTotalStmt.ExecContext(
					ctx,
					result.Scope,
					result.Section,
					year,
					month,
					school.UDISECode,
					school.Amount,
				); err != nil {
					return fmt.Errorf(
						"insert school total for %s: %w",
						school.UDISECode,
						err,
					)
				}
			}
		}
	}

	// Commit transaction.
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit monthly transaction: %w", err)
	}

	return nil
}
