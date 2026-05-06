package repo

import (
	"context"
	"github.com/jackc/pgx/v5"
	"github.com/micronetbd/file-sync-indexer/internal/models/dbmodels"
)

const setFilePathQuery = `
	UPDATE files
	SET 
	    updated = NOW(),
	    name_actual = $3,
	    path_actual = $4,
	    status = $5
	WHERE id = $1 AND vid = $2
`

func (r *repo) UpdateFilePath(ctx context.Context, ID, versionID, name, path string) (err error) {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{
		IsoLevel: pgx.ReadCommitted,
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

	_, err = tx.Exec(ctx, setFilePathQuery, ID, versionID, name, path, dbmodels.OK)

	return
}
