package repo

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/micronetbd/file-sync-indexer/internal/models/dbmodels"
)

type repo struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) Repo {
	return &repo{db}
}

type Repo interface {
	GetVar(ctx context.Context, key string) (val string, err error)
	SetVar(ctx context.Context, key string, val string) (res bool, err error)

	CreateClient(ctx context.Context, id, name, firstName, lastName string) (res bool, err error)
	UpdateClientStatus(ctx context.Context, ID string, status dbmodels.Status) (err error)
	ClientsByIDs(ctx context.Context, IDs []string) (res []dbmodels.Client, err error)
	GetClientsBatch(ctx context.Context, batchSize int) (res []dbmodels.Client, err error)

	CreateFile(ctx context.Context, id, vid, name, path string, size int, matterID, intakeID *string) (res bool, err error)
	UpdateFileStatus(ctx context.Context, ID, versionID string, status dbmodels.Status) (err error)
	UpdateFilePath(ctx context.Context, ID, versionID, name, path string) (err error)
	GetMatterFilesBatch(ctx context.Context, batchSize int) (res []dbmodels.FileData, err error)
	GetIntakeFilesBatch(ctx context.Context, batchSize int) (res []dbmodels.FileData, err error)

	GetIntakeByName(ctx context.Context, name string) (res dbmodels.Intake, err error)
	CreateIntakePath(ctx context.Context, id string, name string, path string) (res bool, err error)
	UpdateIntakePath(ctx context.Context, name string, path string) error
	UpdateIntakePathStatus(ctx context.Context, name string, status dbmodels.Status) (err error)
	CreateIntakeStructure(ctx context.Context, id string, name string, structure string) (res bool, err error)
	UpdateIntakeStructureStatus(ctx context.Context, name string, status dbmodels.Status) (err error)
	UpdateIntakeData(ctx context.Context, name string, caseType string, statusText string, clientID, partyID, matterID *string) (err error)
	GetIntakesPathBatch(ctx context.Context, batchSize int) (res []dbmodels.Intake, err error)
	GetIntakesStructureBatch(ctx context.Context, batchSize int) (res []dbmodels.Intake, err error)

	GetMatterByName(ctx context.Context, name string) (res dbmodels.Matter, err error)
	CreateMatterPath(ctx context.Context, id string, name string, path string) (res bool, err error)
	UpdateMatterPath(ctx context.Context, name string, path string) error
	UpdateMatterPathStatus(ctx context.Context, name string, status dbmodels.Status) (err error)
	CreateMatterStructure(ctx context.Context, id string, name string, structure string) (res bool, err error)
	UpdateMatterStructureStatus(ctx context.Context, name string, status dbmodels.Status) (err error)
	UpdateMatterData(ctx context.Context, name string, caseType string, statusText string, clientID, partyID *string) (err error)
	GetMattersPathBatch(ctx context.Context, batchSize int) (res []dbmodels.Matter, err error)
	GetMattersStructureBatch(ctx context.Context, batchSize int) (res []dbmodels.Matter, err error)

	GetClientIntakes(ctx context.Context, clientID string) (res []dbmodels.Intake, err error)
	GetClientMatters(ctx context.Context, clientID string) (res []dbmodels.Matter, err error)

	GetIntakesMoveBatch(ctx context.Context, batchSize int) (res []dbmodels.IntakeMove, err error)
}
