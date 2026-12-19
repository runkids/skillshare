//go:build !windows

package trackedsetup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
)

func TestRejectDirectoryLinkedAgentDestination(t *testing.T) {
	cfg, root := fixture(t)
	destination := filepath.Join(t.TempDir(), "agents")
	if err := os.Symlink(filepath.Dir(root), destination); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	target := cfg.Targets["claude"]
	target.Agents = &config.ResourceTargetConfig{Path: destination}
	cfg.Targets["claude"] = target

	if _, err := Discover(cfg, root, root, "agents@claude"); err == nil || !strings.Contains(err.Error(), "directory link") {
		t.Fatalf("expected directory link refusal, got %v", err)
	}
}

func TestApplyRejectsDirectoryLinkChangedAfterReview(t *testing.T) {
	cfg, root := fixture(t)
	p, err := Discover(cfg, root, root, "agents@claude")
	if err != nil {
		t.Fatal(err)
	}
	target := p.Agents[0].Targets[0].Path
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		t.Fatal(err)
	}
	linked := filepath.Join(t.TempDir(), "agents")
	if err := os.Mkdir(linked, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(linked, target); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := p.Apply(cfg, root, p.Revision); err == nil || !strings.Contains(err.Error(), "changed after preview") {
		t.Fatalf("expected apply refusal after destination changed, got %v", err)
	}
}

func TestRejectPendingAgentDeclaration(t *testing.T) {
	cfg, root := fixture(t)
	first, err := Discover(cfg, root, root, "agents@claude")
	if err != nil {
		t.Fatal(err)
	}
	if err := first.Apply(cfg, root, first.Revision); err != nil {
		t.Fatal(err)
	}

	other := filepath.Join(filepath.Dir(root), "_other")
	if err := os.MkdirAll(filepath.Join(other, "agents", "claude"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(other, "agents", "claude", "a.md"), []byte("other"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Discover(cfg, other, other, "agents@claude"); err == nil || !strings.Contains(err.Error(), "already declared") {
		t.Fatalf("expected pending declaration conflict, got %v", err)
	}
}
