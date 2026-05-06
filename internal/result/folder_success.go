package result

import (
	"context"
	"fmt"
	"github.com/micronetbd/file-sync-indexer/internal/models/exchange"
	"github.com/micronetbd/file-sync-indexer/internal/repo"
	message "github.com/micronetbd/rabbitmq-golang/v3"
	"github.com/micronetbd/salesforce-golang"
	amqp "github.com/rabbitmq/amqp091-go"
	"log/slog"
)

type FolderSuccessLogic struct {
	BaseLogic[amqp.Delivery, exchange.FolderSuccessMessage]
	client salesforce.Client
}

func NewFolderSuccessLogic(
	ctx context.Context,
	db repo.Repo,
	logger *slog.Logger,
	broker message.Broker[amqp.Delivery],
	client salesforce.Client,
) Logic[exchange.FolderSuccessMessage] {
	return &FolderSuccessLogic{
		BaseLogic: NewBaseLogic[amqp.Delivery, exchange.FolderSuccessMessage](
			ctx,
			db,
			logger,
			broker,
			message.NewRabbitMQParser[exchange.FolderSuccessMessage](),
		),
		client: client,
	}
}

func (this *FolderSuccessLogic) Consume(ctx context.Context, exchangeName, queueName string) error {
	return this.BaseLogic.Consume(ctx, exchangeName, queueName, this.Handle)
}

type MatterFolderUpdate struct {
	Name   string `json:"name"`
	Folder string `json:"folder"`
}

func (this *FolderSuccessLogic) Handle(ctx context.Context, data *exchange.FolderSuccessMessage) error {
	if data == nil {
		return fmt.Errorf("unexpected nil exchange.FolderSuccessMessage message")
	}

	// Logger context
	attrs := []any{
		slog.String("type", data.Type),
		slog.String("name", data.Name),
		slog.String("path", data.Path),
	}

	if data.Path == "" {
		err := fmt.Errorf("empty path")
		this.logger.Error(err.Error(), attrs...)
		return err
	}

	var err error
	switch data.Type {
	case "intake":
		// @todo handle intake moves - should go to status LOCKED
		err = this.db.UpdateIntakePath(ctx, data.Name, data.Path)
	case "matter":
		err = this.db.UpdateMatterPath(ctx, data.Name, data.Path)
		if err == nil {
			_, err = this.client.Post(ctx, "/api/matter/folder", MatterFolderUpdate{
				Name:   data.Name,
				Folder: "L:/" + data.Path,
			})
			if err == nil {
				this.logger.Info("successfully updated matter folder on salesforce", attrs...)
			}
		}
	}

	if err != nil {
		this.logger.Error(err.Error(), attrs...)
		return err
	}

	this.logger.Info(fmt.Sprintf("successfully updated path %s for %s", data.Path, data.Name), attrs...)
	return nil
}
