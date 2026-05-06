package repo

import (
	"context"
	"github.com/jackc/pgx/v5"
	"log"
)

const createMatterPathQuery = `
	INSERT INTO matters(id, name, path)
	VALUES ($1, $2, $3)
	ON CONFLICT (id) DO UPDATE
  		SET
  		    updated = NOW(),
  		    path = $3,
	    	path_status = (
				CASE
	    			WHEN matters.path <> $3 AND matters.path_status <> 4
					THEN 0
					ELSE matters.path_status
				END
	    	)
	RETURNING pid
`

const createMatterStructureQuery = `
	INSERT INTO matters(id, name, path, path_status, structure)
	VALUES ($1, $2::text, CONCAT('Matters/', $2::text), 0, $3)
	ON CONFLICT (id) DO UPDATE
  		SET
  		    updated = NOW(),
  		    structure = $3,
	    	structure_status = (
				CASE
	    			WHEN matters.structure <> $3 AND matters.structure_status <> 4
					THEN 0
					ELSE matters.structure_status
				END
	    	)
	RETURNING pid
`

func (r *repo) createMatterWithField(ctx context.Context, id string, name string, query string, value string) (res bool, err error) {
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
	err = tx.QueryRow(ctx, query, id, name, value).Scan(&pid)
	res = pid > 0

	return
}

func (r *repo) CreateMatterPath(ctx context.Context, id string, name string, path string) (res bool, err error) {
	return r.createMatterWithField(ctx, id, name, createMatterPathQuery, path)
}

func (r *repo) CreateMatterStructure(ctx context.Context, id string, name string, structure string) (res bool, err error) {
	return r.createMatterWithField(ctx, id, name, createMatterStructureQuery, structure)
}

const updateMatterDataQuery = `
	UPDATE matters
	SET
	    updated = NOW(),
	    case_type = $2,
	    status_text = $3,
	    client_id = $4,
	    party_id = $5
	WHERE name = $1
`

func (r *repo) UpdateMatterData(ctx context.Context, name string, caseType string, statusText string, clientID *string, partyID *string) (err error) {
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

	_, err = tx.Exec(ctx, updateMatterDataQuery, name, caseType, statusText, clientID, partyID)

	return
}
