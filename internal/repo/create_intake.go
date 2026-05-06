package repo

import (
	"context"
	"github.com/jackc/pgx/v5"
	"log"
)

const createIntakePathQuery = `
	INSERT INTO intakes(id, name, path)
	VALUES ($1, $2, $3)
	ON CONFLICT (id) DO UPDATE
  		SET
  		    updated = NOW(),
  		    path = $3,
	    	path_status = (
				CASE
	    			WHEN intakes.path <> $3 AND intakes.path_status <> 4
					THEN 0
					ELSE intakes.path_status
				END
	    	)
	RETURNING pid
`

const createIntakeStructureQuery = `
	INSERT INTO intakes(id, name, path, path_status, structure)
	VALUES ($1, $2::text, CONCAT('Intakes - Unconverted/', $2::text), 0, $3)
	ON CONFLICT (id) DO UPDATE
  		SET
  		    updated = NOW(),
  		    structure = $3,
	    	structure_status = (
				CASE
	    			WHEN intakes.structure <> $3 AND intakes.structure_status <> 4
					THEN 0
					ELSE intakes.structure_status
				END
	    	)
	RETURNING pid
`

func (r *repo) createIntakeWithField(ctx context.Context, id string, name string, query string, value string) (res bool, err error) {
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

func (r *repo) CreateIntakePath(ctx context.Context, id string, name string, path string) (res bool, err error) {
	return r.createIntakeWithField(ctx, id, name, createIntakePathQuery, path)
}

func (r *repo) CreateIntakeStructure(ctx context.Context, id string, name string, structure string) (res bool, err error) {
	return r.createIntakeWithField(ctx, id, name, createIntakeStructureQuery, structure)
}

const updateIntakeDataQuery = `
	UPDATE intakes
	SET 
	    updated = NOW(),
	    case_type = $2,
	    status_text = $3,
	    client_id = $4,
	    party_id = $5,
	    matter_id = $6
	WHERE name = $1
`

func (r *repo) UpdateIntakeData(ctx context.Context, name string, caseType string, statusText string, clientID, partyID, matterID *string) (err error) {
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

	_, err = tx.Exec(ctx, updateIntakeDataQuery, name, caseType, statusText, clientID, partyID, matterID)

	return
}
