package poller

import (
	"fmt"
	"github.com/micronetbd/file-sync-indexer/internal/models/dbmodels"
	"github.com/micronetbd/file-sync-indexer/internal/models/exchange"
	"github.com/micronetbd/file-sync-indexer/internal/models/sf"
	"log/slog"
)

func parseStructure(structure *string) ([]sf.FolderStructureItem, dbmodels.Status) {
	if structure == nil {
		return []sf.FolderStructureItem{}, dbmodels.OK
	}

	var status dbmodels.Status

	res, err := sf.ParseStructure(*structure)
	if err != nil {
		status = dbmodels.LOCKED
	} else if len(res) == 0 {
		status = dbmodels.OK
	} else {
		status = dbmodels.PENDING
	}

	return res, status

}

func (this *poller) mattersStructures() {
	batch := 0

OUTER:
	for {
		batch++

		// The callback here marks the records as pending
		matters, err := this.db.GetMattersStructureBatch(this.ctx, structuresBatchSize)
		if err != nil {
			this.logger.Warn(fmt.Sprintf("could not get matters structures batch: %v", err))
			break
		}

		// No more records
		if len(matters) == 0 {
			break
		}

		for _, matter := range matters {
			// Logger context
			attrs := []any{
				slog.String("name", matter.Name),
				slog.String("queueName", exchange.StructureMessageExchangeName),
			}

			structure, status := parseStructure(matter.Structure)
			if status == dbmodels.PENDING {
				// Send message
				err = this.broker.Publish(this.ctx, exchange.StructureMessageExchangeName, "", exchange.StructureMessage{
					Type:      "matter",
					Name:      matter.Name,
					Path:      matter.Path,
					Structure: structure,
				})

				if err != nil {
					this.logger.Warn("could not publish rabbitmq message", attrs...)
					status = dbmodels.ERROR
				}
			}

			if status != dbmodels.PENDING {
				err = this.db.UpdateMatterStructureStatus(this.ctx, matter.Name, status)
				if err != nil {
					this.logger.Warn("could not update matter structure status on error", attrs...)
					break OUTER
				}
			}
		}

		// Enough batches processed
		if batch >= structuresBatchCount {
			break
		}
	}
}

func (this *poller) intakesStructures() {
	batch := 0

OUTER:
	for {
		batch++

		// The callback here marks the records as pending
		intakes, err := this.db.GetIntakesStructureBatch(this.ctx, structuresBatchSize)
		if err != nil {
			this.logger.Warn(fmt.Sprintf("could not get intakes structures batch: %v", err))
			break
		}

		// No more records
		if len(intakes) == 0 {
			break
		}

		for _, intake := range intakes {
			// Logger context
			attrs := []any{
				slog.String("name", intake.Name),
				slog.String("queueName", exchange.StructureMessageExchangeName),
			}

			structure, status := parseStructure(intake.Structure)
			if status == dbmodels.PENDING {
				// Send message
				err = this.broker.Publish(this.ctx, exchange.StructureMessageExchangeName, "", exchange.StructureMessage{
					Type:      "intake",
					Name:      intake.Name,
					Path:      intake.Path,
					Structure: structure,
				})

				if err != nil {
					this.logger.Warn("could not publish rabbitmq message", attrs...)
					status = dbmodels.ERROR
				}
			}

			if status != dbmodels.PENDING {
				err = this.db.UpdateIntakeStructureStatus(this.ctx, intake.Name, status)
				if err != nil {
					this.logger.Warn("could not update intake structure status on error", attrs...)
					break OUTER
				}
			}
		}

		// Enough batches processed
		if batch >= structuresBatchCount {
			break
		}
	}
}
