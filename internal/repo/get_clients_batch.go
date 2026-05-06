package repo

import (
	"context"
	"github.com/jackc/pgx/v5"
	"github.com/micronetbd/file-sync-indexer/internal/models/dbmodels"
)

const clientsBatchQuery = `
	SELECT id, name, first_name, last_name
	FROM clients
	WHERE status = 0
	ORDER BY updated ASC
	LIMIT $1
`

const clientsBatchUpdateQuery = `
	UPDATE clients
	SET status = $2, updated = NOW()
	WHERE id = ANY($1)
`

func (r *repo) GetClientsBatch(ctx context.Context, batchSize int) (res []dbmodels.Client, err error) {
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
	rows, err := tx.Query(ctx, clientsBatchQuery, batchSize)
	if err != nil {

		return
	}
	defer rows.Close()

	clientIDs := make([]string, 0, batchSize)

	// Read query results.
	for rows.Next() {
		var client dbmodels.Client
		if err = rows.Scan(&client.ID, &client.Name, &client.FirstName, &client.LastName); err != nil {
			return
		}
		res = append(res, client)

		clientIDs = append(clientIDs, client.ID)
	}

	// Update the status
	if len(clientIDs) > 0 {
		_, err = tx.Exec(ctx, clientsBatchUpdateQuery, formatIDs(clientIDs), dbmodels.PENDING)
	}

	return
}
