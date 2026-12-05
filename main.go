package main

import (
	"log"

	"tusev3/internal/config"
	"tusev3/internal/tui"
)

func main() {
	cfg, err := config.Load("tuse.toml")
	if err != nil {
		log.Fatal(err)
	}
	if err := tui.Run(cfg); err != nil {
		log.Fatal(err)
	}
}
