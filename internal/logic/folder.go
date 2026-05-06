package logic

import (
	"context"
	"fmt"
	"github.com/micronetbd/file-sync-indexer/internal/models/sf"
	"github.com/micronetbd/file-sync-indexer/internal/repo"
	"github.com/micronetbd/file-sync-indexer/internal/salesforce/fetcher"
	"github.com/micronetbd/salesforce-golang"
	"log/slog"
	"time"
)

const folderLastPoll = "folder_last_poll"

type FolderImporter struct {
	ctx    context.Context
	db     repo.Repo
	logger *slog.Logger
	// Fetchers
	folderFetcher fetcher.Fetcher[sf.Folder]
	matterFetcher fetcher.Fetcher[sf.Matter]
	intakeFetcher fetcher.Fetcher[sf.Intake]
}

func NewFolderImporter(
	ctx context.Context,
	client salesforce.Client,
	db repo.Repo,
	logger *slog.Logger,
) *FolderImporter {
	return &FolderImporter{
		ctx:           ctx,
		db:            db,
		logger:        logger,
		folderFetcher: fetcher.NewFolder(client, ctx),
		matterFetcher: fetcher.NewMatter(client, ctx),
		intakeFetcher: fetcher.NewIntake(client, ctx),
	}
}

func (importer *FolderImporter) Name() string {
	return "FolderImporter"
}

func (importer *FolderImporter) Variable() string {
	return folderLastPoll
}

func (importer *FolderImporter) Duration() Window {
	return Window{
		Min:  30 * time.Minute,
		Max:  24 * time.Hour,
		Poll: 5 * time.Minute,
	}
}

type FolderDetails struct {
	sf.Folder
	Intake *sf.Intake
	Matter *sf.Matter
}

func (importer *FolderImporter) Store(m FolderDetails) error {
	if m.Intake != nil {
		_, err := importer.db.GetIntakeByName(importer.ctx, m.Intake.Name)
		if err != nil {
			// Note: this error is "No rows found". We don't return it to not pollute the logs
			return nil
		}

		_, err = importer.db.CreateIntakeStructure(importer.ctx, m.Intake.ID, m.Intake.Name, m.Structure)
		return err
	}

	if m.Matter != nil {
		_, err := importer.db.GetMatterByName(importer.ctx, m.Matter.Name)
		if err != nil {
			// Note: this error is "No rows found". We don't return it to not pollute the logs
			return nil
		}

		_, err = importer.db.CreateMatterStructure(importer.ctx, m.Matter.ID, m.Matter.Name, m.Structure)
		return err
	}

	return nil
}

func (importer *FolderImporter) Fetch(date1, date2 time.Time) ([]FolderDetails, error) {
	folders, err := importer.folderFetcher.ByRange(date1, date2)
	if err != nil {
		importer.logger.Warn(fmt.Sprintf("FolderImport.ByRange error: <%v>", err))
		return nil, err
	}

	relatedIDs := make([]string, 0, len(folders))
	for _, folder := range folders {
		if folder.RelatedID != "" {
			relatedIDs = append(relatedIDs, folder.RelatedID)
		}
	}

	matters := map[string]*sf.Matter{}
	intakes := map[string]*sf.Intake{}
	for i := 0; i < len(relatedIDs); i += maxFetchIDs {
		chunkIDs := relatedIDs[i:min(i+maxFetchIDs, len(relatedIDs))]

		mattersChunk, err := importer.matterFetcher.ByIDs(chunkIDs)
		if err != nil {
			importer.logger.Warn(fmt.Sprintf("%s MatterFetcher.ByIDs error: <%v>", importer.Name(), err))
			return nil, err
		}
		for _, matter := range mattersChunk {
			matters[matter.ID] = &matter
		}

		intakesChunk, err := importer.intakeFetcher.ByIDs(chunkIDs)
		if err != nil {
			importer.logger.Warn(fmt.Sprintf("%s IntakeFetcher.ByIDs error: <%v>", importer.Name(), err))
			return nil, err
		}
		for _, intake := range intakesChunk {
			intakes[intake.ID] = &intake
		}
	}

	res := make([]FolderDetails, 0, len(folders))
	for _, folder := range folders {
		if folder.RelatedID != "" {
			res = append(res, FolderDetails{
				Folder: folder,
				Intake: intakes[folder.RelatedID],
				Matter: matters[folder.RelatedID],
			})
		}
	}

	return res, nil
}
