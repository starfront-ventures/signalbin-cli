package cli

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func StatsCommand() *cli.Command {
	return &cli.Command{
		Name:  "stats",
		Usage: "Workspace-level usage stats",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			c, err := resolveClient(cmd)
			if err != nil {
				return err
			}
			stats, err := c.GetStats(ctx)
			if err != nil {
				return err
			}
			p := printer(cmd)
			return p.Value(stats, func() {
				fmt.Printf("Requests today:   %d\n", stats.RequestsToday)
				fmt.Printf("Bytes today:      %d\n", stats.BytesToday)
				fmt.Printf("Credit remaining: %d bytes\n", stats.CreditBytes)
				fmt.Printf("Stored webhooks:  %d\n", stats.StoredWebhooks)
			})
		},
	}
}
