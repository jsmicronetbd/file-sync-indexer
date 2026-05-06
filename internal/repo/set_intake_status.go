package repo

import (
	"context"
	"github.com/jackc/pgx/v5"
	"github.com/micronetbd/file-sync-indexer/internal/models/dbmodels"
)

const setIntakePathStatusQuery = `
	UPDATE intakes
	SET path_status = $2, updated = NOW()
	WHERE name = $1
`

const setIntakeStructureStatusQuery = `
	UPDATE intakes
	SET structure_status = $2, updated = NOW()
	WHERE name = $1
`

func (r *repo) setIntakeStatus(ctx context.Context, name string, query string, status dbmodels.Status) (err error) {
	_, err = r.GetIntakeByName(ctx, name)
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

func (r *repo) UpdateIntakePathStatus(ctx context.Context, name string, status dbmodels.Status) (err error) {
	return r.setIntakeStatus(ctx, name, setIntakePathStatusQuery, status)
}

func (r *repo) UpdateIntakeStructureStatus(ctx context.Context, name string, status dbmodels.Status) (err error) {
	return r.setIntakeStatus(ctx, name, setIntakeStructureStatusQuery, status)
}
