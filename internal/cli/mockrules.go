package cli

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"

	"github.com/starfront-ventures/signalbin-cli/internal/client"
)

func MockRulesCommand() *cli.Command {
	return &cli.Command{
		Name:    "mock-rules",
		Aliases: []string{"mr"},
		Usage:   "Manage an endpoint's mock response rules",
		Commands: []*cli.Command{
			mockRulesListCommand(),
			mockRulesCreateCommand(),
			mockRulesUpdateCommand(),
			mockRulesDeleteCommand(),
			mockRulesMoveCommand(),
		},
	}
}

func mockRuleInputFlags() []cli.Flag {
	return []cli.Flag{
		&cli.IntFlag{Name: "status", Usage: "HTTP status code (200-599, no 1xx)"},
		&cli.StringFlag{Name: "body"},
		&cli.StringFlag{Name: "content-type", Value: "application/json"},
		&cli.IntFlag{Name: "delay-ms"},
		&cli.StringFlag{Name: "match-method"},
		&cli.StringFlag{Name: "match-path"},
		&cli.BoolFlag{Name: "disabled", Usage: "Create/save the rule disabled"},
	}
}

func mockRulesListCommand() *cli.Command {
	return &cli.Command{
		Name:      "list",
		Usage:     "List an endpoint's mock rules, in evaluation order",
		ArgsUsage: "<endpoint-id>",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			endpointID := cmd.Args().First()
			if endpointID == "" {
				return fmt.Errorf("usage: signalbin mock-rules list <endpoint-id>")
			}
			c, err := resolveClient(cmd)
			if err != nil {
				return err
			}
			rules, err := c.ListMockRules(ctx, endpointID)
			if err != nil {
				return err
			}
			headers := []string{"ID", "ORD", "METHOD", "PATH", "STATUS", "ENABLED"}
			var rows [][]string
			for _, r := range rules {
				rows = append(rows, []string{r.ID, fmt.Sprint(r.Ordinal), r.MatchMethod, r.MatchPathPrefix, fmt.Sprint(r.StatusCode), fmt.Sprint(r.Enabled)})
			}
			return printer(cmd).Table(headers, rows, rules)
		},
	}
}

func mockRulesCreateCommand() *cli.Command {
	return &cli.Command{
		Name:      "create",
		Usage:     "Add a mock response rule to an endpoint",
		ArgsUsage: "<endpoint-id> --status <code> [flags]",
		Flags:     mockRuleInputFlags(),
		Action: func(ctx context.Context, cmd *cli.Command) error {
			endpointID := cmd.Args().First()
			if endpointID == "" || !cmd.IsSet("status") {
				return fmt.Errorf("usage: signalbin mock-rules create <endpoint-id> --status <code> [flags]")
			}
			c, err := resolveClient(cmd)
			if err != nil {
				return err
			}
			in := client.MockRuleInput{
				MatchMethod:         cmd.String("match-method"),
				MatchPathPrefix:     cmd.String("match-path"),
				StatusCode:          cmd.Int("status"),
				ResponseBody:        cmd.String("body"),
				ResponseContentType: cmd.String("content-type"),
				DelayMs:             cmd.Int("delay-ms"),
				Enabled:             !cmd.Bool("disabled"),
			}
			rule, err := c.CreateMockRule(ctx, endpointID, in)
			if err != nil {
				return err
			}
			return printer(cmd).Value(rule, func() {
				fmt.Printf("Created mock rule %s (ordinal %d)\n", rule.ID, rule.Ordinal)
			})
		},
	}
}

