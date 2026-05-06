package result

import (
	"context"
	"fmt"
	"github.com/micronetbd/file-sync-indexer/internal/models/dbmodels"
	"github.com/micronetbd/file-sync-indexer/internal/models/exchange"
	"github.com/micronetbd/file-sync-indexer/internal/repo"
	message "github.com/micronetbd/rabbitmq-golang/v3"
	amqp "github.com/rabbitmq/amqp091-go"
	"log/slog"
)

type FileFailureLogic struct {
	BaseLogic[amqp.Delivery, exchange.FileFailureMessage]
}

func NewFileFailureLogic(
	ctx context.Context,
	db repo.Repo,
	logger *slog.Logger,
	broker message.Broker[amqp.Delivery],
) Logic[exchange.FileFailureMessage] {
	return &FileFailureLogic{
		BaseLogic: NewBaseLogic[amqp.Delivery, exchange.FileFailureMessage](
			ctx,
			db,
			logger,
			broker,
			message.NewRabbitMQParser[exchange.FileFailureMessage](),
		),
	}
}

func (this *FileFailureLogic) Consume(ctx context.Context, exchangeName, queueName string) error {
	return this.BaseLogic.Consume(ctx, exchangeName, queueName, this.Handle)
}

func (this *FileFailureLogic) Handle(ctx context.Context, data *exchange.FileFailureMessage) error {
	if data == nil {
		return fmt.Errorf("unexpected nil exchange.FileFailureMessage message")
	}

	// Logger context
	attrs := []any{
		slog.String("fileID", data.ID),
		slog.String("versionID", data.VersionID),
	}

	var status dbmodels.Status = dbmodels.ERROR
	if data.Severity == exchange.FATAL {
		status = dbmodels.LOCKED
	}

	err := this.db.UpdateFileStatus(ctx, data.ID, data.VersionID, status)
	if err != nil {
		this.logger.Error(err.Error(), attrs...)
		return err
	}

	this.logger.Info(fmt.Sprintf("failed downloading file %s / %s", data.ID, data.VersionID), attrs...)
	return nil
}
