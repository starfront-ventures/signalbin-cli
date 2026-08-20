// Command signalbin is the management CLI and local-forwarding client for
// SignalBin (https://signalbin.work).
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"

	"github.com/urfave/cli/v3"

	signalbincli "github.com/starfront-ventures/signalbin-cli/internal/cli"
	"github.com/starfront-ventures/signalbin-cli/internal/config"
)

// version, commit, and date are injected via -ldflags by .goreleaser.yaml on
// a tagged release build. They stay at these defaults for `go build`/`go
// install` (including `go install ...@latest`, which never runs ldflags),
// so buildVersion falls back to runtime/debug's build info in that case -
// go install at least resolves Main.Version to the real module version
// (e.g. "v0.1.0"), which beats printing "dev" unconditionally.
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

// resolveVersion returns the bare version and the full "version (commit,
// date)" display string. Version is bare (e.g. "v0.1.0") because
// UpdateCommand compares it directly against a release tag from GitHub.
func resolveVersion() (v, display string) {
	c, d := commit, date
	v = version
	if v == "dev" {
		if info, ok := debug.ReadBuildInfo(); ok {
			if info.Main.Version != "" && info.Main.Version != "(devel)" {
				v = info.Main.Version
			}
			for _, setting := range info.Settings {
				switch setting.Key {
				case "vcs.revision":
					c = setting.Value
				case "vcs.time":
					d = setting.Value
				}
			}
		}
	}
	return v, fmt.Sprintf("%s (%s, %s)", v, c, d)
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	bareVersion, display := resolveVersion()
	app := &cli.Command{
		Name:                  "signalbin",
		Usage:                 "Manage SignalBin endpoints, webhooks, and local forwarding",
		Version:               display,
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
		Commands: signalbincli.Commands(bareVersion),
	}

	if err := app.Run(ctx, os.Args); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
