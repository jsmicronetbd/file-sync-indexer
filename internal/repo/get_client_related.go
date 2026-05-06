package repo

import (
	"context"
	"github.com/micronetbd/file-sync-indexer/internal/models/dbmodels"
)

const getClientIntakesQuery = `
	SELECT
		id,
		name,
		case_type,
		client_id,
		party_id,
		matter_id,
	    path,
	    path_status,
	    path_actual,
	    structure,
	    structure_status
	FROM intakes
	WHERE client_id = $1 OR party_id = $1
`

const getClientMattersQuery = `
	SELECT
		id,
		name,
		case_type,
		client_id,
		party_id,
	    path,
	    path_status,
	    path_actual,
	    structure,
	    structure_status
	FROM matters
	WHERE client_id = $1 OR party_id = $1
`

func (r *repo) GetClientIntakes(ctx context.Context, clientID string) ([]dbmodels.Intake, error) {
	// Fetch.
	rows, err := r.db.Query(ctx, getClientIntakesQuery, clientID)
	if err != nil {
		return []dbmodels.Intake{}, err
	}
	defer rows.Close()

	res := []dbmodels.Intake{}

	// Read query results.
	for rows.Next() {
		ref, err := scanIntake(rows)
		if err != nil {
			return []dbmodels.Intake{}, err
		}

		// Save row
		res = append(res, *ref)
	}

	return res, err
}

func (r *repo) GetClientMatters(ctx context.Context, clientID string) ([]dbmodels.Matter, error) {
	// Fetch.
	rows, err := r.db.Query(ctx, getClientMattersQuery, clientID)
	if err != nil {
		return []dbmodels.Matter{}, err
	}
	defer rows.Close()

	res := []dbmodels.Matter{}

	// Read query results.
	for rows.Next() {
		ref, err := scanMatter(rows)
		if err != nil {
			return []dbmodels.Matter{}, err
		}

		// Save row
		res = append(res, *ref)
	}

	return res, err
}
