// Package cli builds the signalbin command tree: one file per command
// group, each exposing a constructor returning a *cli.Command.
package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/starfront-ventures/signalbin-cli/internal/client"
	"github.com/starfront-ventures/signalbin-cli/internal/config"
	"github.com/starfront-ventures/signalbin-cli/internal/output"
)

func printer(cmd *cli.Command) *output.Printer {
	return output.New(cmd.Bool("json"))
}

// resolveClient builds an API client from --token/--server flags, falling
// back to SIGNALBIN_TOKEN/SIGNALBIN_SERVER env vars (handled by the flag
// definitions themselves) and finally the saved config file. IsSet, not a
// value comparison, is what distinguishes "flag left at its default" from
// "user explicitly passed --server matching the default" - the latter must
// not be silently overridden by a saved config.
func resolveClient(cmd *cli.Command) (*client.Client, error) {
	token := cmd.String("token")
	server := cmd.String("server")

	if !cmd.IsSet("token") || !cmd.IsSet("server") {
		cfg, err := config.Load()
		if err == nil {
			if !cmd.IsSet("token") && cfg.Token != "" {
				token = cfg.Token
			}
			if !cmd.IsSet("server") && cfg.Server != "" {
				server = cfg.Server
			}
		}
	}
	if token == "" {
		return nil, fmt.Errorf("no API token configured - run `signalbin auth login --token sb_live_...` first")
	}
	return client.New(server, token), nil
}

// confirm asks the user to type "yes" before a destructive action, unless
// -y/--yes was passed or output is JSON (scripted usage shouldn't block on stdin).
func confirm(cmd *cli.Command, prompt string) bool {
	if cmd.Bool("yes") || cmd.Bool("json") {
		return true
	}
	fmt.Fprintf(os.Stderr, "%s [y/N]: ", prompt)
	reader := bufio.NewReader(os.Stdin)
	line, _ := reader.ReadString('\n')
	line = strings.ToLower(strings.TrimSpace(line))
	return line == "y" || line == "yes"
}

func errAborted() error {
	return fmt.Errorf("aborted")
}
