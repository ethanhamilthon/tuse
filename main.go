package main

import (
	"flag"
	"log"
	"os"
	"path/filepath"

	"tusev3/internal/config"
	"tusev3/internal/tui"
)

func main() {
	path := flag.String("config", "", "path to the config file (default ./tuse.toml, then ~/.config/tuse.toml)")
	db := flag.String("db", defaultDB(), "path to the sqlite database")
	flag.Parse()
	cfg, err := config.Load(config.Find(*path))
	if err != nil {
		log.Fatal(err)
	}
	if err := tui.Run(cfg, *db); err != nil {
		log.Fatal(err)
	}
}

func defaultDB() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "main.db"
	}
	return filepath.Join(home, ".tuse", "main.db")
}
