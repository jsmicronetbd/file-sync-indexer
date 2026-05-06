package poller

import (
	"fmt"
	"github.com/micronetbd/file-sync-indexer/internal/models/dbmodels"
	"github.com/micronetbd/file-sync-indexer/internal/models/exchange"
	"log/slog"
)

func (this *poller) mattersFolders() {
	batch := 0

OUTER:
	for {
		batch++

		// The callback here marks the records as pending
		matters, err := this.db.GetMattersPathBatch(this.ctx, foldersBatchSize)
		if err != nil {
			this.logger.Warn(fmt.Sprintf("could not get matters paths batch: %v", err))
			break
		}

		// No more records
		if len(matters) == 0 {
			break
		}

		for _, matter := range matters {
			// Send message
			err = this.broker.Publish(this.ctx, exchange.FolderMessageExchangeName, "", exchange.FolderMessage{
				Type:     "matter",
				Name:     matter.Name,
				Path:     matter.Path,
				RealPath: matter.RealPath,
			})
			if err != nil {
				// Logger context
				attrs := []any{
					slog.String("name", matter.Name),
					slog.String("queueName", exchange.FolderMessageExchangeName),
				}

				this.logger.Warn("could not publish rabbitmq message", attrs...)

				err = this.db.UpdateMatterPathStatus(this.ctx, matter.Name, dbmodels.ERROR)
				if err != nil {
					this.logger.Warn("could not update matter path status on error", attrs...)
					break OUTER
				}
			}
		}

		// Enough batches processed
		if batch >= foldersBatchCount {
			break
		}
	}
}

func (this *poller) intakesFolders() {
	batch := 0

OUTER:
	for {
		batch++

		// The callback here marks the records as pending
		intakes, err := this.db.GetIntakesPathBatch(this.ctx, foldersBatchSize)
		if err != nil {
			this.logger.Warn(fmt.Sprintf("could not get intakes paths batch: %v", err))
			break
		}

		// No more records
		if len(intakes) == 0 {
			break
		}

		for _, intake := range intakes {
			// Send message
			err = this.broker.Publish(this.ctx, exchange.FolderMessageExchangeName, "", exchange.FolderMessage{
				Type:     "intake",
				Name:     intake.Name,
				Path:     intake.Path,
				RealPath: intake.RealPath,
			})
			if err != nil {
				// Logger context
				attrs := []any{
					slog.String("name", intake.Name),
					slog.String("queueName", exchange.FolderMessageExchangeName),
				}

				this.logger.Warn("could not publish rabbitmq message", attrs...)

				err = this.db.UpdateIntakePathStatus(this.ctx, intake.Name, dbmodels.ERROR)
				if err != nil {
					this.logger.Warn("could not update intake path status on error", attrs...)
					break OUTER
				}
			}
		}

		// Enough batches processed
		if batch >= foldersBatchCount {
			break
		}
	}
}
