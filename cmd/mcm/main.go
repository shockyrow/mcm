package main

import (
	"context"
	"fmt"
	"os"

	"github.com/shockyrow/mcm/internal/core"
	"github.com/shockyrow/mcm/internal/delivery/cli"
	"github.com/shockyrow/mcm/internal/infra"
)

func main() {
	paths, err := infra.DefaultPaths()
	if err != nil {
		fatal(err)
	}
	service := core.NewService(paths, infra.NewOSLauncher())
	app := cli.New(service)
	if err := app.Run(context.Background(), os.Args); err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "mcm:", err)
	os.Exit(1)
}
