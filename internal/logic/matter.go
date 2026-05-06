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

const matterLastPoll = "matter_last_poll"

type MatterImporter struct {
	ctx    context.Context
	db     repo.Repo
	logger *slog.Logger
	// Fetchers
	matterFetcher fetcher.Fetcher[sf.Matter]
	clientFetcher fetcher.Fetcher[sf.Client]
	roleFetcher   fetcher.Fetcher[sf.MatterRole]
}

func NewMatterImporter(
	ctx context.Context,
	client salesforce.Client,
	db repo.Repo,
	logger *slog.Logger,
) *MatterImporter {
	return &MatterImporter{
		ctx:           ctx,
		db:            db,
		logger:        logger,
		matterFetcher: fetcher.NewMatter(client, ctx),
		clientFetcher: fetcher.NewClient(client, ctx),
		roleFetcher:   fetcher.NewMatterRole(client, ctx),
	}
}

func (importer *MatterImporter) Name() string {
	return "MatterImporter"
}

func (importer *MatterImporter) Variable() string {
	return matterLastPoll
}

func (importer *MatterImporter) Duration() Window {
	return Window{
		Min:  5 * time.Minute,
		Max:  6 * time.Hour,
		Poll: 1 * time.Minute,
	}
}

func (importer *MatterImporter) Store(m MatterDetails) error {
	var clientID, partyID *string

	// Store client and party
	if m.Client != nil {
		clientID = &m.Client.ID

		_, err := importer.db.CreateClient(importer.ctx, m.Client.ID, m.Client.Name, m.Client.FirstName, m.Client.LastName)
		if err != nil {
			importer.logger.Warn("could not create client", slog.String("clientID", m.Client.ID))
		}
	}
	if m.Party != nil {
		partyID = &m.Party.ID

		_, err := importer.db.CreateClient(importer.ctx, m.Party.ID, m.Party.Name, m.Party.FirstName, m.Party.LastName)
		if err != nil {
			importer.logger.Warn("could not create client", slog.String("clientID", m.Party.ID))
		}
	}

	matterPath, err := sf.ForMatter(&m.Matter, m.Client, m.Party)
	if err != nil {
		importer.logger.Warn(fmt.Sprintf("%s path.ForMatter error: <%v>", importer.Name(), err))
		return err
	}

	_, err = importer.db.CreateMatterPath(importer.ctx, m.ID, m.Name, matterPath)
	if err != nil {
		return err
	}

	err = importer.db.UpdateMatterData(importer.ctx, m.Name, m.CaseType, m.StatusText, clientID, partyID)
	return err
}

type MatterDetails struct {
	sf.Matter
	Client *sf.Client
	Party  *sf.Client
}

func (importer *MatterImporter) Fetch(date1, date2 time.Time) ([]MatterDetails, error) {
	matters, err := importer.matterFetcher.ByRange(date1, date2)
	if err != nil {
		importer.logger.Warn(fmt.Sprintf("MatterImport.ByRange error: <%v>", err))
		return nil, err
	}

	// Collect roles
	matterIDs := make([]string, 0, len(matters))
	for _, m := range matters {
		matterIDs = append(matterIDs, m.ID)
	}

	// Fetch roles
	roles := make([]sf.MatterRole, 0, len(matterIDs))
	for i := 0; i < len(matterIDs); i += maxFetchIDs {
		chunk, err := importer.roleFetcher.ByIDs(matterIDs[i:min(i+maxFetchIDs, len(matterIDs))])
		if err != nil {
			importer.logger.Warn(fmt.Sprintf("%s MatterRole.ByIDs error: <%v>", importer.Name(), err))
			return nil, err
		}

		roles = append(roles, chunk...)
	}

	// Convert to map (MatterID -> PatientID)
	rolesMap := map[string]string{}
	for _, r := range roles {
		rolesMap[r.RelatedID] = r.ID
	}

	// Collect all client ids
	clientIDs := make([]string, 0, len(matters)+len(roles))
	for _, r := range roles {
		clientIDs = append(clientIDs, r.ID)
	}
	for _, m := range matters {
		if m.ClientID != "" {
			clientIDs = append(clientIDs, m.ClientID)
		}
	}

	// Fetch the clients
	clients := make([]sf.Client, 0, len(clientIDs))
	for i := 0; i < len(clientIDs); i += maxFetchIDs {
		chunk, err := importer.clientFetcher.ByIDs(clientIDs[i:min(i+maxFetchIDs, len(clientIDs))])
		if err != nil {
			importer.logger.Warn(fmt.Sprintf("%s Client.ByIDs error: <%v>", importer.Name(), err))
			return nil, err
		}

		clients = append(clients, chunk...)
	}

	// Convert to map
	clientMap := map[string]*sf.Client{}
	for _, c := range clients {
		clientMap[c.ID] = &c
	}

	res := make([]MatterDetails, 0, len(matters))
	for _, m := range matters {
		var c, p *sf.Client
		if m.IsPipArb() {
			p = clientMap[m.ClientID]
			c = clientMap[rolesMap[m.ID]]
		} else {
			c = clientMap[m.ClientID]
		}

		res = append(res, MatterDetails{
			Matter: m,
			Client: c,
			Party:  p,
		})
	}

	return res, nil
}
