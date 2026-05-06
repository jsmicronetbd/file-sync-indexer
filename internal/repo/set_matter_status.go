package repo

import (
	"context"
	"github.com/jackc/pgx/v5"
	"github.com/micronetbd/file-sync-indexer/internal/models/dbmodels"
)

const setMatterPathStatusQuery = `
	UPDATE matters
	SET path_status = $2, updated = NOW()
	WHERE name = $1
`

const setMatterStructureStatusQuery = `
	UPDATE matters
	SET structure_status = $2, updated = NOW()
	WHERE name = $1
`

func (r *repo) setMatterStatus(ctx context.Context, name string, query string, status dbmodels.Status) (err error) {
	_, err = r.GetMatterByName(ctx, name)
	if err != nil {
		return err
	}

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

	_, err = tx.Exec(ctx, query, name, status)

	return
}

func (r *repo) UpdateMatterPathStatus(ctx context.Context, name string, status dbmodels.Status) (err error) {
	return r.setMatterStatus(ctx, name, setMatterPathStatusQuery, status)
}

func (r *repo) UpdateMatterStructureStatus(ctx context.Context, name string, status dbmodels.Status) (err error) {
	return r.setMatterStatus(ctx, name, setMatterStructureStatusQuery, status)
}
