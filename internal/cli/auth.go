package cli

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"

	"github.com/starfront-ventures/signalbin-cli/internal/client"
	"github.com/starfront-ventures/signalbin-cli/internal/config"
)

func AuthCommand() *cli.Command {
	return &cli.Command{
		Name:  "auth",
		Usage: "Manage the saved API token",
		Commands: []*cli.Command{
			authLoginCommand(),
			authWhoamiCommand(),
			authLogoutCommand(),
		},
	}
}

func authLoginCommand() *cli.Command {
	return &cli.Command{
		Name:      "login",
		Usage:     "Save an API token created in the SignalBin web app (Settings -> API Tokens)",
		ArgsUsage: "--token sb_live_...",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			token := cmd.String("token")
			if token == "" {
				return fmt.Errorf("--token is required (create one in the web app: Settings -> API Tokens)")
			}
			server := cmd.String("server")

			c := client.New(server, token)
			me, err := c.GetMe(ctx)
			if err != nil {
				return fmt.Errorf("token validation failed: %w", err)
			}

			if err := config.Save(config.Config{Server: server, Token: token}); err != nil {
				return fmt.Errorf("save config: %w", err)
			}

			p := printer(cmd)
			p.Line("Logged in as %s to workspace %q (%s)", me.User.Email, me.Workspace.Name, me.Workspace.Slug)
			return nil
		},
	}
}

func authWhoamiCommand() *cli.Command {
	return &cli.Command{
		Name:  "whoami",
		Usage: "Show the current user, workspace, and token scopes",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			c, err := resolveClient(cmd)
			if err != nil {
				return err
			}
			me, err := c.GetMe(ctx)
			if err != nil {
				return err
			}
			p := printer(cmd)
			return p.Value(me, func() {
				fmt.Printf("User:      %s (%s)\n", me.User.Email, me.User.Name)
				fmt.Printf("Workspace: %s (%s), role=%s\n", me.Workspace.Name, me.Workspace.Slug, me.Workspace.Role)
				fmt.Printf("Token:     %s, scopes=%v\n", me.Token.Name, me.Token.Scopes)
			})
		},
	}
}

func authLogoutCommand() *cli.Command {
	return &cli.Command{
		Name:  "logout",
		Usage: "Clear the saved token",
		Action: func(_ context.Context, cmd *cli.Command) error {
			if err := config.Clear(); err != nil {
				return err
			}
			printer(cmd).Line("Logged out.")
			return nil
		},
	}
}
