package main

import (
	"log"

	"tusev3/internal/config"
	"tusev3/internal/tui"
)

func main() {
	params, ui, err := config.Load("tuse.toml")
	if err != nil {
		log.Fatal(err)
	}
	if err := tui.Run(params, ui); err != nil {
		log.Fatal(err)
	}
}
