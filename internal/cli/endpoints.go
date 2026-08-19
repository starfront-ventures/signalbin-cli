package cli

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"

	"github.com/starfront-ventures/signalbin-cli/internal/client"
)

func EndpointsCommand() *cli.Command {
	return &cli.Command{
		Name:    "endpoints",
		Aliases: []string{"ep"},
		Usage:   "Manage receiver endpoints",
		Commands: []*cli.Command{
			endpointsListCommand(),
			endpointsCreateCommand(),
			endpointsShowCommand(),
			endpointsUpdateCommand(),
			endpointsDeleteCommand(),
			endpointsTestCommand(),
			endpointsSecretCommand(),
		},
	}
}

func endpointsListCommand() *cli.Command {
	return &cli.Command{
		Name:  "list",
		Usage: "List receiver endpoints",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			c, err := resolveClient(cmd)
			if err != nil {
				return err
			}
			eps, err := c.ListEndpoints(ctx)
			if err != nil {
				return err
			}
			headers := []string{"ID", "NAME", "SLUG", "ENABLED", "CREATED"}
			var rows [][]string
			for _, e := range eps {
				rows = append(rows, []string{e.ID, e.Name, e.Slug, fmt.Sprint(e.Enabled), e.CreatedAt})
			}
			return printer(cmd).Table(headers, rows, eps)
		},
	}
}

func endpointsCreateCommand() *cli.Command {
	return &cli.Command{
		Name:      "create",
		Usage:     "Create a receiver endpoint",
		ArgsUsage: "--name <name> [--slug <slug>]",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "name", Required: true},
			&cli.StringFlag{Name: "slug", Usage: "Optional. Auto-generated from the name if omitted. Must be 24-64 chars if set."},
			&cli.BoolFlag{Name: "secret-only", Usage: "Print just the bare receiverSecret (for piping into .env files)"},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			c, err := resolveClient(cmd)
			if err != nil {
				return err
			}
			ep, err := c.CreateEndpoint(ctx, client.EndpointCreateInput{
				Name: cmd.String("name"),
				Slug: cmd.String("slug"),
			})
			if err != nil {
				return err
			}
			if cmd.Bool("secret-only") {
				fmt.Println(ep.ReceiverSecret)
				return nil
			}
			p := printer(cmd)
			return p.Value(ep, func() {
				fmt.Printf("Created endpoint %s (%s)\n", ep.ID, ep.Slug)
				fmt.Printf("Receiver secret: %s\n", ep.ReceiverSecret)
				fmt.Println("^ shown once - it will not be shown again. Store it now.")
			})
		},
	}
}

func endpointsShowCommand() *cli.Command {
	return &cli.Command{
		Name:      "show",
		Usage:     "Show a receiver endpoint, including its destinations",
		ArgsUsage: "<id>",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			id := cmd.Args().First()
			if id == "" {
				return fmt.Errorf("usage: signalbin endpoints show <id>")
			}
			c, err := resolveClient(cmd)
			if err != nil {
				return err
			}
			ep, err := c.GetEndpoint(ctx, id)
			if err != nil {
				return err
			}
			p := printer(cmd)
			return p.Value(ep, func() {
				fmt.Printf("ID:      %s\nName:    %s\nSlug:    %s\nEnabled: %v\n", ep.ID, ep.Name, ep.Slug, ep.Enabled)
				if ep.ForwardUrl != "" {
					fmt.Printf("Forward: %s\n", ep.ForwardUrl)
				}
				fmt.Printf("Secret:  %v (%s)\n", ep.HasSecret, ep.SecretPreview)
				fmt.Printf("Destinations (%d):\n", len(ep.Destinations))
				for _, d := range ep.Destinations {
					fmt.Printf("  - %s  %s  %s  enabled=%v kind=%s\n", d.ID, d.Name, d.URL, d.Enabled, d.Kind)
				}
			})
		},
	}
}

