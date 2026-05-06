package repo

import (
	"context"
	"database/sql"
	"github.com/jackc/pgx/v5"
	"github.com/micronetbd/file-sync-indexer/internal/models/dbmodels"
)

const matterByNameQuery = `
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
	WHERE name = $1
`

func scanMatter(row pgx.Row) (*dbmodels.Matter, error) {
	var (
		ID              string
		name            string
		caseType        sql.NullString
		clientID        sql.NullString
		partyID         sql.NullString
		path            string
		pathStatus      dbmodels.Status
		realPath        sql.NullString
		structure       sql.NullString
		structureStatus dbmodels.Status
	)

	if err := row.Scan(&ID, &name, &caseType, &clientID, &partyID, &path, &pathStatus, &realPath, &structure, &structureStatus); err != nil {
		return nil, err
	}

	return &dbmodels.Matter{
		ID:              ID,
		Name:            name,
		CaseType:        &caseType.String,
		ClientID:        &clientID.String,
		PartyID:         &partyID.String,
		Path:            path,
		PathStatus:      pathStatus,
		RealPath:        &realPath.String,
		Structure:       &structure.String,
		StructureStatus: structureStatus,
	}, nil
}

func (r *repo) GetMatterByName(ctx context.Context, name string) (res dbmodels.Matter, err error) {
	row := r.db.QueryRow(ctx, matterByNameQuery, name)

	ref, err := scanMatter(row)
	if err != nil {
		return
	}

	res = *ref

	return
}
