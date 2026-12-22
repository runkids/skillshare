package main

import (
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/config"
)

func TestExtraTargetFindings_BrokenRemoval(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	if err := os.Symlink(filepath.Join(src, "drop.md"), filepath.Join(dst, "drop.md")); err != nil {
		t.Fatal(err)
	}
	errs, warnings := extraTargetFindings(config.ExtraConfig{Name: "notes"}, config.ExtraTargetConfig{Path: dst}, src, dst)
	if len(errs) != 1 || len(warnings) != 0 {
		t.Fatalf("expected only the broken link error, got %v, %v", errs, warnings)
	}
}
