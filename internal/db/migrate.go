package db

import (
	"context"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/micronetbd/file-sync-indexer/internal/config"
	"github.com/pressly/goose/v3"
	"log"
)

func GooseExec(args []string) {
	// Configurations
	cfg := config.GetConfigFromEnv()

	dir := cfg.Database.Migrations
	connString := cfg.Database.GetConnString()
	command := args[0]

	db, err := goose.OpenDBWithDriver("postgres", connString)
	if err != nil {
		log.Fatalf("goose: failed to open DB: %v\n", err)
	}

	defer func() {
		if err := db.Close(); err != nil {
			log.Fatalf("goose: failed to close DB: %v\n", err)
		}
	}()

	var arguments []string
	if len(args) > 1 {
		arguments = append(arguments, args[1:]...)
	}

	if err := goose.RunContext(context.Background(), command, db, dir, arguments...); err != nil {
		log.Fatalf("goose %v: %v", command, err)
	}
}

func Migrate() {
	GooseExec([]string{"up"})
}
