package cli

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func TeamCommand() *cli.Command {
	return &cli.Command{
		Name:  "team",
		Usage: "Manage workspace members and invites",
		Commands: []*cli.Command{
			teamListCommand(),
			teamInviteCommand(),
			teamRoleCommand(),
			teamRemoveCommand(),
		},
	}
}

func teamListCommand() *cli.Command {
	return &cli.Command{
		Name:  "list",
		Usage: "List workspace members and pending invites",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			c, err := resolveClient(cmd)
			if err != nil {
				return err
			}
			team, err := c.GetTeam(ctx)
			if err != nil {
				return err
			}
			return printer(cmd).Value(team, func() {
				fmt.Println("Members:")
				for _, m := range team.Members {
					fmt.Printf("  %s  %s  %s\n", m.UserID, m.Email, m.Role)
				}
				if len(team.PendingInvites) > 0 {
					fmt.Println("Pending invites:")
					for _, i := range team.PendingInvites {
						fmt.Printf("  %s  %s  %s\n", i.ID, i.Email, i.Role)
					}
				}
			})
		},
	}
}

func teamInviteCommand() *cli.Command {
	return &cli.Command{
		Name:      "invite",
		Usage:     "Invite a teammate by email (workspace owner only)",
		ArgsUsage: "--email <email> [--role member]",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "email", Required: true},
			&cli.StringFlag{Name: "role", Value: "member"},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			c, err := resolveClient(cmd)
			if err != nil {
				return err
			}
			invite, err := c.CreateTeamInvite(ctx, cmd.String("email"), cmd.String("role"))
			if err != nil {
				return err
			}
			return printer(cmd).Value(invite, func() {
				fmt.Printf("Invited %s as %s\n", invite.Email, invite.Role)
			})
		},
	}
}

func teamRoleCommand() *cli.Command {
	return &cli.Command{
		Name:      "role",
		Usage:     "Change a member's role",
		ArgsUsage: "<user-id> --role owner|member",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "role", Required: true},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			userID := cmd.Args().First()
			if userID == "" {
				return fmt.Errorf("usage: signalbin team role <user-id> --role owner|member")
			}
			c, err := resolveClient(cmd)
			if err != nil {
				return err
			}
			member, err := c.UpdateTeamMemberRole(ctx, userID, cmd.String("role"))
			if err != nil {
				return err
			}
			return printer(cmd).Value(member, func() {
				fmt.Printf("%s is now %s\n", member.Email, member.Role)
			})
		},
	}
}

func teamRemoveCommand() *cli.Command {
	return &cli.Command{
		Name:      "remove",
		Usage:     "Remove a member from the workspace",
		ArgsUsage: "<user-id>",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			userID := cmd.Args().First()
			if userID == "" {
				return fmt.Errorf("usage: signalbin team remove <user-id>")
			}
			if !confirm(cmd, fmt.Sprintf("Remove team member %s? This is immediate.", userID)) {
				return errAborted()
			}
			c, err := resolveClient(cmd)
			if err != nil {
				return err
			}
			if err := c.RemoveTeamMember(ctx, userID); err != nil {
				return err
			}
			printer(cmd).Line("Removed team member %s", userID)
			return nil
		},
	}
}
