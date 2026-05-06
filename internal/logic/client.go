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

const clientLastPoll = "client_last_poll"

type ClientImporter struct {
	ctx    context.Context
	db     repo.Repo
	logger *slog.Logger
	// Fetchers
	clientFetcher fetcher.Fetcher[sf.Client]
}

func NewClientImporter(
	ctx context.Context,
	client salesforce.Client,
	db repo.Repo,
	logger *slog.Logger,
) *ClientImporter {
	return &ClientImporter{
		ctx:           ctx,
		db:            db,
		clientFetcher: fetcher.NewClient(client, ctx),
		logger:        logger,
	}
}

func (importer *ClientImporter) Name() string {
	return "ClientImporter"
}

func (importer *ClientImporter) Variable() string {
	return clientLastPoll
}

func (importer *ClientImporter) Duration() Window {
	return Window{
		Min:  15 * time.Minute,
		Max:  6 * time.Hour,
		Poll: 1 * time.Minute,
	}
}

func (importer *ClientImporter) Store(m dbmodels.Client) error {
	_, err := importer.db.CreateClient(importer.ctx, m.ID, m.Name, m.FirstName, m.LastName)
	return err
}

func (importer *ClientImporter) Fetch(date1, date2 time.Time) ([]dbmodels.Client, error) {
	clients, err := importer.clientFetcher.ByRange(date1, date2)
	if err != nil {
		importer.logger.Warn(fmt.Sprintf("ClientImport.ByRange error: <%v>", err))
		return nil, err
	}

	res := make([]dbmodels.Client, 0, len(clients))
	for _, client := range clients {
		res = append(res, dbmodels.Client{
			ID:        client.ID,
			Name:      client.Name,
			FirstName: client.FirstName,
			LastName:  client.LastName,
			Status:    dbmodels.UNKNOWN,
		})
	}

	return res, nil
}
