// Command signalbin is the management CLI and local-forwarding client for
// SignalBin (https://signalbin.work).
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/urfave/cli/v3"

	signalbincli "github.com/starfront-ventures/signalbin-cli/internal/cli"
	"github.com/starfront-ventures/signalbin-cli/internal/config"
)

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	app := &cli.Command{
		Name:                  "signalbin",
		Usage:                 "Manage SignalBin endpoints, webhooks, and local forwarding",
		Version:               fmt.Sprintf("%s (%s, %s)", version, commit, date),
		EnableShellCompletion: true,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "server",
				Sources: cli.EnvVars("SIGNALBIN_SERVER"),
				Value:   config.DefaultServer,
				Usage:   "SignalBin API base URL",
			},
			&cli.StringFlag{
				Name:    "token",
				Sources: cli.EnvVars("SIGNALBIN_TOKEN"),
				Usage:   "API token (overrides the token saved by 'auth login')",
			},
			&cli.BoolFlag{
				Name:  "json",
				Usage: "Machine-readable JSON output",
			},
			&cli.BoolFlag{
				Name:    "yes",
				Aliases: []string{"y"},
				Usage:   "Skip confirmation prompts on destructive commands",
			},
		},
		Commands: signalbincli.Commands(),
	}

	if err := app.Run(ctx, os.Args); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
