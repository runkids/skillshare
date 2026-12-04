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
