package cli

import (
	"context"
	"testing"

	"github.com/urfave/cli/v3"

	"github.com/starfront-ventures/signalbin-cli/internal/config"
)

func resolveClientForTest(t *testing.T, args []string) (token, server string, err error) {
	t.Helper()
	cmd := &cli.Command{
		Name: "test",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "server", Value: config.DefaultServer},
			&cli.StringFlag{Name: "token"},
		},
		Action: func(_ context.Context, cmd *cli.Command) error {
			c, actionErr := resolveClient(cmd)
			err = actionErr
			if c != nil {
				token, server = c.Token, c.BaseURL
			}
			return nil
		},
	}
	if runErr := cmd.Run(context.Background(), append([]string{"test"}, args...)); runErr != nil {
		t.Fatalf("cmd.Run: %v", runErr)
	}
	return token, server, err
}

// TestResolveClientPrefersExplicitFlagsOverSavedConfig locks in the fix for a
// bug where resolveClient used "server == config.DefaultServer" as a proxy
// for "the --server flag was not set". That broke the moment a user
// explicitly passed --server pointing at the default value while a saved
// config named a different server - the explicit flag was silently
// overridden. IsSet, not a value comparison, is the only reliable signal.
func TestResolveClientPrefersExplicitFlagsOverSavedConfig(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := config.Save(config.Config{Server: "https://saved.example.com", Token: "sb_live_saved"}); err != nil {
		t.Fatalf("seed config: %v", err)
	}

	token, server, err := resolveClientForTest(t, []string{
		"--server", config.DefaultServer,
		"--token", "sb_live_explicit",
	})
	if err != nil {
		t.Fatalf("resolveClient: %v", err)
	}
	if token != "sb_live_explicit" {
		t.Errorf("token = %q, want explicit flag value", token)
	}
	if server != config.DefaultServer {
		t.Errorf("server = %q, want explicit flag value %q (not the saved config's server)", server, config.DefaultServer)
	}
}

func TestResolveClientFallsBackToSavedConfigWhenFlagsUnset(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := config.Save(config.Config{Server: "https://saved.example.com", Token: "sb_live_saved"}); err != nil {
		t.Fatalf("seed config: %v", err)
	}

	token, server, err := resolveClientForTest(t, nil)
	if err != nil {
		t.Fatalf("resolveClient: %v", err)
	}
	if token != "sb_live_saved" {
		t.Errorf("token = %q, want saved config value", token)
	}
	if server != "https://saved.example.com" {
		t.Errorf("server = %q, want saved config value", server)
	}
}

func TestResolveClientErrorsWithNoTokenAnywhere(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	_, _, err := resolveClientForTest(t, nil)
	if err == nil {
		t.Fatal("expected an error when no token is configured, got nil")
	}
}
