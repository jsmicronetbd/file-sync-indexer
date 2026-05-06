package repo

import (
	"context"
	"database/sql"
	"github.com/jackc/pgx/v5"
	"github.com/micronetbd/file-sync-indexer/internal/models/dbmodels"
)

const intakeByNameQuery = `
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
	WHERE name = $1
`

func scanIntake(row pgx.Row) (*dbmodels.Intake, error) {
	var (
		ID              string
		name            string
		caseType        sql.NullString
		clientID        sql.NullString
		partyID         sql.NullString
		matterID        sql.NullString
		path            string
		pathStatus      dbmodels.Status
		realPath        sql.NullString
		structure       sql.NullString
		structureStatus dbmodels.Status
	)

	if err := row.Scan(&ID, &name, &caseType, &clientID, &partyID, &matterID, &path, &pathStatus, &realPath, &structure, &structureStatus); err != nil {
		return nil, err
	}

	return &dbmodels.Intake{
		ID:              ID,
		Name:            name,
		CaseType:        &caseType.String,
		ClientID:        &clientID.String,
		PartyID:         &partyID.String,
		MatterID:        &matterID.String,
		Path:            path,
		PathStatus:      pathStatus,
		RealPath:        &realPath.String,
		Structure:       &structure.String,
		StructureStatus: structureStatus,
	}, nil
}

func (r *repo) GetIntakeByName(ctx context.Context, name string) (res dbmodels.Intake, err error) {
	row := r.db.QueryRow(ctx, intakeByNameQuery, name)

	ref, err := scanIntake(row)
	if err != nil {
		return
	}

	res = *ref

	return
}
