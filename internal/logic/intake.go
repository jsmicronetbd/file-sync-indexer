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

const intakeLastPoll = "intake_last_poll"

type IntakeImporter struct {
	ctx    context.Context
	db     repo.Repo
	logger *slog.Logger
	// Fetchers
	intakeFetcher fetcher.Fetcher[sf.Intake]
	clientFetcher fetcher.Fetcher[sf.Client]
	roleFetcher   fetcher.Fetcher[sf.IntakeRole]
}

func NewIntakeImporter(
	ctx context.Context,
	client salesforce.Client,
	db repo.Repo,
	logger *slog.Logger,
) *IntakeImporter {
	return &IntakeImporter{
		ctx:           ctx,
		db:            db,
		logger:        logger,
		intakeFetcher: fetcher.NewIntake(client, ctx),
		clientFetcher: fetcher.NewClient(client, ctx),
		roleFetcher:   fetcher.NewIntakeRole(client, ctx),
	}
}

func (importer *IntakeImporter) Name() string {
	return "IntakeImporter"
}

func (importer *IntakeImporter) Variable() string {
	return intakeLastPoll
}

func (importer *IntakeImporter) Duration() Window {
	return Window{
		Min:  5 * time.Minute,
		Max:  6 * time.Hour,
		Poll: 1 * time.Minute,
	}
}

func (importer *IntakeImporter) Store(m IntakeDetails) error {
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

	intakePath, err := sf.ForIntake(&m.Intake, m.Client, m.Party)
	if err != nil {
		importer.logger.Warn(fmt.Sprintf("%s path.ForIntake error: <%v>", importer.Name(), err))
		return err
	}

	_, err = importer.db.CreateIntakePath(importer.ctx, m.ID, m.Name, intakePath)
	if err != nil {
		return err
	}

	var matterID *string
	if m.MatterID != "" {
		matterID = &m.MatterID
	}

	err = importer.db.UpdateIntakeData(importer.ctx, m.Name, m.CaseType, m.StatusText, clientID, partyID, matterID)
	return err
}

type IntakeDetails struct {
	sf.Intake
	Client *sf.Client
	Party  *sf.Client
}

func (importer *IntakeImporter) Fetch(date1, date2 time.Time) ([]IntakeDetails, error) {
	intakes, err := importer.intakeFetcher.ByRange(date1, date2)
	if err != nil {
		importer.logger.Warn(fmt.Sprintf("IntakeImport.ByRange error: <%v>", err))
		return nil, err
	}

	// Collect roles
	intakeIDs := make([]string, 0, len(intakes))
	for _, m := range intakes {
		intakeIDs = append(intakeIDs, m.ID)
	}

	// Fetch roles
	roles := make([]sf.IntakeRole, 0, len(intakeIDs))
	for i := 0; i < len(intakeIDs); i += maxFetchIDs {
		chunk, err := importer.roleFetcher.ByIDs(intakeIDs[i:min(i+maxFetchIDs, len(intakeIDs))])
		if err != nil {
			importer.logger.Warn(fmt.Sprintf("%s IntakeRole.ByIDs error: <%v>", importer.Name(), err))
			return nil, err
		}

		roles = append(roles, chunk...)
	}

	// Convert to map (IntakeID -> PatientID)
	rolesMap := map[string]string{}
	for _, r := range roles {
		rolesMap[r.RelatedID] = r.ID
	}

	// Collect all client ids
	clientIDs := make([]string, 0, len(intakes)+len(roles))
	for _, r := range roles {
		clientIDs = append(clientIDs, r.ID)
	}
	for _, m := range intakes {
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

	res := make([]IntakeDetails, 0, len(intakes))
	for _, m := range intakes {
		var c, p *sf.Client
		if m.IsPipArb() {
			p = clientMap[m.ClientID]
			c = clientMap[rolesMap[m.ID]]
		} else {
			c = clientMap[m.ClientID]
		}

		res = append(res, IntakeDetails{
			Intake: m,
			Client: c,
			Party:  p,
		})
	}

	return res, nil
}