// mockRulesUpdateCommand fetches the existing rule first and applies only
// the flags the caller passed before PATCHing - the API replaces the whole
// rule on every PATCH, so a partial body would zero out unspecified fields.
func mockRulesUpdateCommand() *cli.Command {
	return &cli.Command{
		Name:      "update",
		Usage:     "Update a mock response rule",
		ArgsUsage: "<endpoint-id> <rule-id> [flags]",
		Flags:     mockRuleInputFlags(),
		Action: func(ctx context.Context, cmd *cli.Command) error {
			args := cmd.Args()
			endpointID, ruleID := args.Get(0), args.Get(1)
			if endpointID == "" || ruleID == "" {
				return fmt.Errorf("usage: signalbin mock-rules update <endpoint-id> <rule-id> [flags]")
			}
			c, err := resolveClient(cmd)
			if err != nil {
				return err
			}
			existing, err := findMockRule(ctx, c, endpointID, ruleID)
			if err != nil {
				return err
			}
			in := client.MockRuleInput{
				MatchMethod:         existing.MatchMethod,
				MatchPathPrefix:     existing.MatchPathPrefix,
				StatusCode:          existing.StatusCode,
				ResponseBody:        existing.ResponseBody,
				ResponseContentType: existing.ResponseContentType,
				DelayMs:             existing.DelayMs,
				Enabled:             existing.Enabled,
			}
			if cmd.IsSet("status") {
				in.StatusCode = cmd.Int("status")
			}
			if cmd.IsSet("body") {
				in.ResponseBody = cmd.String("body")
			}
			if cmd.IsSet("content-type") {
				in.ResponseContentType = cmd.String("content-type")
			}
			if cmd.IsSet("delay-ms") {
				in.DelayMs = cmd.Int("delay-ms")
			}
			if cmd.IsSet("match-method") {
				in.MatchMethod = cmd.String("match-method")
			}
			if cmd.IsSet("match-path") {
				in.MatchPathPrefix = cmd.String("match-path")
			}
			if cmd.IsSet("disabled") {
				in.Enabled = !cmd.Bool("disabled")
			}
			rule, err := c.UpdateMockRule(ctx, endpointID, ruleID, in)
			if err != nil {
				return err
			}
			return printer(cmd).Value(rule, func() {
				fmt.Printf("Updated mock rule %s\n", rule.ID)
			})
		},
	}
}

func findMockRule(ctx context.Context, c *client.Client, endpointID, ruleID string) (*client.EndpointMockRule, error) {
	rules, err := c.ListMockRules(ctx, endpointID)
	if err != nil {
		return nil, err
	}
	for _, r := range rules {
		if r.ID == ruleID {
			return &r, nil
		}
	}
	return nil, fmt.Errorf("mock rule %s not found on endpoint %s", ruleID, endpointID)
}

func mockRulesDeleteCommand() *cli.Command {
	return &cli.Command{
		Name:      "delete",
		Usage:     "Delete a mock response rule",
		ArgsUsage: "<endpoint-id> <rule-id>",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			args := cmd.Args()
			endpointID, ruleID := args.Get(0), args.Get(1)
			if endpointID == "" || ruleID == "" {
				return fmt.Errorf("usage: signalbin mock-rules delete <endpoint-id> <rule-id>")
			}
			if !confirm(cmd, fmt.Sprintf("Delete mock rule %s?", ruleID)) {
				return errAborted()
			}
			c, err := resolveClient(cmd)
			if err != nil {
				return err
			}
			if err := c.DeleteMockRule(ctx, endpointID, ruleID); err != nil {
				return err
			}
			printer(cmd).Line("Deleted mock rule %s", ruleID)
			return nil
		},
	}
}

// mockRulesMoveCommand implements --up/--down by finding the ordinal-adjacent
// neighbor via list and swapping with it - the API only exposes pairwise swap,
// not an absolute-position move.
func mockRulesMoveCommand() *cli.Command {
	return &cli.Command{
		Name:      "move",
		Usage:     "Move a mock rule up or down in evaluation order",
		ArgsUsage: "<endpoint-id> <rule-id> --up|--down",
		Flags: []cli.Flag{
			&cli.BoolFlag{Name: "up"},
			&cli.BoolFlag{Name: "down"},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			args := cmd.Args()
			endpointID, ruleID := args.Get(0), args.Get(1)
			if endpointID == "" || ruleID == "" || cmd.Bool("up") == cmd.Bool("down") {
				return fmt.Errorf("usage: signalbin mock-rules move <endpoint-id> <rule-id> --up|--down")
			}
			c, err := resolveClient(cmd)
			if err != nil {
				return err
			}
			rules, err := c.ListMockRules(ctx, endpointID)
			if err != nil {
				return err
			}
			idx := -1
			for i, r := range rules {
				if r.ID == ruleID {
					idx = i
					break
				}
			}
			if idx == -1 {
				return fmt.Errorf("mock rule %s not found on endpoint %s", ruleID, endpointID)
			}
			neighborIdx := idx - 1
			if cmd.Bool("down") {
				neighborIdx = idx + 1
			}
			if neighborIdx < 0 || neighborIdx >= len(rules) {
				return fmt.Errorf("rule %s is already at the %s of the order", ruleID, map[bool]string{true: "top", false: "bottom"}[cmd.Bool("up")])
			}
			updated, err := c.SwapMockRuleOrdinal(ctx, endpointID, ruleID, rules[neighborIdx].ID)
			if err != nil {
				return err
			}
			printer(cmd).Line("Moved mock rule %s", ruleID)
			return printer(cmd).Value(updated, func() {})
		},
	}
}
