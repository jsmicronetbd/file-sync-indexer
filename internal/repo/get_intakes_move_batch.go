package repo

import (
	"context"
	"github.com/jackc/pgx/v5"
	"github.com/micronetbd/file-sync-indexer/internal/models/dbmodels"
)

const intakesMoveBatchQuery = `
	SELECT
		intakes.name,
		intakes.path_actual src, 
		matters.path_actual dst
	FROM intakes
	INNER JOIN matters
		ON matters.id = intakes.matter_id 
	WHERE matter_id IS NOT NULL 
	  AND intakes.path_status = 1
	  AND matters.path_status = 1
	LIMIT $1
`

func (r *repo) GetIntakesMoveBatch(ctx context.Context, batchSize int) (res []dbmodels.IntakeMove, err error) {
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
	rows, err := tx.Query(ctx, intakesMoveBatchQuery, batchSize)
	if err != nil {
		return
	}
	defer rows.Close()

	names := make([]string, 0, batchSize)

	// Read query results.
	for rows.Next() {
		var intake dbmodels.IntakeMove
		if err = rows.Scan(&intake.Name, &intake.Path, &intake.Dest); err != nil {
			return
		}

		// Save row
		res = append(res, intake)

		names = append(names, intake.Name)
	}

	// Update the status
	if len(names) > 0 {
		_, err = tx.Exec(ctx, intakesPathBatchUpdateQuery, formatIDs(names), dbmodels.MOVING)
	}

	return
}
