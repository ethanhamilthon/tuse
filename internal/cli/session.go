package cli

import (
	"flag"
	"fmt"
	"strings"

	"tusev3/internal/store"
)

const (
	cmdSend   = "send"
	cmdRename = "rename"
)

func sessionCommand(args []string) error {
	cmd := args[0]
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	id := fs.Int64("id", 0, "target session id")
	path := fs.String("db", defaultDB(), "session database")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if *id <= 0 || fs.NArg() != 1 || strings.TrimSpace(fs.Arg(0)) == "" {
		return fmt.Errorf("usage: tuse %s --id <session-id> <text>", cmd)
	}
	db, err := store.Open(*path)
	if err != nil {
		return err
	}
	defer db.Close()
	if cmd == cmdSend {
		return db.Enqueue(*id, fs.Arg(0))
	}
	return db.Rename(*id, fs.Arg(0))
}
