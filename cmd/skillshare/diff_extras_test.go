package main

import (
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/config"
)

func TestCollectExtrasDiff_SymlinkModeChecksTheFolderLink(t *testing.T) {
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "a.md"), []byte("# A"), 0644); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "rules")
	if err := os.Symlink(src, target); err != nil {
		t.Fatal(err)
	}
	extras := []config.ExtraConfig{{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: target, Mode: "symlink"}}}}

	got := collectExtrasDiff(extras, func(config.ExtraConfig) string { return src })
	if len(got) != 1 || !got[0].synced || len(got[0].items) != 0 {
		t.Errorf("a folder linked to the source: expected in sync, got %+v", got)
	}
}

// A project target's extras are linked with relative text, here written from
// the real folder behind a symlinked .claude.
func TestCollectExtrasDiff_MergeRelativeLinkInSync(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(root, ".skillshare", "extras", "rules")
	writeTestFile(t, src, "a.md", "# A")
	physical := filepath.Join(root, "storage", "nested", "claude")
	if err := os.MkdirAll(filepath.Join(physical, "rules"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(physical, filepath.Join(root, ".claude")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	rel, err := filepath.Rel(filepath.Join(physical, "rules"), filepath.Join(src, "a.md"))
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, ".claude", "rules")
	if err := os.Symlink(rel, filepath.Join(target, "a.md")); err != nil {
		t.Fatal(err)
	}
	extras := []config.ExtraConfig{{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: target, Mode: "merge"}}}}

	got := collectExtrasDiff(extras, func(config.ExtraConfig) string { return src })
	if len(got) != 1 || !got[0].synced || len(got[0].items) != 0 {
		t.Errorf("a synced relative link: expected in sync, got %+v", got)
	}
}

func TestCollectExtrasDiff_LeaveSymlinkMode(t *testing.T) {
	src := t.TempDir()
	file := filepath.Join(src, "a.md")
	if err := os.WriteFile(file, []byte("# A"), 0644); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "target")
	if err := os.Symlink(src, target); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"copy", "merge"} {
		extras := []config.ExtraConfig{{Name: "rules", Targets: []config.ExtraTargetConfig{{Path: target, Mode: mode}}}}
		got := collectExtrasDiff(extras, func(config.ExtraConfig) string { return src })
		if len(got) != 1 || len(got[0].items) != 1 || got[0].items[0].action != "add" {
			t.Errorf("%s: expected a pending addition, got %+v", mode, got)
		}
	}
}
