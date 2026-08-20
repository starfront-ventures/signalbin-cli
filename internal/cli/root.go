package cli

import "github.com/urfave/cli/v3"

// Commands returns every top-level command group, in roughly API-surface
// order. currentVersion is the running binary's bare version (e.g.
// "v0.1.0", or "dev" for a non-release build) - UpdateCommand needs it to
// tell whether a newer release is available.
func Commands(currentVersion string) []*cli.Command {
	return []*cli.Command{
		AuthCommand(),
		StatsCommand(),
		EndpointsCommand(),
		MockRulesCommand(),
		DestinationsCommand(),
		SamplesCommand(),
		WebhooksCommand(),
		ListenCommand(),
		BillingCommand(),
		TeamCommand(),
		UpdateCommand(currentVersion),
	}
}
