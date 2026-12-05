package main

import (
	"flag"
	"log"

	"tusev3/internal/config"
	"tusev3/internal/tui"
)

func main() {
	path := flag.String("config", "", "path to the config file (default ./tuse.toml, then ~/.config/tuse.toml)")
	flag.Parse()
	cfg, err := config.Load(config.Find(*path))
	if err != nil {
		log.Fatal(err)
	}
	if err := tui.Run(cfg); err != nil {
		log.Fatal(err)
	}
}
