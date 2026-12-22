package main

import (
	"os"

	"github.com/haoyinag/gkit/internal/cli"
	"github.com/haoyinag/gkit/internal/commands"
)

func main() {
	ctx := commands.NewDefaultContext()
	os.Exit(cli.Run(ctx, os.Args[1:]))
}
