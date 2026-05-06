package poller

import (
	"fmt"
	"github.com/micronetbd/file-sync-indexer/internal/models/dbmodels"
	"github.com/micronetbd/file-sync-indexer/internal/models/sf"
	"log/slog"
)

func (this *poller) clientUpdates() {
	batch := 0

	for {
		batch++

		clients, err := this.db.GetClientsBatch(this.ctx, clientsBatchSize)
		if err != nil {
			this.logger.Warn(fmt.Sprintf("could not get clients batch: %v", err))
			break
		}

		// No more records
		if len(clients) == 0 {
			break
		}

		for _, client := range clients {
			err = this.clientUpdate(client)
			if err != nil {
				this.logger.Warn(fmt.Sprintf("could not get update related objects: %v", err), slog.String("clientID", client.ID))
			}
		}

		// Enough batches processed
		if batch >= clientsBatchCount {
			break
		}
	}
}

func (this *poller) clientUpdate(client dbmodels.Client) error {
	matters, err := this.db.GetClientMatters(this.ctx, client.ID)
	if err != nil {
		this.logger.Warn(fmt.Sprintf("could not get matters batch: %v", err), slog.String("clientID", client.ID))
		return err
	}

	intakes, err := this.db.GetClientIntakes(this.ctx, client.ID)
	if err != nil {
		this.logger.Warn(fmt.Sprintf("could not get intakes batch: %v", err), slog.String("clientID", client.ID))
		return err
	}

	clientMap := map[string]*sf.Client{}
	for _, matter := range matters {
		if matter.ClientID != nil {
			clientMap[*matter.ClientID] = nil
		}
		if matter.PartyID != nil {
			clientMap[*matter.PartyID] = nil
		}
	}
	for _, intake := range intakes {
		if intake.ClientID != nil {
			clientMap[*intake.ClientID] = nil
		}
		if intake.PartyID != nil {
			clientMap[*intake.PartyID] = nil
		}
	}

	clientIDs := make([]string, 0, len(clientMap))
	for clientID := range clientMap {
		if clientID != "" {
			clientIDs = append(clientIDs, clientID)
		}
	}

	clients, err := this.db.ClientsByIDs(this.ctx, clientIDs)
	if err != nil {
		this.logger.Warn(fmt.Sprintf("could not get clients batch: %v", err))
		return err
	}
	for _, c := range clients {
		clientMap[c.ID] = &sf.Client{
			ID:        c.ID,
			FirstName: c.FirstName,
			LastName:  c.LastName,
			Name:      c.Name,
		}
	}

	for _, matter := range matters {
		sfMatter := &sf.Matter{Name: matter.Name}

		var sfClient, sfParty *sf.Client
		if matter.ClientID != nil {
			if record, ok := clientMap[*matter.ClientID]; ok {
				sfClient = record
			}
		}
		if matter.PartyID != nil {
			if record, ok := clientMap[*matter.PartyID]; ok {
				sfParty = record
			}
		}

		matterPath, err := sf.ForMatter(sfMatter, sfClient, sfParty)
		if err != nil {
			this.logger.Warn(fmt.Sprintf("client importer path.ForMatter error: <%v>", err),
				slog.String("clientID", client.ID),
				slog.String("name", matter.Name),
			)
			return err
		}

		_, err = this.db.CreateMatterPath(this.ctx, matter.ID, matter.Name, matterPath)
		if err != nil {
			this.logger.Warn(fmt.Sprintf("could not update path for %s to %s: %v", matter.Name, matterPath, err),
				slog.String("clientID", client.ID),
				slog.String("name", matter.Name),
			)
			return err
		}
	}

	for _, intake := range intakes {
		sfIntake := &sf.Intake{Name: intake.Name}

		var sfClient, sfParty *sf.Client
		if intake.ClientID != nil {
			if record, ok := clientMap[*intake.ClientID]; ok {
				sfClient = record
			}
		}
		if intake.PartyID != nil {
			if record, ok := clientMap[*intake.PartyID]; ok {
				sfParty = record
			}
		}

		intakePath, err := sf.ForIntake(sfIntake, sfClient, sfParty)
		if err != nil {
			this.logger.Warn(fmt.Sprintf("client importer path.ForIntake error: <%v>", err),
				slog.String("clientID", client.ID),
				slog.String("name", intake.Name),
			)
			return err
		}

		_, err = this.db.CreateIntakePath(this.ctx, intake.ID, intake.Name, intakePath)
		if err != nil {
			this.logger.Warn(fmt.Sprintf("could not update path for %s to %s: %v", intake.Name, intakePath, err),
				slog.String("clientID", client.ID),
				slog.String("name", intake.Name),
			)
			return err
		}
	}

	return this.db.UpdateClientStatus(this.ctx, client.ID, dbmodels.OK)
}
