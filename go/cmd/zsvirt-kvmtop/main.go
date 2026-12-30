//go:build linux

package main

import (
	"fmt"
	"os"

	"zsvirt-kvmtop/internal/app"
)

func main() {
	cfg, err := app.ParseFlags()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	app.ExitIfInfoCommands(cfg)

	if err := app.New(cfg).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
