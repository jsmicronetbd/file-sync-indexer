package repo

import (
	"context"
	"github.com/jackc/pgx/v5"
	"github.com/micronetbd/file-sync-indexer/internal/models/dbmodels"
)

const matterFilesBatchQuery = `
SELECT 
    f.id, 
    f.vid, 
    f.name, 
    f.path, 
    m.path_actual AS parent
FROM 
    files f
JOIN 
    matters m ON m.id = f.matter_id
JOIN (
    SELECT 
        f.matter_id, 
        MIN(f.updated) AS min_updated
    FROM 
        files f
    JOIN 
        matters m ON m.id = f.matter_id
    WHERE 
        f.status IN (0, 2)
        AND m.path_status = 1
    GROUP BY 
        f.matter_id
    LIMIT 100
) subq ON subq.matter_id = f.matter_id AND subq.min_updated = f.updated
WHERE 
    f.status IN (0, 2) 
    AND m.path_status = 1
LIMIT $1
`

const intakeFilesBatchQuery = `
SELECT 
    f.id, 
    f.vid, 
    f.name, 
    f.path, 
    m.path_actual AS parent
FROM 
    files f
JOIN 
    intakes m ON m.id = f.intake_id
JOIN (
    SELECT 
        f.intake_id, 
        MIN(f.updated) AS min_updated
    FROM 
        files f
    JOIN 
        intakes m ON m.id = f.intake_id
    WHERE 
        f.status IN (0, 2)
        AND m.path_status = 1
    GROUP BY 
        f.intake_id
    LIMIT 100
) subq ON subq.intake_id = f.intake_id AND subq.min_updated = f.updated
WHERE 
    f.status IN (0, 2) 
    AND m.path_status = 1
LIMIT $1
`

func (r *repo) getFilesBatch(ctx context.Context, batchSize int, query string) (res []dbmodels.FileData, err error) {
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
	rows, err := tx.Query(ctx, query, batchSize)
	if err != nil {

		return
	}
	defer rows.Close()

	// Read query results.
	for rows.Next() {
		var file dbmodels.FileData

		if err = rows.Scan(&file.ID, &file.VersionID, &file.Name, &file.Path, &file.Parent); err != nil {
			return
		}

		// Save row
		res = append(res, file)
	}

	// Update the status
	if len(res) > 0 {
		for _, file := range res {
			_, err = tx.Exec(ctx, setFileStatusQuery, file.ID, file.VersionID, dbmodels.PENDING)
		}
	}

	return
}

func (r *repo) GetMatterFilesBatch(ctx context.Context, batchSize int) (res []dbmodels.FileData, err error) {
	return r.getFilesBatch(ctx, batchSize, matterFilesBatchQuery)
}

func (r *repo) GetIntakeFilesBatch(ctx context.Context, batchSize int) (res []dbmodels.FileData, err error) {
	return r.getFilesBatch(ctx, batchSize, intakeFilesBatchQuery)
}