func endpointsUpdateCommand() *cli.Command {
	return &cli.Command{
		Name:      "update",
		Usage:     "Update a receiver endpoint",
		ArgsUsage: "<id> [--name ...] [--slug ...] [--forward-url ...] [--enable|--disable]",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "name"},
			&cli.StringFlag{Name: "slug"},
			&cli.StringFlag{Name: "forward-url"},
			&cli.BoolFlag{Name: "enable"},
			&cli.BoolFlag{Name: "disable"},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			id := cmd.Args().First()
			if id == "" {
				return fmt.Errorf("usage: signalbin endpoints update <id> [flags]")
			}
			c, err := resolveClient(cmd)
			if err != nil {
				return err
			}
			in := client.EndpointUpdateInput{}
			if cmd.IsSet("name") {
				v := cmd.String("name")
				in.Name = &v
			}
			if cmd.IsSet("slug") {
				v := cmd.String("slug")
				in.Slug = &v
			}
			if cmd.IsSet("forward-url") {
				v := cmd.String("forward-url")
				in.ForwardUrl = &v
			}
			if cmd.Bool("enable") {
				v := true
				in.Enabled = &v
			}
			if cmd.Bool("disable") {
				v := false
				in.Enabled = &v
			}
			ep, err := c.UpdateEndpoint(ctx, id, in)
			if err != nil {
				return err
			}
			return printer(cmd).Value(ep, func() {
				fmt.Printf("Updated endpoint %s\n", ep.ID)
			})
		},
	}
}

func endpointsDeleteCommand() *cli.Command {
	return &cli.Command{
		Name:      "delete",
		Usage:     "Delete a receiver endpoint (soft-delete, disables the receiver URL immediately)",
		ArgsUsage: "<id>",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			id := cmd.Args().First()
			if id == "" {
				return fmt.Errorf("usage: signalbin endpoints delete <id>")
			}
			if !confirm(cmd, fmt.Sprintf("Delete endpoint %s? This disables its receiver URL immediately.", id)) {
				return errAborted()
			}
			c, err := resolveClient(cmd)
			if err != nil {
				return err
			}
			if err := c.DeleteEndpoint(ctx, id); err != nil {
				return err
			}
			printer(cmd).Line("Deleted endpoint %s", id)
			return nil
		},
	}
}

func endpointsTestCommand() *cli.Command {
	return &cli.Command{
		Name:      "test",
		Usage:     "Send a synthetic test webhook to an endpoint",
		ArgsUsage: "<id>",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			id := cmd.Args().First()
			if id == "" {
				return fmt.Errorf("usage: signalbin endpoints test <id>")
			}
			c, err := resolveClient(cmd)
			if err != nil {
				return err
			}
			res, err := c.TestEndpoint(ctx, id)
			if err != nil {
				return err
			}
			return printer(cmd).Value(res, func() {
				fmt.Printf("Recorded test webhook %s\n", res.EventID)
				fmt.Printf("Equivalent curl command:\n%s\n", res.Command)
			})
		},
	}
}

func endpointsSecretCommand() *cli.Command {
	return &cli.Command{
		Name:  "secret",
		Usage: "Manage an endpoint's receiver secret",
		Commands: []*cli.Command{
			{
				Name:      "rotate",
				Usage:     "Rotate the receiver secret (destructive: the old secret stops validating immediately)",
				ArgsUsage: "<id>",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					id := cmd.Args().First()
					if id == "" {
						return fmt.Errorf("usage: signalbin endpoints secret rotate <id>")
					}
					if !confirm(cmd, fmt.Sprintf("Rotate secret for endpoint %s? The old secret stops working immediately.", id)) {
						return errAborted()
					}
					c, err := resolveClient(cmd)
					if err != nil {
						return err
					}
					ep, err := c.RotateEndpointSecret(ctx, id)
					if err != nil {
						return err
					}
					return printer(cmd).Value(ep, func() {
						fmt.Printf("New receiver secret: %s\n", ep.ReceiverSecret)
						fmt.Println("^ shown once - it will not be shown again. Store it now.")
					})
				},
			},
			{
				Name:      "clear",
				Usage:     "Clear the receiver secret (destructive: disables signature verification)",
				ArgsUsage: "<id>",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					id := cmd.Args().First()
					if id == "" {
						return fmt.Errorf("usage: signalbin endpoints secret clear <id>")
					}
					if !confirm(cmd, fmt.Sprintf("Clear secret for endpoint %s? This disables signature verification.", id)) {
						return errAborted()
					}
					c, err := resolveClient(cmd)
					if err != nil {
						return err
					}
					ep, err := c.ClearEndpointSecret(ctx, id)
					if err != nil {
						return err
					}
					return printer(cmd).Value(ep, func() {
						fmt.Printf("Cleared secret for endpoint %s\n", ep.ID)
					})
				},
			},
		},
	}
}
