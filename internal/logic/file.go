package logic

import (
	"context"
	"fmt"
	"github.com/micronetbd/file-sync-indexer/internal/models/dbmodels"
	"github.com/micronetbd/file-sync-indexer/internal/models/sf"
	"github.com/micronetbd/file-sync-indexer/internal/repo"
	"github.com/micronetbd/file-sync-indexer/internal/salesforce/fetcher"
	"github.com/micronetbd/salesforce-golang"
	"log/slog"
	"time"
)

const fileLastPoll = "file_last_poll"

type FileImporter struct {
	ctx    context.Context
	db     repo.Repo
	logger *slog.Logger
	// Fetchers
	fileFetcher   fetcher.Fetcher[sf.File]
	matterFetcher fetcher.Fetcher[sf.Matter]
	intakeFetcher fetcher.Fetcher[sf.Intake]
}

func NewFileImporter(
	ctx context.Context,
	client salesforce.Client,
	db repo.Repo,
	logger *slog.Logger,
) *FileImporter {
	return &FileImporter{
		ctx:           ctx,
		db:            db,
		logger:        logger,
		fileFetcher:   fetcher.NewFile(client, ctx),
		matterFetcher: fetcher.NewMatter(client, ctx),
		intakeFetcher: fetcher.NewIntake(client, ctx),
	}
}

func (importer *FileImporter) Name() string {
	return "FileImporter"
}

func (importer *FileImporter) Variable() string {
	return fileLastPoll
}

func (importer *FileImporter) Duration() Window {
	return Window{
		Min:  5 * time.Minute,
		Max:  3 * time.Hour,
		Poll: 30 * time.Second,
	}
}

func (importer *FileImporter) Store(m dbmodels.File) error {
	_, err := importer.db.CreateFile(importer.ctx, m.ID, m.VersionID, m.Name, m.Path, m.Size, m.MatterID, m.IntakeID)
	return err
}

func (importer *FileImporter) Fetch(date1, date2 time.Time) ([]dbmodels.File, error) {
	files, err := importer.fileFetcher.ByRange(date1, date2)
	if err != nil {
		importer.logger.Warn(fmt.Sprintf("FileImport.ByRange error: <%v>", err))
		return nil, err
	}

	res := make([]dbmodels.File, 0, len(files))
	for _, file := range files {
		switch file.RelatedApiName {
		case "litify_pm__Matter__c":
			if file.RelatedID != "" {
				res = append(res, dbmodels.File{
					ID:        file.ID,
					VersionID: file.VersionID,
					Name:      file.SafeName(),
					Path:      file.SafePath(),
					Size:      file.Size,
					Status:    dbmodels.UNKNOWN,
					MatterID:  &file.RelatedID,
				})
			} else {
				importer.logger.Warn("missing related ID",
					slog.String("fileID", file.ID),
					slog.String("versionID", file.VersionID),
				)
			}
		case "litify_pm__Intake__c":
			if file.RelatedID != "" {
				res = append(res, dbmodels.File{
					ID:        file.ID,
					VersionID: file.VersionID,
					Name:      file.SafeName(),
					Path:      file.SafePath(),
					Size:      file.Size,
					Status:    dbmodels.UNKNOWN,
					IntakeID:  &file.RelatedID,
				})
			} else {
				importer.logger.Warn("missing related ID",
					slog.String("fileID", file.ID),
					slog.String("versionID", file.VersionID),
				)
			}
		}
	}

	return res, nil
}
