package poller

import (
	"context"
	"fmt"
	"github.com/micronetbd/file-sync-indexer/internal/config"
	"github.com/micronetbd/file-sync-indexer/internal/repo"
	message "github.com/micronetbd/rabbitmq-golang/v3"
	amqp "github.com/rabbitmq/amqp091-go"
	"log/slog"
	"time"
)

const clientsBatchSize = 50
const clientsBatchCount = 1

const intakeMovesBatchSize = 25
const intakeMovesBatchCount = 1

const foldersBatchSize = 50
const foldersBatchCount = 1

const structuresBatchSize = 50
const structuresBatchCount = 1

// filesBatchSize has a hardcoded limit of 100
const filesBatchSize = 100
const filesBatchCount = 1

type poller struct {
	ctx    context.Context
	db     repo.Repo
	flags  *config.Flags
	logger *slog.Logger
	broker message.Broker[amqp.Delivery]
}

func New(
	ctx context.Context,
	db repo.Repo,
	flags *config.Flags,
	logger *slog.Logger,
	broker message.Broker[amqp.Delivery],
) *poller {
	return &poller{
		ctx:    ctx,
		db:     db,
		flags:  flags,
		logger: logger,
		broker: broker,
	}
}

func (this *poller) Run() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-this.ctx.Done():
			fmt.Println("Stopping poller...")
			return
		case <-ticker.C:
			this.execute()
		}
	}
}

func (this *poller) debug(msg string) {
	if this.flags.IsEnabled(config.FLAG_DEBUG_POLLER) {
		this.logger.Info(msg)
	}
}

func (this *poller) execute() {
	this.debug("Poller execution...")

	// Client updates.
	// When client is updated the associated matter/intake directory path may change.
	// 1 - Find such clients
	// 2 - Find matters/intakes that are related (by clientID / partyID)
	// 3 - Run path update on these matters/intakes
	// 4 - Mark the client status.OK
	if this.flags.IsEnabled(config.FLAG_CLIENTS_POLLER) {
		this.debug("Client name updates...")
		this.clientUpdates()
	}

	// Intake moves.
	// When intake is associated to the matter its directory should be "moved" to matter's directory.
	// 1 - Find intakes that are status.OK and have the matter_id set.
	// 2 - Find matters that are associated
	// 3 - Run path update on these intakes (mark with status.PENDING)
	// 4 - Mark the intakes as status.LINKED on success
	if this.flags.IsEnabled(config.FLAG_INTAKES_POLLER) {
		this.debug("Intake moves...")
		this.intakeMoves()
	}

	// Matter/Intake renames
	// 1 - matters/intakes that are path_status = status.UNDEFINED or status.ERROR
	// 2 - if path == path_actual -> set status.OK (or send the "path exists" checks)
	// 3 - otherwise run path updates on these matters/intakes (mark with status.PENDING)
	// 4 - Mark the matters/intakes as status.OK on success
	if this.flags.IsEnabled(config.FLAG_FOLDERS_POLLER) {
		this.debug("Matter/Intake folders...")
		this.mattersFolders()
		this.intakesFolders()
	}

	// Matter/Intake structure updates
	// 1 - matters/intakes that are structure_status = status.UNDEFINED or status.ERROR
	// 2 - run structure updates on these matters/intakes (mark with status.PENDING)
	// 3 - Mark the matters/intakes as status.OK on success
	if this.flags.IsEnabled(config.FLAG_STRUCTS_POLLER) {
		this.debug("Matter/Intake structures...")
		this.mattersStructures()
		this.intakesStructures()
	}

	// File downloads
	// 1 - Get batch of files that are status.UNDEFINED or status.ERROR
	// 2 - Load parent paths for them
	// 3 - Send the download requests (mark with status.PENDING)
	// 4 - Mark as status.OK on success
	if this.flags.IsEnabled(config.FLAG_FILES_POLLER) {
		this.debug("Matter files...")
		this.pollFiles(this.db.GetMatterFilesBatch)
	}
	if this.flags.IsEnabled(config.FLAG_INTAKE_FILES_POLLER) {
		this.debug("Intake files...")
		this.pollFiles(this.db.GetIntakeFilesBatch)
	}

	this.debug("Poller execution completed!")
}
