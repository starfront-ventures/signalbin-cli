# signalbin-cli

The official command-line client for [SignalBin](https://signalbin.work) - manage endpoints,
mock rules, destinations, and webhook history, and forward live webhooks to your local machine.

## Install

Download a binary from the [releases page](https://github.com/starfront-ventures/signalbin-cli/releases),
or build from source:

```sh
go install github.com/starfront-ventures/signalbin-cli/cmd/signalbin@latest
```

## Getting started

Create an API token in the SignalBin web app under **Settings -> API Tokens** (this requires
signing in - the CLI cannot create its own tokens), then:

```sh
signalbin auth login --token sb_live_...
signalbin auth whoami
```

## Forward webhooks to your local machine

```sh
signalbin listen --endpoint <endpoint-id> --forward http://localhost:3000
```

This is the SignalBin equivalent of `stripe listen --forward-to`: it streams every webhook
captured on the given endpoint and forwards it to your local server as it arrives. While
connected, a read-only "CLI (hostname)" destination appears in the endpoint's destination list
in the web UI for visibility, and disappears when you disconnect. Each local delivery is also
recorded so it shows up in the same replay history as manual replays and configured destinations.

## Command groups

`auth`, `stats`, `endpoints`, `mock-rules`, `destinations`, `samples`, `webhooks`, `listen`,
`billing`, `team`. Run `signalbin <group> --help` for the full command reference, or see the
[SignalBin API docs](https://signalbin.work/llms.txt).

## Global flags

- `--token` / `$SIGNALBIN_TOKEN` - overrides the token saved by `auth login`
- `--server` / `$SIGNALBIN_SERVER` - default `https://signalbin.work`
- `--json` - machine-readable output on every command
- `-y` / `--yes` - skip confirmation prompts on destructive commands
