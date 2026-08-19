package cli

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/urfave/cli/v3"

	"github.com/starfront-ventures/signalbin-cli/internal/client"
	"github.com/starfront-ventures/signalbin-cli/internal/forward"
)

func ListenCommand() *cli.Command {
	return &cli.Command{
		Name:      "listen",
		Usage:     "Forward captured webhooks to a local URL as they arrive",
		ArgsUsage: "--endpoint <id> --forward <local-url> [flags]",
		Description: `Connects to the live event stream for one endpoint and forwards every
captured webhook to a local target as it arrives - the SignalBin equivalent
of 'stripe listen --forward-to'. While connected, a read-only "CLI (host)"
destination appears in the endpoint's destination list in the web UI, purely
for visibility; it is never dialed by the server's own delivery (the whole
point of this command is reaching a target, your own machine, the server
cannot dial itself). Each local delivery is reported back to SignalBin so it
shows up in the same replay history as manual replays and destinations.`,
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "endpoint", Required: true},
			&cli.StringFlag{Name: "forward", Required: true, Usage: "Base URL of your local server, e.g. http://localhost:3000"},
			&cli.StringSliceFlag{Name: "strip", Usage: "Header name to strip before forwarding (repeatable)"},
			&cli.StringSliceFlag{Name: "add", Usage: "Header to set before forwarding, as Name=Value (repeatable)"},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			endpointID := cmd.String("endpoint")
			forwardBase := strings.TrimRight(cmd.String("forward"), "/")
			addHeaders, err := parseAddHeaders(cmd.StringSlice("add"))
			if err != nil {
				return err
			}
			stripHeaders := cmd.StringSlice("strip")

			c, err := resolveClient(cmd)
			if err != nil {
				return err
			}

			label, _ := os.Hostname()

			fmt.Fprintf(os.Stderr, "Listening on endpoint %s, forwarding to %s ...\n", endpointID, forwardBase)
			fmt.Fprintln(os.Stderr, "Press Ctrl-C to stop.")

			err = c.StreamEvents(ctx, endpointID, label, func(msg client.WebhookEventMsg) {
				deliverOne(ctx, c, msg.EventID, forwardBase, stripHeaders, addHeaders)
			})
			if err != nil {
				return fmt.Errorf("event stream: %w", err)
			}
			return nil
		},
	}
}

func deliverOne(ctx context.Context, c *client.Client, eventID, forwardBase string, stripHeaders []string, addHeaders map[string]string) {
	wh, err := c.GetWebhook(ctx, eventID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s  fetch failed: %v\n", eventID, err)
		return
	}

	target := forwardBase + wh.URL
	res := forward.Deliver(ctx, target, wh.Method, wh.Headers, []byte(wh.Body), forward.Options{
		StripHeaders: stripHeaders,
		AddHeaders:   addHeaders,
	})

	in := client.RecordReplayInput{TargetURL: target}
	if res.Err != nil {
		in.Error = res.Err.Error()
		fmt.Fprintf(os.Stderr, "%s  %s %s -> ERROR: %v (%dms)\n", time.Now().Format(time.TimeOnly), wh.Method, wh.URL, res.Err, res.DurationMs)
	} else {
		status := res.StatusCode
		in.StatusCode = &status
		fmt.Fprintf(os.Stderr, "%s  %s %s -> %d (%dms)\n", time.Now().Format(time.TimeOnly), wh.Method, wh.URL, res.StatusCode, res.DurationMs)
	}
	duration := int(res.DurationMs)
	in.DurationMs = &duration

	if _, err := c.RecordWebhookReplay(ctx, eventID, in); err != nil {
		fmt.Fprintf(os.Stderr, "%s  failed to record replay: %v\n", eventID, err)
	}
}
