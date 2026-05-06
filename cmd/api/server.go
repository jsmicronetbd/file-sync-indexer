package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/micronetbd/file-sync-indexer/internal/config"
	"github.com/micronetbd/file-sync-indexer/internal/db"
	"github.com/micronetbd/file-sync-indexer/internal/logic"
	"github.com/micronetbd/file-sync-indexer/internal/models/dbmodels"
	"github.com/micronetbd/file-sync-indexer/internal/models/exchange"
	"github.com/micronetbd/file-sync-indexer/internal/poller"
	"github.com/micronetbd/file-sync-indexer/internal/repo"
	"github.com/micronetbd/file-sync-indexer/internal/result"
	loggerGolang "github.com/micronetbd/logger-golang"
	message "github.com/micronetbd/rabbitmq-golang/v3"
	"github.com/micronetbd/salesforce-golang"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
)

func main() {
	cfg := config.GetConfigFromEnv()

	// DB Migrations.
	db.Migrate()

	// Context
	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Wait group.
	wg := &sync.WaitGroup{}

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
		log.Printf("Received signal <%v>, attempting graceful shutdown", <-sigCh)

		// Cancel the context
		cancel()
	}()

	conn, err := db.New(ctx, cfg)
	if err != nil {
		fmt.Println("Could not connect to the database", conn)
		log.Fatal(err)
	}

	database := repo.New(conn)

	// Salesforce client
	sf := salesforce.NewClient(&cfg.Salesforce)

	// Set up OpenTelemetry.
	shutdown, err := loggerGolang.SetupOTelSDK(ctx, cfg.Logger)
	if err != nil {
		panic(err)
	}

	// Handle shutdown properly so nothing leaks.
	defer func() {
		fmt.Println("Telemetry is shutting down...")
		err = errors.Join(err, shutdown(context.Background()))
		fmt.Println("Telemetry is shut down!")
	}()

	// Create logger (wraps *slog.Logger).
	logger := loggerGolang.NewLogger()

	// RabbitMQ
	broker, err := message.NewRabbitMQ(cfg.RabbitMQ, logger)
	defer func() {
		broker.Close()
	}()
	if err != nil {
		panic(fmt.Sprintf("failed to connect to RabbitMQ: %s", err))
	}

	logger.Info("Running server...")

	onError := func(err error) {
		err = fmt.Errorf("exiting the application with error: %v", err)
		logger.Error(err.Error())
		cancel()
	}

	// Clients consumption
	wg.Add(1)
	go func() {
		defer wg.Done()

		if !cfg.Flags.IsEnabled(config.FLAG_CLIENTS_IMPORT) {
			return
		}

		importer := logic.NewClientImporter(ctx, sf, database, logger)
		im := logic.NewImportLogic[dbmodels.Client](importer, ctx, database, logger)
		im.Run()

		fmt.Println("Client imports goroutine is shutting down")
	}()

	// Matters consumption
	wg.Add(1)
	go func() {
		defer wg.Done()

		if !cfg.Flags.IsEnabled(config.FLAG_MATTERS_IMPORT) {
			return
		}

		importer := logic.NewMatterImporter(ctx, sf, database, logger)
		im := logic.NewImportLogic[logic.MatterDetails](importer, ctx, database, logger)
		im.Run()

		fmt.Println("Matter imports goroutine is shutting down")
	}()

	// Intakes consumption
	wg.Add(1)
	go func() {
		defer wg.Done()

		if !cfg.Flags.IsEnabled(config.FLAG_INTAKES_IMPORT) {
			return
		}

		importer := logic.NewIntakeImporter(ctx, sf, database, logger)
		im := logic.NewImportLogic[logic.IntakeDetails](importer, ctx, database, logger)
		im.Run()

		fmt.Println("Intake imports goroutine is shutting down")
	}()

	// Folder consumption
	wg.Add(1)
	go func() {
		defer wg.Done()

		if !cfg.Flags.IsEnabled(config.FLAG_STRUCTS_IMPORT) {
			return
		}

		importer := logic.NewFolderImporter(ctx, sf, database, logger)
		im := logic.NewImportLogic[logic.FolderDetails](importer, ctx, database, logger)
		im.Run()

		fmt.Println("Folder imports goroutine is shutting down")
	}()

	// File consumption
	wg.Add(1)
	go func() {
		defer wg.Done()

		if !cfg.Flags.IsEnabled(config.FLAG_FILES_IMPORT) {
			return
		}

		importer := logic.NewFileImporter(ctx, sf, database, logger)
		im := logic.NewImportLogic[dbmodels.File](importer, ctx, database, logger)
		im.Run()

		fmt.Println("File imports goroutine is shutting down")
	}()

	// Folder Results
	wg.Add(1)
	go func() {
		defer wg.Done()

		success := result.NewFolderSuccessLogic(ctx, database, logger, broker, sf)
		err := success.Consume(ctx, exchange.FolderSuccessExchangeName, exchange.FolderSuccessQueueName)
		if err != nil {
			onError(err)
			return
		}

		fmt.Println("Folder success goroutine is shutting down")
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()

		failure := result.NewFolderFailureLogic(ctx, database, logger, broker)
		err = failure.Consume(ctx, exchange.FolderFailureExchangeName, exchange.FolderFailureQueueName)
		if err != nil {
			onError(err)
			return
		}

		fmt.Println("Folder failure goroutine is shutting down")
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()

		success := result.NewStructureSuccessLogic(ctx, database, logger, broker)
		err = success.Consume(ctx, exchange.StructureSuccessExchangeName, exchange.StructureSuccessQueueName)
		if err != nil {
			onError(err)
			return
		}

		fmt.Println("Structure success goroutine is shutting down")
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()

		failure := result.NewStructureFailureLogic(ctx, database, logger, broker)
		err = failure.Consume(ctx, exchange.StructureFailureExchangeName, exchange.StructureFailureQueueName)
		if err != nil {
			onError(err)
			return
		}

		fmt.Println("Structure failure goroutine is shutting down")
	}()

	// File Results
	wg.Add(1)
	go func() {
		defer wg.Done()

		success := result.NewFileSuccessLogic(ctx, database, logger, broker)
		err := success.Consume(ctx, exchange.FileSuccessExchangeName, exchange.FileSuccessQueueName)
		if err != nil {
			onError(err)
			return
		}

		fmt.Println("File success goroutine is shutting down")
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()

		failure := result.NewFileFailureLogic(ctx, database, logger, broker)
		err = failure.Consume(ctx, exchange.FileFailureExchangeName, exchange.FileFailureQueueName)
		if err != nil {
			onError(err)
			return
		}

		fmt.Println("File failure goroutine is shutting down")
	}()

	// Update poller
	wg.Add(1)
	go func() {
		defer wg.Done()

		p := poller.New(ctx, database, cfg.Flags, logger, broker)
		p.Run()

		fmt.Println("Polling goroutine is shutting down")
	}()

	wg.Wait()

	fmt.Println("Server is shut down!")
}
