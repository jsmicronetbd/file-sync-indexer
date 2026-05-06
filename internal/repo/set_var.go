package repo

import (
	"context"
	"github.com/jackc/pgx/v5"
	"log"
)

const setVarQuery = `
	INSERT INTO vars(key, val)
	VALUES ($1, $2)
	ON CONFLICT (key) DO UPDATE SET val = $2
`

func (r *repo) SetVar(ctx context.Context, key string, val string) (res bool, err error) {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{
		IsoLevel: pgx.ReadCommitted,
	})
	if err != nil {
		log.Printf("Error <%v>\n", err)
		return
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		} else {
			_ = tx.Commit(ctx)
		}
	}()

	_, err = tx.Exec(ctx, setVarQuery, key, val)
	res = err != nil

	return
}
