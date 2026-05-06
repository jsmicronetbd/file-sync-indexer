package repo

import (
	"context"
	"database/sql"
	"github.com/jackc/pgx/v5"
	"github.com/micronetbd/file-sync-indexer/internal/models/dbmodels"
)

const intakesPathBatchQuery = `
	SELECT
	    id,
		name,
	    path,
	    path_actual
	FROM intakes
	WHERE path_status IN (0, 2)
	  AND COALESCE(path_actual, '') = ''
	ORDER BY updated ASC
	LIMIT $1
`

const intakesPathBatchUpdateQuery = `
	UPDATE intakes
	SET path_status = $2, updated = NOW()
	WHERE name = ANY($1)
`

func scanIntakePathBatchItem(row pgx.Row) (*dbmodels.Intake, error) {
	var (
		ID       string
		name     string
		path     string
		realPath sql.NullString
	)

	if err := row.Scan(&ID, &name, &path, &realPath); err != nil {
		return nil, err
	}

	return &dbmodels.Intake{
		ID:       ID,
		Name:     name,
		Path:     path,
		RealPath: &realPath.String,
	}, nil
}

func (r *repo) GetIntakesPathBatch(ctx context.Context, batchSize int) (res []dbmodels.Intake, err error) {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{
		IsoLevel: pgx.RepeatableRead,
	})
	if err != nil {
		return
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		} else {
			_ = tx.Commit(ctx)
		}
	}()

	// Fetch.
	rows, err := tx.Query(ctx, intakesPathBatchQuery, batchSize)
	if err != nil {

		return
	}
	defer rows.Close()

	names := make([]string, 0, batchSize)

	// Read query results.
	for rows.Next() {
		intake, err := scanIntakePathBatchItem(rows)
		if err != nil {
			return res, err
		}

		// Save row
		res = append(res, *intake)

		names = append(names, intake.Name)
	}

	// Update the status
	if len(names) > 0 {
		_, err = tx.Exec(ctx, intakesPathBatchUpdateQuery, formatIDs(names), dbmodels.PENDING)
	}

	return
}

const intakesStructureBatchQuery = `
	SELECT
	    id,
		name,
		path_actual,
	    structure
	FROM intakes
	WHERE path_status = 1 
	  AND structure_status IN (0, 2)
	ORDER BY updated ASC
	LIMIT $1
`

const intakesStructureBatchUpdateQuery = `
	UPDATE intakes
	SET structure_status = $2, updated = NOW()
	WHERE name = ANY($1)
`

func scanIntakeStructureBatchItem(row pgx.Row) (*dbmodels.Intake, error) {
	var (
		ID        string
		name      string
		path      string
		structure sql.NullString
	)

	if err := row.Scan(&ID, &name, &path, &structure); err != nil {
		return nil, err
	}

	return &dbmodels.Intake{
		ID:       ID,
		Name:     name,
		Path:     path,
		RealPath: &structure.String,
	}, nil
}

func (r *repo) GetIntakesStructureBatch(ctx context.Context, batchSize int) (res []dbmodels.Intake, err error) {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{
		IsoLevel: pgx.RepeatableRead,
	})
	if err != nil {
		return
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		} else {
			_ = tx.Commit(ctx)
		}
	}()

	// Fetch.
	rows, err := tx.Query(ctx, intakesStructureBatchQuery, batchSize)
	if err != nil {

		return
	}
	defer rows.Close()

	names := make([]string, 0, batchSize)

	// Read query results.
	for rows.Next() {
		intake, err := scanIntakeStructureBatchItem(rows)
		if err != nil {
			return res, err
		}

		// Save row
		res = append(res, *intake)

		names = append(names, intake.Name)
	}

	// Update the status
	if len(names) > 0 {
		_, err = tx.Exec(ctx, intakesStructureBatchUpdateQuery, formatIDs(names), dbmodels.PENDING)
	}

	return
}
