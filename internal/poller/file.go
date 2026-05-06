package poller

import (
	"context"
	"fmt"
	"github.com/micronetbd/file-sync-indexer/internal/models/dbmodels"
	"github.com/micronetbd/file-sync-indexer/internal/models/exchange"
	"log/slog"
)

func (this *poller) pollFiles(callback func(ctx context.Context, batchSize int) ([]dbmodels.FileData, error)) {
	batch := 0

OUTER:
	for {
		batch++

		// The callback here marks the records as pending
		files, err := callback(this.ctx, filesBatchSize)
		if err != nil {
			this.logger.Warn(fmt.Sprintf("could not get files batch: %v", err))
			break
		}

		// No more records
		if len(files) == 0 {
			break
		}

		for _, fileData := range files {
			err = this.broker.Publish(this.ctx, exchange.FileMessageExchangeName, "", exchange.FileMessage{
				ID:        fileData.ID,
				VersionID: fileData.VersionID,
				ParentDir: fileData.Parent,
				Name:      fileData.SafeName(),
				Path:      fileData.SafePath(),
				// the flag is explicitly set to true
				// any update that is requested is
				// - either a version update that requires re-download
				// - or a file name/path update that we need to handle by re-downloading the asset
				ForceDownload: true,
			})

			if err != nil {
				// Logger context
				attrs := []any{
					slog.String("ID", fileData.ID),
					slog.String("VersionID", fileData.VersionID),
					slog.String("queueName", exchange.FileMessageExchangeName),
				}

				this.logger.Warn("could not publish rabbitmq message", attrs...)

				err = this.db.UpdateFileStatus(this.ctx, fileData.ID, fileData.VersionID, dbmodels.ERROR)
				if err != nil {
					this.logger.Warn("could not update file status on error", attrs...)
					break OUTER
				}
			}
		}

		// Enough batches processed
		if batch >= filesBatchCount {
			break
		}
	}
}
