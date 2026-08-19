package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/starfront-ventures/signalbin-cli/internal/client"
)

func SamplesCommand() *cli.Command {
	return &cli.Command{
		Name:  "samples",
		Usage: "Browse and send built-in and custom sample webhook payloads",
		Commands: []*cli.Command{
			samplesListCommand(),
			samplesShowCommand(),
			samplesSendCommand(),
			samplesCustomCommand(),
		},
	}
}

func samplesListCommand() *cli.Command {
	return &cli.Command{
		Name:  "list",
		Usage: "List built-in providers/events plus this workspace's custom samples",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			c, err := resolveClient(cmd)
			if err != nil {
				return err
			}
			list, err := c.ListSamples(ctx)
			if err != nil {
				return err
			}
			if cmd.Bool("json") {
				return printer(cmd).JSONValue(list)
			}
			for _, p := range list.Providers {
				var events []string
				for _, e := range p.Events {
					events = append(events, e.Event)
				}
				fmt.Printf("%s: %s\n", p.Provider, strings.Join(events, ", "))
			}
			if len(list.Custom) > 0 {
				fmt.Println("\nCustom:")
				for _, s := range list.Custom {
					fmt.Printf("  %s  %s\n", s.ID, s.Name)
				}
			}
			return nil
		},
	}
}

func samplesShowCommand() *cli.Command {
	return &cli.Command{
		Name:      "show",
		Usage:     "Show one sample's full body and headers",
		ArgsUsage: "<provider> <event>",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			args := cmd.Args()
			provider, event := args.Get(0), args.Get(1)
			if provider == "" || event == "" {
				return fmt.Errorf("usage: signalbin samples show <provider> <event>")
			}
			c, err := resolveClient(cmd)
			if err != nil {
				return err
			}
			sample, err := c.GetSample(ctx, provider, event)
			if err != nil {
				return err
			}
			return printer(cmd).Value(sample, func() {
				fmt.Printf("%s / %s (%s)\n", sample.Provider, sample.Event, sample.SourceVersion)
				fmt.Printf("Body: %v\n", sample.Body)
			})
		},
	}
}

func samplesSendCommand() *cli.Command {
	return &cli.Command{
		Name:      "send",
		Usage:     "Send a sample payload into one of your endpoints",
		ArgsUsage: "<provider> <event> --endpoint <id>",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "endpoint", Required: true},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			args := cmd.Args()
			provider, event := args.Get(0), args.Get(1)
			if provider == "" || event == "" {
				return fmt.Errorf("usage: signalbin samples send <provider> <event> --endpoint <id>")
			}
			c, err := resolveClient(cmd)
			if err != nil {
				return err
			}
			res, err := c.SendSample(ctx, provider, event, cmd.String("endpoint"))
			if err != nil {
				return err
			}
			return printer(cmd).Value(res, func() {
				fmt.Printf("Sent %s/%s -> endpoint %s (event %s)\n", res.Provider, res.Event, res.EndpointID, res.EventID)
			})
		},
	}
}

func samplesCustomCommand() *cli.Command {
	return &cli.Command{
		Name:  "custom",
		Usage: "Manage this workspace's custom sample payloads",
		Commands: []*cli.Command{
			{
				Name:  "create",
				Usage: "Create a custom sample payload",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "name", Required: true},
					&cli.StringFlag{Name: "content-type", Value: "application/json"},
					&cli.StringFlag{Name: "body-file", Usage: "Path to the payload body. Use - for stdin."},
					&cli.StringSliceFlag{Name: "header", Usage: "Header as Name=Value (repeatable)"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					body, err := readBodyFile(cmd.String("body-file"))
					if err != nil {
						return err
					}
					headers, err := parseAddHeaders(cmd.StringSlice("header"))
					if err != nil {
						return err
					}
					c, err := resolveClient(cmd)
					if err != nil {
						return err
					}
					s, err := c.CreateCustomSample(ctx, client.CustomSampleInput{
						Name:        cmd.String("name"),
						ContentType: cmd.String("content-type"),
						Body:        body,
						Headers:     headers,
					})
					if err != nil {
						return err
					}
					return printer(cmd).Value(s, func() {
						fmt.Printf("Created custom sample %s (%s)\n", s.ID, s.Name)
					})
				},
			},
			{
				Name:      "update",
				Usage:     "Update a custom sample payload",
				ArgsUsage: "<id> [flags]",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "name"},
					&cli.StringFlag{Name: "content-type"},
					&cli.StringFlag{Name: "body-file"},
					&cli.StringSliceFlag{Name: "header"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					id := cmd.Args().First()
					if id == "" {
						return fmt.Errorf("usage: signalbin samples custom update <id> [flags]")
					}
					c, err := resolveClient(cmd)
					if err != nil {
						return err
					}
					list, err := c.ListSamples(ctx)
					if err != nil {
						return err
					}
					var existing *client.CustomSample
					for _, s := range list.Custom {
						if s.ID == id {
							existing = &s
							break
						}
					}
					if existing == nil {
						return fmt.Errorf("custom sample %s not found", id)
					}
					in := client.CustomSampleInput{
						Name:        existing.Name,
						ContentType: existing.ContentType,
						Body:        existing.Body,
						Headers:     existing.Headers,
					}
					if cmd.IsSet("name") {
						in.Name = cmd.String("name")
					}
					if cmd.IsSet("content-type") {
						in.ContentType = cmd.String("content-type")
					}
					if cmd.IsSet("body-file") {
						body, err := readBodyFile(cmd.String("body-file"))
						if err != nil {
							return err
						}
						in.Body = body
					}
					if cmd.IsSet("header") {
						headers, err := parseAddHeaders(cmd.StringSlice("header"))
						if err != nil {
							return err
						}
						in.Headers = headers
					}
					s, err := c.UpdateCustomSample(ctx, id, in)
					if err != nil {
						return err
					}
					return printer(cmd).Value(s, func() {
						fmt.Printf("Updated custom sample %s\n", s.ID)
					})
				},
			},
			{
				Name:      "delete",
				Usage:     "Delete a custom sample payload",
				ArgsUsage: "<id>",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					id := cmd.Args().First()
					if id == "" {
						return fmt.Errorf("usage: signalbin samples custom delete <id>")
					}
					if !confirm(cmd, fmt.Sprintf("Delete custom sample %s?", id)) {
						return errAborted()
					}
					c, err := resolveClient(cmd)
					if err != nil {
						return err
					}
					if err := c.DeleteCustomSample(ctx, id); err != nil {
						return err
					}
					printer(cmd).Line("Deleted custom sample %s", id)
					return nil
				},
			},
		},
	}
}

func readBodyFile(path string) (string, error) {
	if path == "" {
		return "", nil
	}
	if path == "-" {
		b, err := io.ReadAll(os.Stdin)
		return string(b), err
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", path, err)
	}
	return string(b), nil
}
