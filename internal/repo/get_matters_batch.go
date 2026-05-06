package repo

import (
	"context"
	"database/sql"
	"github.com/jackc/pgx/v5"
	"github.com/micronetbd/file-sync-indexer/internal/models/dbmodels"
)

const mattersPathBatchQuery = `
	SELECT
	    id,
		name,
	    path,
	    path_actual
	FROM matters
	WHERE path_status IN (0, 2)
	  AND COALESCE(path_actual, '') = ''
	ORDER BY updated ASC	
	LIMIT $1
`

const mattersPathBatchUpdateQuery = `
	UPDATE matters
	SET path_status = $2, updated = NOW()
	WHERE name = ANY($1)
`

func scanMatterPathBatchItem(row pgx.Row) (*dbmodels.Matter, error) {
	var (
		ID       string
		name     string
		path     string
		realPath sql.NullString
	)

	if err := row.Scan(&ID, &name, &path, &realPath); err != nil {
		return nil, err
	}

	return &dbmodels.Matter{
		ID:       ID,
		Name:     name,
		Path:     path,
		RealPath: &realPath.String,
	}, nil
}

func (r *repo) GetMattersPathBatch(ctx context.Context, batchSize int) (res []dbmodels.Matter, err error) {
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
	rows, err := tx.Query(ctx, mattersPathBatchQuery, batchSize)
	if err != nil {

		return
	}
	defer rows.Close()

	names := make([]string, 0, batchSize)

	// Read query results.
	for rows.Next() {
		matter, err := scanMatterPathBatchItem(rows)
		if err != nil {
			return res, err
		}

		// Save row
		res = append(res, *matter)

		names = append(names, matter.Name)
	}

	// Update the status
	if len(names) > 0 {
		_, err = tx.Exec(ctx, mattersPathBatchUpdateQuery, formatIDs(names), dbmodels.PENDING)
	}

	return
}

const mattersStructureBatchQuery = `
	SELECT
	    id,
		name,
		path_actual,
	    structure
	FROM matters
	WHERE path_status = 1 
	  AND structure_status IN (0, 2)
	ORDER BY updated ASC
	LIMIT $1
`

const mattersStructureBatchUpdateQuery = `
	UPDATE matters
	SET structure_status = $2, updated = NOW()
	WHERE name = ANY($1)
`

func scanMatterStructureBatchItem(row pgx.Row) (*dbmodels.Matter, error) {
	var (
		ID        string
		name      string
		path      string
		structure sql.NullString
	)

	if err := row.Scan(&ID, &name, &path, &structure); err != nil {
		return nil, err
	}

	return &dbmodels.Matter{
		ID:       ID,
		Name:     name,
		Path:     path,
		RealPath: &structure.String,
	}, nil
}

func (r *repo) GetMattersStructureBatch(ctx context.Context, batchSize int) (res []dbmodels.Matter, err error) {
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
	rows, err := tx.Query(ctx, mattersStructureBatchQuery, batchSize)
	if err != nil {

		return
	}
	defer rows.Close()

	names := make([]string, 0, batchSize)

	// Read query results.
	for rows.Next() {
		matter, err := scanMatterStructureBatchItem(rows)
		if err != nil {
			return res, err
		}

		// Save row
		res = append(res, *matter)

		names = append(names, matter.Name)
	}

	// Update the status
	if len(names) > 0 {
		_, err = tx.Exec(ctx, mattersStructureBatchUpdateQuery, formatIDs(names), dbmodels.PENDING)
	}

	return
}
