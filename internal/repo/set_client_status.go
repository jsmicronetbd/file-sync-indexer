package repo

import (
	"context"
	"github.com/jackc/pgx/v5"
	"github.com/micronetbd/file-sync-indexer/internal/models/dbmodels"
)

const setClientStatusQuery = `
	UPDATE clients
	SET status = $2, updated = NOW()
	WHERE id = $1
`

func (r *repo) UpdateClientStatus(ctx context.Context, ID string, status dbmodels.Status) (err error) {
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

	_, err = tx.Exec(ctx, setClientStatusQuery, ID, status)

	return
}
