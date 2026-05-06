package poller

import (
	"fmt"
	"github.com/micronetbd/file-sync-indexer/internal/models/dbmodels"
	"github.com/micronetbd/file-sync-indexer/internal/models/exchange"
	"log/slog"
)

func (this *poller) intakeMoves() {
	batch := 0

OUTER:
	for {
		batch++

		intakes, err := this.db.GetIntakesMoveBatch(this.ctx, intakeMovesBatchSize)
		if err != nil {
			this.logger.Warn(fmt.Sprintf("could not get intake moves batch: %v", err))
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
				Path:     intake.Dest + "/Intake/" + intake.Name,
				RealPath: &intake.Path,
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
		if batch >= intakeMovesBatchCount {
			break
		}
	}
}
