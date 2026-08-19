package cli

import "github.com/urfave/cli/v3"

// Commands returns every top-level command group, in roughly API-surface
// order.
func Commands() []*cli.Command {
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
	}
}
