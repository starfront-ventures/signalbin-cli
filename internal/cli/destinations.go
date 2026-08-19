package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/starfront-ventures/signalbin-cli/internal/client"
)

func DestinationsCommand() *cli.Command {
	return &cli.Command{
		Name:    "destinations",
		Aliases: []string{"dest"},
		Usage:   "Manage an endpoint's fan-out delivery destinations",
		Commands: []*cli.Command{
			destinationsListCommand(),
			destinationsCreateCommand(),
			destinationsUpdateCommand(),
			destinationsEnableCommand(true),
			destinationsEnableCommand(false),
			destinationsDeleteCommand(),
		},
	}
}

func destinationInputFlags() []cli.Flag {
	return []cli.Flag{
		&cli.StringFlag{Name: "name"},
		&cli.StringFlag{Name: "url"},
		&cli.StringFlag{Name: "method", Usage: "GET, POST, PUT, PATCH, DELETE - empty preserves the captured method"},
		&cli.StringSliceFlag{Name: "strip", Usage: "Header name to strip before relaying (repeatable)"},
		&cli.StringSliceFlag{Name: "add", Usage: "Header to set before relaying, as Name=Value (repeatable)"},
	}
}

func parseAddHeaders(pairs []string) (map[string]string, error) {
	if len(pairs) == 0 {
		return nil, nil
	}
	out := make(map[string]string, len(pairs))
	for _, p := range pairs {
		k, v, ok := strings.Cut(p, "=")
		if !ok {
			return nil, fmt.Errorf("--add value %q must be Name=Value", p)
		}
		out[k] = v
	}
	return out, nil
}

func destinationsListCommand() *cli.Command {
	return &cli.Command{
		Name:      "list",
		Usage:     "List an endpoint's destinations. A 'CLI (host)' row appears automatically while signalbin listen is connected, and disappears on disconnect - it is read-only.",
		ArgsUsage: "<endpoint-id>",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			endpointID := cmd.Args().First()
			if endpointID == "" {
				return fmt.Errorf("usage: signalbin destinations list <endpoint-id>")
			}
			c, err := resolveClient(cmd)
			if err != nil {
				return err
			}
			dests, err := c.ListDestinations(ctx, endpointID)
			if err != nil {
				return err
			}
			headers := []string{"ID", "NAME", "URL", "ENABLED", "KIND"}
			var rows [][]string
			for _, d := range dests {
				url := d.URL
				kind := d.Kind
				if kind == "" {
					kind = "http"
				}
				if kind == client.KindCLI {
					url = "(live CLI session)"
				}
				rows = append(rows, []string{d.ID, d.Name, url, fmt.Sprint(d.Enabled), kind})
			}
			return printer(cmd).Table(headers, rows, dests)
		},
	}
}

func destinationsCreateCommand() *cli.Command {
	return &cli.Command{
		Name:      "create",
		Usage:     "Add a fan-out destination to an endpoint",
		ArgsUsage: "<endpoint-id> --name <name> --url <url> [flags]",
		Flags:     destinationInputFlags(),
		Action: func(ctx context.Context, cmd *cli.Command) error {
			endpointID := cmd.Args().First()
			if endpointID == "" || cmd.String("name") == "" || cmd.String("url") == "" {
				return fmt.Errorf("usage: signalbin destinations create <endpoint-id> --name <name> --url <url> [flags]")
			}
			add, err := parseAddHeaders(cmd.StringSlice("add"))
			if err != nil {
				return err
			}
			c, err := resolveClient(cmd)
			if err != nil {
				return err
			}
			dest, err := c.CreateDestination(ctx, endpointID, client.DestinationInput{
				Name:         cmd.String("name"),
				URL:          cmd.String("url"),
				Method:       cmd.String("method"),
				StripHeaders: cmd.StringSlice("strip"),
				AddHeaders:   add,
				Enabled:      true,
			})
			if err != nil {
				return err
			}
			return printer(cmd).Value(dest, func() {
				fmt.Printf("Created destination %s (%s -> %s)\n", dest.ID, dest.Name, dest.URL)
			})
		},
	}
}

