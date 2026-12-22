package plugin

import (
	"context"
	"os"
	"testing"

	"skillshare/internal/opencode"
)

// The tests stand in for the OpenCode CLI by the name opencode, so the search must not
// find the copy OpenCode Desktop installed on the machine running them.
func TestMain(m *testing.M) {
	os.Setenv(opencode.CLIEnv, "opencode")
	os.Exit(m.Run())
}

// The default opencode is searched for, so plugin commands reach the CLI OpenCode Desktop
// bundles or the one SKILLSHARE_OPENCODE_CLI names, as hooks do.
func TestOpenCodeRunsTheCLIItFinds(t *testing.T) {
	t.Setenv(opencode.CLIEnv, "/opt/opencode-desktop")
	var ran string
	s := &Service{Run: func(_ context.Context, _ string, _ []string, bin string, _ ...string) ([]byte, error) {
		ran = bin
		return nil, nil
	}}
	s.ProjectRoot = t.TempDir()
	if _, err := s.run(context.Background(), "opencode", "--version"); err != nil || ran != "/opt/opencode-desktop" {
		t.Fatalf("ran %q, err = %v", ran, err)
	}
}

// An account's own cli is what it asked for, even the bare name opencode, so
// SKILLSHARE_OPENCODE_CLI does not replace it.
func TestOpenCodeAccountCLIIsNotSearched(t *testing.T) {
	t.Setenv(opencode.CLIEnv, "/opt/opencode-desktop")
	var ran string
	s := &Service{
		Accounts: map[string]Account{"opencode-work": {Agent: "opencode", Dir: t.TempDir(), CLI: "opencode"}},
		Run: func(_ context.Context, _ string, _ []string, bin string, _ ...string) ([]byte, error) {
			ran = bin
			return nil, nil
		},
	}
	if _, err := s.run(context.Background(), "opencode-work", "--version"); err != nil || ran != "opencode" {
		t.Fatalf("ran %q, err = %v", ran, err)
	}
}
