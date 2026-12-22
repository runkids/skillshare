package sync

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
)

func TestSyncTargetCopy_RecordsCompletedCopiesOnError(t *testing.T) {
	src := t.TempDir()
	target := config.TargetConfig{Path: t.TempDir(), Mode: "copy"}
	writeSkillMD(t, filepath.Join(src, "alpha"), "Original")
	writeSkillMD(t, filepath.Join(src, "zulu"), "Original")
	if err := os.Symlink("manual.md", filepath.Join(src, "zulu", "guide.md")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	_, err := SyncTargetCopy("test", target, src, false, false)
	if err == nil || !strings.Contains(err.Error(), "failed to checksum source skill zulu") {
		t.Fatalf("expected zulu checksum failure, got %v", err)
	}
	manifest, err := ReadManifest(target.Path)
	if err != nil {
		t.Fatal(err)
	}
	if len(manifest.Managed) != 1 || manifest.Managed["alpha"] == "" {
		t.Fatalf("expected only alpha to be managed, got %v", manifest.Managed)
	}
}