// destinationsUpdateCommand fetches the existing destination first and
// applies only the flags the caller passed before PATCHing - the API
// replaces the whole destination on every PATCH.
func destinationsUpdateCommand() *cli.Command {
	return &cli.Command{
		Name:      "update",
		Usage:     "Update a destination",
		ArgsUsage: "<endpoint-id> <destination-id> [flags]",
		Flags:     destinationInputFlags(),
		Action: func(ctx context.Context, cmd *cli.Command) error {
			args := cmd.Args()
			endpointID, destID := args.Get(0), args.Get(1)
			if endpointID == "" || destID == "" {
				return fmt.Errorf("usage: signalbin destinations update <endpoint-id> <destination-id> [flags]")
			}
			c, err := resolveClient(cmd)
			if err != nil {
				return err
			}
			existing, err := findDestination(ctx, c, endpointID, destID)
			if err != nil {
				return err
			}
			in := client.DestinationInput{
				Name:         existing.Name,
				URL:          existing.URL,
				Method:       existing.Method,
				StripHeaders: existing.StripHeaders,
				AddHeaders:   existing.AddHeaders,
				Enabled:      existing.Enabled,
			}
			if cmd.IsSet("name") {
				in.Name = cmd.String("name")
			}
			if cmd.IsSet("url") {
				in.URL = cmd.String("url")
			}
			if cmd.IsSet("method") {
				in.Method = cmd.String("method")
			}
			if cmd.IsSet("strip") {
				in.StripHeaders = cmd.StringSlice("strip")
			}
			if cmd.IsSet("add") {
				add, err := parseAddHeaders(cmd.StringSlice("add"))
				if err != nil {
					return err
				}
				in.AddHeaders = add
			}
			dest, err := c.UpdateDestination(ctx, endpointID, destID, in)
			if err != nil {
				return err
			}
			return printer(cmd).Value(dest, func() {
				fmt.Printf("Updated destination %s\n", dest.ID)
			})
		},
	}
}

func findDestination(ctx context.Context, c *client.Client, endpointID, destID string) (*client.EndpointDestination, error) {
	dests, err := c.ListDestinations(ctx, endpointID)
	if err != nil {
		return nil, err
	}
	for _, d := range dests {
		if d.ID == destID {
			if d.Kind == client.KindCLI {
				return nil, fmt.Errorf("destination %s is a live CLI session marker and is server-managed, not editable", destID)
			}
			return &d, nil
		}
	}
	return nil, fmt.Errorf("destination %s not found on endpoint %s", destID, endpointID)
}

func destinationsEnableCommand(enable bool) *cli.Command {
	name, verb := "disable", "Disabled"
	if enable {
		name, verb = "enable", "Enabled"
	}
	return &cli.Command{
		Name:      name,
		Usage:     verb + " a destination",
		ArgsUsage: "<endpoint-id> <destination-id>",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			args := cmd.Args()
			endpointID, destID := args.Get(0), args.Get(1)
			if endpointID == "" || destID == "" {
				return fmt.Errorf("usage: signalbin destinations %s <endpoint-id> <destination-id>", name)
			}
			c, err := resolveClient(cmd)
			if err != nil {
				return err
			}
			existing, err := findDestination(ctx, c, endpointID, destID)
			if err != nil {
				return err
			}
			dest, err := c.UpdateDestination(ctx, endpointID, destID, client.DestinationInput{
				Name:         existing.Name,
				URL:          existing.URL,
				Method:       existing.Method,
				StripHeaders: existing.StripHeaders,
				AddHeaders:   existing.AddHeaders,
				Enabled:      enable,
			})
			if err != nil {
				return err
			}
			printer(cmd).Line("%s destination %s", verb, dest.ID)
			return nil
		},
	}
}

func destinationsDeleteCommand() *cli.Command {
	return &cli.Command{
		Name:      "delete",
		Usage:     "Delete a destination",
		ArgsUsage: "<endpoint-id> <destination-id>",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			args := cmd.Args()
			endpointID, destID := args.Get(0), args.Get(1)
			if endpointID == "" || destID == "" {
				return fmt.Errorf("usage: signalbin destinations delete <endpoint-id> <destination-id>")
			}
			if !confirm(cmd, fmt.Sprintf("Delete destination %s?", destID)) {
				return errAborted()
			}
			c, err := resolveClient(cmd)
			if err != nil {
				return err
			}
			if err := c.DeleteDestination(ctx, endpointID, destID); err != nil {
				return err
			}
			printer(cmd).Line("Deleted destination %s", destID)
			return nil
		},
	}
}
