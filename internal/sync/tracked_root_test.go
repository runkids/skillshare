package sync

import (
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/config"
)

func syncTrackedRoot(t *testing.T, source, target, naming string) {
	t.Helper()
	cfg := config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: target, Mode: "merge", TargetNaming: naming}}
	if _, err := SyncTargetMerge("claude", cfg, source, false, false, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := PruneOrphanLinks(target, source, nil, nil, "claude", naming, false, false); err != nil {
		t.Fatal(err)
	}
}

func TestTrackedRootManualAlias(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	root := createTempSkill(t, source, "_tools", "pr")
	mustMkdir(t, filepath.Join(root.SourcePath, ".git"))
	alias := filepath.Join(target, "pr")
	if err := os.Symlink(root.SourcePath, alias); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	syncTrackedRoot(t, source, target, "flat")
	if !IsSymlinkToSource(alias, root.SourcePath) || !IsSymlinkToSource(filepath.Join(target, "_tools"), root.SourcePath) {
		t.Fatal("expected both the manual alias and the flat link")
	}
}

func TestTrackedRootInvalidTargets(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	root := createTempSkill(t, source, "_tools", "pr")
	mustMkdir(t, filepath.Join(root.SourcePath, ".git"))
	syncTrackedRoot(t, source, target, "standard")
	link := filepath.Join(target, "pr")
	if !IsSymlinkToSource(link, root.SourcePath) {
		t.Fatal("missing initial link")
	}
	if err := os.WriteFile(filepath.Join(root.SourcePath, "SKILL.md"), []byte("---\nname: pr\ntargets: {claude: true}\n---\n"), 0644); err != nil {
		t.Fatal(err)
	}
	syncTrackedRoot(t, source, target, "standard")
	if !IsSymlinkToSource(link, root.SourcePath) {
		t.Fatal("invalid targets pruned the existing link")
	}
}
