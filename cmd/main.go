package main

import (
	"os"

	"github.com/encode-tool/encode-tool/internal/cli"
)

func main() {
	app := cli.NewCLI()
	if err := app.Run(os.Args); err != nil {
		os.Exit(1)
	}
}