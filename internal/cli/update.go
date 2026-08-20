package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/starfront-ventures/signalbin-cli/internal/selfupdate"
)

// UpdateCommand takes the currently running binary's bare version (e.g.
// "v0.1.0", or "dev" for a non-release build) so it can be compared against
// the latest published release tag.
func UpdateCommand(currentVersion string) *cli.Command {
	return &cli.Command{
		Name:  "update",
		Usage: "Update signalbin to the latest released version",
		Description: `Downloads the latest signalbin-cli release for this platform from
GitHub, verifies its checksum, and replaces the running binary in place.
Requires write access to the directory the binary lives in.`,
		Flags: []cli.Flag{
			&cli.BoolFlag{Name: "check", Usage: "Only report whether a newer version is available"},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			release, err := selfupdate.Latest(ctx)
			if err != nil {
				return err
			}

			// goreleaser's ldflags-injected version and Go's own module
			// version (the runtime/debug.ReadBuildInfo fallback for `go
			// install`) both omit or include a leading "v" inconsistently
			// with the GitHub tag - normalize before comparing.
			if strings.TrimPrefix(release.TagName, "v") == strings.TrimPrefix(currentVersion, "v") {
				printer(cmd).Line("Already on the latest version (%s).", currentVersion)
				return nil
			}

			printer(cmd).Line("%s -> %s available.", currentVersion, release.TagName)
			if cmd.Bool("check") {
				return nil
			}
			if !confirm(cmd, fmt.Sprintf("Install %s?", release.TagName)) {
				return errAborted()
			}

			if err := selfupdate.Apply(ctx, release); err != nil {
				return fmt.Errorf("update failed: %w", err)
			}
			printer(cmd).Line("Updated to %s. Restart any running signalbin process to pick it up.", release.TagName)
			return nil
		},
	}
}
