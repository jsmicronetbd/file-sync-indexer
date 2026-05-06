package repo

import (
	"context"
	"github.com/jackc/pgx/v5"
	"github.com/micronetbd/file-sync-indexer/internal/models/dbmodels"
)

const setMatterPathQuery = `
	UPDATE matters
	SET 
	    updated = NOW(),
	    path_actual = $2,
	    path_status = $3
	WHERE name = $1
`

func (r *repo) UpdateMatterPath(ctx context.Context, name string, path string) (err error) {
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

	_, err = tx.Exec(ctx, setMatterPathQuery, name, path, dbmodels.OK)

	return
}
