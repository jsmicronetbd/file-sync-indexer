package result

import (
	"context"
	"fmt"
	"github.com/micronetbd/file-sync-indexer/internal/repo"
	message "github.com/micronetbd/rabbitmq-golang/v3"
	"log/slog"
)

type Logic[M any] interface {
	Consume(ctx context.Context, exchangeName, queueName string) error
	Handle(ctx context.Context, data *M) error
}

type BaseLogic[T, M any] struct {
	ctx    context.Context
	db     repo.Repo
	logger *slog.Logger
	Broker message.Broker[T]
	Parser message.Parser[T, M]
}

func NewBaseLogic[T, M any](
	ctx context.Context,
	db repo.Repo,
	logger *slog.Logger,
	broker message.Broker[T],
	parser message.Parser[T, M],
) BaseLogic[T, M] {
	return BaseLogic[T, M]{
		ctx:    ctx,
		db:     db,
		logger: logger,
		Broker: broker,
		Parser: parser,
	}
}

func (this *BaseLogic[T, M]) Consume(ctx context.Context, exchangeName, queueName string, handler func(ctx context.Context, data *M) error) error {
	deliveries, err := this.Broker.Consume(ctx, exchangeName, queueName, nil)
	if err != nil {
		return err
	}

	for {
		select {
		case delivery, ok := <-deliveries:
			if !ok {
				this.logger.Warn(fmt.Sprintf("message consumption stopped in queue %s", queueName), slog.String("queueName", queueName))
				return nil
			}
			data, err := this.Parser.Parse(delivery)
			if err != nil {
				this.logger.Error(fmt.Sprintf("message parsing error in queue %s: %s, <%v>", queueName, err.Error(), message.String(delivery)), slog.String("queueName", queueName))
				continue
			}

			err = handler(this.ctx, data)
			if err != nil {
				this.logger.Error(fmt.Sprintf("message handling error in queue %s: %s, <%v>", queueName, err.Error(), message.String(delivery)), slog.String("queueName", queueName))
				continue
			}
		case <-this.ctx.Done():
			return nil
		}
	}
}
