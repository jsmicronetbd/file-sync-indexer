package main

import (
	"flag"
	_ "github.com/lib/pq"
	"github.com/micronetbd/file-sync-indexer/internal/db"
	"os"
)

var (
	flags = flag.NewFlagSet("goose", flag.ExitOnError)
)

func main() {
	_ = flags.Parse(os.Args[1:])
	args := flags.Args()

	if len(args) < 1 {
		flags.Usage()
		return
	}

	db.GooseExec(args)
}
