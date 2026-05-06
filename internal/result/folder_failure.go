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

type FolderFailureLogic struct {
	BaseLogic[amqp.Delivery, exchange.FolderFailureMessage]
}

func NewFolderFailureLogic(
	ctx context.Context,
	db repo.Repo,
	logger *slog.Logger,
	broker message.Broker[amqp.Delivery],
) Logic[exchange.FolderFailureMessage] {
	return &FolderFailureLogic{
		BaseLogic: NewBaseLogic[amqp.Delivery, exchange.FolderFailureMessage](
			ctx,
			db,
			logger,
			broker,
			message.NewRabbitMQParser[exchange.FolderFailureMessage](),
		),
	}
}

func (this *FolderFailureLogic) Consume(ctx context.Context, exchangeName, queueName string) error {
	return this.BaseLogic.Consume(ctx, exchangeName, queueName, this.Handle)
}

func (this *FolderFailureLogic) Handle(ctx context.Context, data *exchange.FolderFailureMessage) error {
	if data == nil {
		return fmt.Errorf("unexpected nil exchange.FolderFailureMessage message")
	}

	// Logger context
	attrs := []any{
		slog.String("type", data.Type),
		slog.String("name", data.Name),
	}

	var err error
	switch data.Type {
	case "intake":
		err = this.db.UpdateIntakePathStatus(ctx, data.Name, dbmodels.ERROR)
	case "matter":
		err = this.db.UpdateMatterPathStatus(ctx, data.Name, dbmodels.ERROR)
	}

	if err != nil {
		this.logger.Error(err.Error(), attrs...)
		return err
	}

	this.logger.Info(fmt.Sprintf("failed updating path for %s", data.Name), attrs...)
	return nil
}
