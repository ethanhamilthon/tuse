package main

import (
	"flag"
	"log"

	"tusev3/internal/config"
	"tusev3/internal/tui"
)

func main() {
	path := flag.String("config", "tuse.toml", "path to the config file")
	flag.Parse()
	cfg, err := config.Load(*path)
	if err != nil {
		log.Fatal(err)
	}
	if err := tui.Run(cfg); err != nil {
		log.Fatal(err)
	}
}
