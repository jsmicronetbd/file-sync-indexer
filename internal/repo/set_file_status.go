package repo

import (
	"context"
	"github.com/jackc/pgx/v5"
	"github.com/micronetbd/file-sync-indexer/internal/models/dbmodels"
)

const setFileStatusQuery = `
	UPDATE files
	SET status = $3, updated = NOW()
	WHERE id = $1 AND vid = $2
`

func (r *repo) UpdateFileStatus(ctx context.Context, ID, versionID string, status dbmodels.Status) (err error) {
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

	_, err = tx.Exec(ctx, setFileStatusQuery, ID, versionID, status)

	return
}
