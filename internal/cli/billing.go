package cli

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func BillingCommand() *cli.Command {
	return &cli.Command{
		Name:  "billing",
		Usage: "Traffic credit balance, ledger, purchases, and usage",
		Commands: []*cli.Command{
			billingBalanceCommand(),
			billingLedgerCommand(),
			billingPurchasesCommand(),
			billingUsageCommand(),
			billingCheckoutCommand(),
		},
	}
}

func billingBalanceCommand() *cli.Command {
	return &cli.Command{
		Name:  "balance",
		Usage: "Current credit balance",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			c, err := resolveClient(cmd)
			if err != nil {
				return err
			}
			bal, err := c.GetBillingBalance(ctx)
			if err != nil {
				return err
			}
			return printer(cmd).Value(bal, func() {
				fmt.Printf("Balance: %d bytes (welcome credit: %d bytes)\n", bal.BalanceBytes, bal.WelcomeBytes)
			})
		},
	}
}

func billingLedgerCommand() *cli.Command {
	return &cli.Command{
		Name:  "ledger",
		Usage: "Credit ledger entries",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			c, err := resolveClient(cmd)
			if err != nil {
				return err
			}
			entries, err := c.GetBillingLedger(ctx)
			if err != nil {
				return err
			}
			headers := []string{"ID", "DELTA", "BALANCE AFTER", "SOURCE", "DESCRIPTION"}
			var rows [][]string
			for _, e := range entries {
				rows = append(rows, []string{e.ID, fmt.Sprint(e.DeltaBytes), fmt.Sprint(e.BalanceAfterBytes), e.SourceType, e.Description})
			}
			return printer(cmd).Table(headers, rows, entries)
		},
	}
}

func billingPurchasesCommand() *cli.Command {
	return &cli.Command{
		Name:  "purchases",
		Usage: "Past credit purchases",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			c, err := resolveClient(cmd)
			if err != nil {
				return err
			}
			purchases, err := c.GetBillingPurchases(ctx)
			if err != nil {
				return err
			}
			headers := []string{"TRANSACTION", "PROVIDER", "STATUS", "AMOUNT", "CURRENCY"}
			var rows [][]string
			for _, p := range purchases {
				rows = append(rows, []string{p.TransactionID, p.Provider, p.Status, fmt.Sprint(p.AmountBytes), p.Currency})
			}
			return printer(cmd).Table(headers, rows, purchases)
		},
	}
}

func billingUsageCommand() *cli.Command {
	return &cli.Command{
		Name:  "usage",
		Usage: "Daily usage history",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			c, err := resolveClient(cmd)
			if err != nil {
				return err
			}
			days, err := c.GetBillingUsage(ctx)
			if err != nil {
				return err
			}
			headers := []string{"DATE", "REQUESTS", "BILLED BYTES"}
			var rows [][]string
			for _, d := range days {
				rows = append(rows, []string{d.Date, fmt.Sprint(d.Requests), fmt.Sprint(d.BilledBytes)})
			}
			return printer(cmd).Table(headers, rows, days)
		},
	}
}

func billingCheckoutCommand() *cli.Command {
	return &cli.Command{
		Name:      "checkout",
		Usage:     "Start a credit purchase - creates a Stripe Checkout URL, never charges by itself",
		ArgsUsage: "--mb <amount>",
		Flags: []cli.Flag{
			&cli.IntFlag{Name: "mb", Required: true, Usage: "Traffic credit to buy, in megabytes (minimum 20)"},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			c, err := resolveClient(cmd)
			if err != nil {
				return err
			}
			res, err := c.CreateBillingCheckout(ctx, cmd.Int("mb"))
			if err != nil {
				return err
			}
			return printer(cmd).Value(res, func() {
				fmt.Printf("Open this URL to complete payment (no charge has happened yet):\n%s\n", res.CheckoutURL)
			})
		},
	}
}
