package main

import (
	_ "embed"
	"fmt"
	"os"

	"tusev3/internal/cli"
)

//go:embed VERSION
var version string

func main() {
	if len(os.Args) == 2 {
		switch os.Args[1] {
		case "-v", "--version", "version":
			fmt.Print(version)
			return
		}
	}
	if err := cli.Run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
