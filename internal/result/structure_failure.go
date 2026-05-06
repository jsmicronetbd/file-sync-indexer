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

type StructureFailureLogic struct {
	BaseLogic[amqp.Delivery, exchange.StructureFailureMessage]
}

func NewStructureFailureLogic(
	ctx context.Context,
	db repo.Repo,
	logger *slog.Logger,
	broker message.Broker[amqp.Delivery],
) Logic[exchange.StructureFailureMessage] {
	return &StructureFailureLogic{
		BaseLogic: NewBaseLogic[amqp.Delivery, exchange.StructureFailureMessage](
			ctx,
			db,
			logger,
			broker,
			message.NewRabbitMQParser[exchange.StructureFailureMessage](),
		),
	}
}

func (this *StructureFailureLogic) Consume(ctx context.Context, exchangeName, queueName string) error {
	return this.BaseLogic.Consume(ctx, exchangeName, queueName, this.Handle)
}

func (this *StructureFailureLogic) Handle(ctx context.Context, data *exchange.StructureFailureMessage) error {
	if data == nil {
		return fmt.Errorf("unexpected nil exchange.StructureFailureMessage message")
	}

	// Logger context
	attrs := []any{
		slog.String("type", data.Type),
		slog.String("name", data.Name),
	}

	var err error
	switch data.Type {
	case "intake":
		err = this.db.UpdateIntakeStructureStatus(ctx, data.Name, dbmodels.ERROR)
	case "matter":
		err = this.db.UpdateMatterStructureStatus(ctx, data.Name, dbmodels.ERROR)
	}

	if err != nil {
		this.logger.Error(err.Error(), attrs...)
		return err
	}

	this.logger.Info(fmt.Sprintf("failed updating structure for %s", data.Name), attrs...)
	return nil
}
