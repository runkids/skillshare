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

	if err := os.WriteFile(filepath.Join(src, "zulu", "manual.md"), []byte("Fixed"), 0644); err != nil {
		t.Fatal(err)
	}
	writeSkillMD(t, filepath.Join(src, "alpha"), "Revised")
	result, err := SyncTargetCopy("test", target, src, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Updated) != 1 || result.Updated[0] != "alpha" || len(result.KeptLocal) != 0 {
		t.Fatalf("expected alpha updated and no local overrides, got %+v", result)
	}
	data, err := os.ReadFile(filepath.Join(target.Path, "alpha", "SKILL.md"))
	if err != nil || string(data) != "Revised" {
		t.Fatalf("alpha after retry = %q, err = %v", data, err)
	}
}

func TestCopySkillToTarget_RemovesIncompleteCopy(t *testing.T) {
	src := t.TempDir()
	skill := filepath.Join(src, "alpha")
	writeSkillMD(t, skill, "Original")
	if err := os.Symlink("manual.md", filepath.Join(skill, "guide.md")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	target := config.TargetConfig{Path: t.TempDir(), Mode: "copy"}
	dst := filepath.Join(target.Path, "alpha")
	if err := copySkillToTarget(skill, dst, "", nil); err == nil {
		t.Fatal("expected broken link to fail the copy")
	}
	if _, err := os.Stat(dst); !os.IsNotExist(err) {
		t.Fatalf("incomplete copy left behind: %v", err)
	}
	if err := os.WriteFile(filepath.Join(skill, "manual.md"), []byte("Fixed"), 0644); err != nil {
		t.Fatal(err)
	}
	result, err := SyncTargetCopy("test", target, src, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Copied) != 1 || result.Copied[0] != "alpha" {
		t.Fatalf("expected retry to copy alpha, got %+v", result)
	}
}
