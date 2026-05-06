package repo

import (
	"context"
	"github.com/jackc/pgx/v5"
	"log"
)

// @todo coalesce matter_id on conflict
const createFileQuery = `
	INSERT INTO files(id, vid, name, path, size, matter_id, intake_id)
	VALUES ($1, $2, $3, $4, $5::bigint, $6, $7)
	ON CONFLICT (id, vid) DO UPDATE 
  		SET
  		    updated = NOW(),
  		    name = $3,
  		    path = $4, 
  		    size = $5::bigint, 
  		    matter_id = $6,
  		    intake_id = $7,
  		    status = (
  		    	CASE 
  		    	    WHEN files.vid <> $2 OR files.name <> $3 OR files.path <> $4
  		    		THEN 0
  		    		ELSE files.status
  		        END
  		    )
	RETURNING pid
`

func (r *repo) CreateFile(ctx context.Context, id, vid, name, path string, size int, matterID, intakeID *string) (res bool, err error) {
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
	err = tx.QueryRow(ctx, createFileQuery, id, vid, name, path, size, matterID, intakeID).Scan(&pid)
	res = pid > 0

	return
}
