package main

import (
	"os"

	"github.com/spideynolove/fbcli/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		os.Exit(1)
	}
}
