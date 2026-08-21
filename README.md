# signalbin-cli

The official command-line client for [SignalBin](https://signalbin.work) - manage endpoints,
mock rules, destinations, and webhook history, and forward live webhooks to your local machine.

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/starfront-ventures/signalbin-cli/main/install.sh | sh
```

Installs the latest release to `~/.local/bin`, warning if that directory isn't already on your
`PATH`. Set `SIGNALBIN_INSTALL_DIR` to install somewhere else, e.g. a system directory like
`/usr/local/bin` (`sudo` is used automatically if it isn't writable). Linux and macOS only -
Windows users should download a binary from the
[releases page](https://github.com/starfront-ventures/signalbin-cli/releases) instead.

Alternatives:

```sh
# Build from source
go install github.com/starfront-ventures/signalbin-cli/cmd/signalbin@latest

# Or download a binary directly from the releases page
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
signalbin listen <endpoint-id> --forward http://localhost:3000
```

This is the SignalBin equivalent of `stripe listen --forward-to`: it streams every webhook
captured on the given endpoint and forwards it to your local server as it arrives. While
connected, a read-only "CLI (hostname)" destination appears in the endpoint's destination list
in the web UI for visibility, and disappears when you disconnect. Each local delivery is also
recorded so it shows up in the same replay history as manual replays and configured destinations.

`--forward` is optional - without it, `listen` just prints each captured webhook as it arrives,
with nothing delivered or recorded:

```sh
signalbin listen <endpoint-id>
```

## Shell completion

```sh
# bash - add to ~/.bashrc
source <(signalbin completion bash)

# zsh - add to ~/.zshrc
source <(signalbin completion zsh)

# fish
signalbin completion fish > ~/.config/fish/completions/signalbin.fish
```

## Updating

```sh
signalbin update          # check for and install the latest release
signalbin update --check  # only report whether a newer version is available
```

Downloads the release archive for your platform from GitHub, verifies its checksum, and replaces
the running binary in place. Not available if you installed via `go install` into a
read-only or unwritable location - reinstall with `go install ...@latest` instead in that case.

## Command groups

`auth`, `stats`, `endpoints`, `mock-rules`, `destinations`, `samples`, `webhooks`, `listen`,
`billing`, `team`, `update`. Run `signalbin <group> --help` for the full command reference, or see
the [SignalBin API docs](https://signalbin.work/llms.txt).

## Global flags

- `--token` / `$SIGNALBIN_TOKEN` - overrides the token saved by `auth login`
- `--server` / `$SIGNALBIN_SERVER` - default `https://signalbin.work`
- `--json` - machine-readable output on every command
- `-y` / `--yes` - skip confirmation prompts on destructive commands
