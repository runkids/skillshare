//go:build !windows

package trackedsetup

import (
	"os"
	"strings"
	"testing"

	"skillshare/internal/config"
)

func TestReviewChangedConfig(t *testing.T) {
	cfg, root := fixture(t)
	p, err := Discover(cfg, root, root, "*")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(config.ConfigPath(), []byte("targets:\n  codex:\n    config_dir: /new\n"), 0600); err != nil {
		t.Fatal(err)
	}
	next, err := Discover(cfg, root, root, "*")
	if err != nil {
		t.Fatal(err)
	}
	if next.Apply(cfg, root, p.Revision) == nil {
		t.Fatal("accepted stale configuration")
	}
}

func TestReviewUnavailablePart(t *testing.T) {
	cfg, root := fixture(t)
	if _, err := Discover(cfg, root, root, "hooks@cluade"); err == nil || !strings.Contains(err.Error(), "hooks@cluade") {
		t.Fatalf("missing part name: %v", err)
	}
}
