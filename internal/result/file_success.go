package result

import (
	"context"
	"fmt"
	"github.com/micronetbd/file-sync-indexer/internal/models/exchange"
	"github.com/micronetbd/file-sync-indexer/internal/repo"
	message "github.com/micronetbd/rabbitmq-golang/v3"
	amqp "github.com/rabbitmq/amqp091-go"
	"log/slog"
)

type FileSuccessLogic struct {
	BaseLogic[amqp.Delivery, exchange.FileSuccessMessage]
}

func NewFileSuccessLogic(
	ctx context.Context,
	db repo.Repo,
	logger *slog.Logger,
	broker message.Broker[amqp.Delivery],
) Logic[exchange.FileSuccessMessage] {
	return &FileSuccessLogic{
		BaseLogic: NewBaseLogic[amqp.Delivery, exchange.FileSuccessMessage](
			ctx,
			db,
			logger,
			broker,
			message.NewRabbitMQParser[exchange.FileSuccessMessage](),
		),
	}
}

func (this *FileSuccessLogic) Consume(ctx context.Context, exchangeName, queueName string) error {
	return this.BaseLogic.Consume(ctx, exchangeName, queueName, this.Handle)
}

func (this *FileSuccessLogic) Handle(ctx context.Context, data *exchange.FileSuccessMessage) error {
	if data == nil {
		return fmt.Errorf("unexpected nil exchange.FileSuccessMessage message")
	}

	// Logger context
	attrs := []any{
		slog.String("fileID", data.ID),
		slog.String("versionID", data.VersionID),
	}

	if data.Name == "" {
		err := fmt.Errorf("empty file name")
		this.logger.Error(err.Error(), attrs...)
		return err
	}

	err := this.db.UpdateFilePath(ctx, data.ID, data.VersionID, data.Name, data.Path)
	if err != nil {
		this.logger.Error(err.Error(), attrs...)
		return err
	}

	this.logger.Info(fmt.Sprintf("successfully downloaded file %s / %s", data.ID, data.VersionID), attrs...)
	return nil
}
