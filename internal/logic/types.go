package logic

import (
	"context"
	"fmt"
	"github.com/micronetbd/file-sync-indexer/internal/repo"
	"log/slog"
	"sync"
	"time"
)

type Window struct {
	// min fetch window
	Min time.Duration
	// max fetch window
	Max time.Duration
	// polling timeout
	Poll time.Duration
}

type Importer[T any] interface {
	Name() string
	Duration() Window
	Variable() string
	Store(m T) error
	Fetch(date1, date2 time.Time) ([]T, error)
}

type ImportLogic[T any] struct {
	Importer[T]
	ctx    context.Context
	db     repo.Repo
	logger *slog.Logger
}

func NewImportLogic[T any](importer Importer[T], ctx context.Context, db repo.Repo, logger *slog.Logger) *ImportLogic[T] {
	return &ImportLogic[T]{
		Importer: importer,
		ctx:      ctx,
		db:       db,
		logger:   logger,
	}
}

func (logic *ImportLogic[T]) Run() {
	ch := make(chan T)

	wg := &sync.WaitGroup{}

	wg.Add(1)
	go func() {
		defer wg.Done()

		for m := range ch {
			err := logic.Store(m)
			if err != nil {
				logic.logger.Warn(fmt.Sprintf("%s failed to store <%v>: <%v>", logic.Name(), m, err))
			}
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()

		// Last poll time
		time1 := time.Now().Truncate(time.Millisecond)
		val, err := logic.db.GetVar(logic.ctx, logic.Variable())
		if err == nil {
			time1, err = time.Parse(time.DateTime, val)
			if err != nil {
				logic.logger.Error(fmt.Sprintf("%s could not parse var %s (%s): %s", logic.Name(), logic.Variable(), val, err.Error()))
				time1 = time.Now().Truncate(time.Millisecond)
			} else {
				logic.logger.Info(fmt.Sprintf("%s read var %s: %s", logic.Name(), logic.Variable(), time1))
			}
		} else {
			logic.logger.Error(fmt.Sprintf("%s could not read var %s: %s", logic.Name(), logic.Variable(), err.Error()))
		}

		window := logic.Duration()

		ticker := time.NewTicker(window.Poll)
		defer ticker.Stop()

		logic.logger.Info(fmt.Sprintf("%s polling every %d seconds...", logic.Name(), int(window.Poll.Seconds())))

		for {
			select {
			case <-logic.ctx.Done():
				logic.logger.Info(fmt.Sprintf("%s shutting down polling...", logic.Name()))
				close(ch)
				return
			case <-ticker.C:
				// Get next time (attempt to use a max window as allowed)
				time2 := time1.Add(window.Max)
				if time2.After(time.Now()) { // it should not exceed "now" mark
					time2 = time.Now().Truncate(time.Millisecond)
				}

				// Asking for the window too short
				if time1.Add(window.Min).After(time2) {
					logic.logger.Info(fmt.Sprintln(logic.Name(), "polling...", time.Now()))
					continue
				}

				logic.logger.Info(fmt.Sprintf("%s fetching %s -> %s", logic.Name(), time1.Format(time.DateTime), time2.Format(time.DateTime)))

				// Fetch data
				items, err := logic.Fetch(time1, time2)
				if err != nil {
					logic.logger.Warn(fmt.Sprintf("%s failed to fetch <%s> -> <%s>: <%v>", logic.Name(), time1.Format(time.DateTime), time2.Format(time.DateTime), err))
					continue
				}

				// Pass the items to the consumer
				for _, item := range items {
					ch <- item
				}

				_, err = logic.db.SetVar(logic.ctx, logic.Variable(), time2.Format(time.DateTime))
				if err != nil {
					logic.logger.Warn(fmt.Sprintf("%s failed to write poll time to the database <%v>: <%v>", logic.Name(), time2.Format(time.DateTime), err))
				}
				time1 = time2
			}
		}
	}()

	logic.logger.Info(fmt.Sprintf("%s started", logic.Name()))
	wg.Wait()
	logic.logger.Info(fmt.Sprintf("%s stopped", logic.Name()))
}
