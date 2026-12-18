package database

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"time"

	"github.com/Dimensionexpert/Bills/internal/models/data"
	"github.com/Dimensionexpert/Bills/internal/validate"
)

//go:embed queries/*
var que embed.FS

func InsertIntoDB(
	db *sql.DB,
	blockNamenCode []data.Block,
	bankInfo []data.BankInfo,
	clusterNamenCode []data.Cluster,
	schoolsByclusterInfo []data.SchoolsByCluster,
	blockServedAmount, clusterServedAmount []data.Amount,
	scope, section string,
	year, month int,
) error {
	// Benchmarking the insertion:
	// Re-import (skips on conflict): 1.384061ms
	// Fresh insert: 5.792153ms
	// 5 seconds timeout is more than enough for now, as this parser only parses one file at a time.

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Validating inputs before starting the transaction.
	if err := validate.ValidateInputs(
		blockNamenCode,
		clusterNamenCode,
		schoolsByclusterInfo,
		blockServedAmount,
		clusterServedAmount,
		year,
		month,
	); err != nil {
		return fmt.Errorf("input validation failed: %w", err)
	}

	// Starting the transaction.
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf(":( failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Inserting block info.
	insertBlock, err := que.ReadFile("queries/insertBlocks.sql")
	if err != nil {
		return fmt.Errorf("failed to read insertBlocks.sql: %w", err)
	}

	blockStmt, err := tx.PrepareContext(ctx, string(insertBlock))
	if err != nil {
		return fmt.Errorf(":( failed to prepare InsertBlock statement: %w", err)
	}
	defer blockStmt.Close()

	for _, block := range blockNamenCode {
		if _, err := blockStmt.ExecContext(ctx, block.BlockCode, block.BlockName); err != nil {
			return fmt.Errorf(
				":( failed to insert blockCode %s, blockName %s: %w",
				block.BlockCode, block.BlockName, err,
			)
		}
	}

	// Inserting cluster info.
	insertCluster, err := que.ReadFile("queries/insertCluster.sql")
	if err != nil {
		return fmt.Errorf("failed to read insertCluster.sql: %w", err)
	}

	clusterStmt, err := tx.PrepareContext(ctx, string(insertCluster))
	if err != nil {
		return fmt.Errorf(":( failed to prepare InsertCluster statement: %w", err)
	}
	defer clusterStmt.Close()

	for _, cluster := range clusterNamenCode {
		// Using blockNamenCode[0].BlockCode is temporary, assuming this parser
		// will only parse one month's data for one block at a time.
		// If I ever decide to parse more than one block at a time, I'll fix this.
		if _, err := clusterStmt.ExecContext(
			ctx,
			blockNamenCode[0].BlockCode,
			cluster.ClusterCode,
			cluster.ClusterName,
		); err != nil {
			return fmt.Errorf(
				":( failed to insert clusterCode %s, clusterName %s: %w",
				cluster.ClusterCode, cluster.ClusterName, err,
			)
		}
	}

	// Inserting school info.
	insertSchool, err := que.ReadFile("queries/insertSchool.sql")
	if err != nil {
		return fmt.Errorf("failed to read insertSchool.sql: %w", err)
	}

	schoolStmt, err := tx.PrepareContext(ctx, string(insertSchool))
	if err != nil {
		return fmt.Errorf(":( failed to prepare InsertSchool statement: %w", err)
	}
	defer schoolStmt.Close()

	for _, cluster := range schoolsByclusterInfo {
		clusterCode := cluster.CLusterCode

		for _, school := range cluster.Schools {
			if _, err := schoolStmt.ExecContext(
				ctx,
				clusterCode,
				school.UDISECode,
				school.SchoolName,
			); err != nil {
				return fmt.Errorf(
					":( failed to insert clusterCode %s, schoolCode %s, schoolName %s: %w",
					clusterCode, school.UDISECode, school.SchoolName, err,
				)
			}
		}
	}

	// Using ON CONFLICT DO NOTHING for info tables, i.e. blocks, clusters, and schools,
	// assuming names rarely change. If a name changes, I'll need a DML query to update it.
	// Using ON CONFLICT DO UPDATE for report tables, i.e. block_reports, cluster_reports,
	// and school_reports, as they hold crucial information that might need more frequent updates.

	// Inserting block totals.
	insertBlockTotal, err := que.ReadFile("queries/insertBlockTotal.sql")
	if err != nil {
		return fmt.Errorf("failed to read insertBlockTotal.sql: %w", err)
	}

	blockTotalStmt, err := tx.PrepareContext(ctx, string(insertBlockTotal))
	if err != nil {
		return fmt.Errorf(":( failed to prepare BlockTotal statement: %w", err)
	}
	defer blockTotalStmt.Close()

	for i, block := range blockServedAmount {
		// No boundary check here because ValidateInputs() validates the slice lengths.
		blockCode := blockNamenCode[i].BlockCode

		if _, err := blockTotalStmt.ExecContext(
			ctx, scope, section, year, month, blockCode, block.Amount,
		); err != nil {
			return fmt.Errorf(":( failed to insert blockTotal %s: %w", blockCode, err)
		}
	}

	// Inserting cluster totals.
	insertClusterTotal, err := que.ReadFile("queries/insertClusterTotal.sql")
	if err != nil {
		return fmt.Errorf("failed to read insertClusterTotal.sql: %w", err)
	}

	clusterTotalStmt, err := tx.PrepareContext(ctx, string(insertClusterTotal))
	if err != nil {
		return fmt.Errorf(":( failed to prepare ClusterTotal statement: %w", err)
	}
	defer clusterTotalStmt.Close()

	for i, cluster := range clusterServedAmount {
		clusterCode := clusterNamenCode[i].ClusterCode

		if _, err := clusterTotalStmt.ExecContext(
			ctx, scope, section, year, month, clusterCode, cluster.Amount,
		); err != nil {
			return fmt.Errorf(":( failed to insert ClusterTotal %s: %w", clusterCode, err)
		}
	}

	// Inserting school totals.
	insertSchoolsTotal, err := que.ReadFile("queries/insertSchoolsTotal.sql")
	if err != nil {
		return fmt.Errorf("failed to read insertSchoolsTotal.sql: %w", err)
	}

	insertSchoolsStmt, err := tx.PrepareContext(ctx, string(insertSchoolsTotal))
	if err != nil {
		return fmt.Errorf(":( failed to prepare SchoolsTotal statement: %w", err)
	}
	defer insertSchoolsStmt.Close()

	for _, cluster := range schoolsByclusterInfo {
		for _, school := range cluster.Schools {
			if _, err := insertSchoolsStmt.ExecContext(
				ctx,
				scope,
				section,
				year,
				month,
				school.UDISECode,
				school.Amount,
			); err != nil {
				return fmt.Errorf(
					":( failed to insert schoolCode %s, schoolName %s: %w",
					school.UDISECode, school.SchoolName, err,
				)
			}
		}
	}

	// Committing the transaction.
	if err := tx.Commit(); err != nil {
		return fmt.Errorf(":( failed to commit transaction: %w", err)
	}

	return nil
}
