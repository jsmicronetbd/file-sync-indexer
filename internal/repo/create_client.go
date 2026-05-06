package repo

import (
	"context"
	"github.com/jackc/pgx/v5"
	"log"
)

const createClientQuery = `
	INSERT INTO clients(id, name, first_name, last_name)
	VALUES ($1, $2, $3, $4)
	ON CONFLICT (id) DO UPDATE 
  		SET
  		    updated = NOW(),
  		    name = $2,
  		    first_name = $3, 
  		    last_name = $4,
  		    status = (
  		    	CASE 
  		    	    WHEN clients.name <> $2 OR clients.first_name <> $3 OR clients.last_name <> $4 
  		    		THEN 0
  		    		ELSE clients.status
  		        END
  		    )
	RETURNING pid
`

func (r *repo) CreateClient(ctx context.Context, id, name, firstName, lastName string) (res bool, err error) {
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

	var pid int32
	err = tx.QueryRow(ctx, createClientQuery, id, name, firstName, lastName).Scan(&pid)
	res = pid > 0

	return
}
