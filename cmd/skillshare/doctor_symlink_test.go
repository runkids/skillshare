package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCheckSymlinkSupport_IgnoresFilesOthersLeftInTheTempFolder(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	t.Setenv("TMP", tmp) // Windows
	// The name an older release used for its test link, which it cannot remove here.
	if err := os.MkdirAll(filepath.Join(tmp, "skillshare_symlink_test", "kept"), 0o755); err != nil {
		t.Fatal(err)
	}

	result := &doctorResult{}
	captureStdout(t, func() { checkSymlinkSupport(result) })

	if result.errors != 0 {
		t.Errorf("link support reported as missing: %+v", result.checks)
	}
	entries, err := os.ReadDir(tmp)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("doctor left files in the temporary folder: %v", entries)
	}
}

func TestCheckSymlinkSupport_MakesAMissingTempFolder(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "new")
	t.Setenv("TMPDIR", tmp)
	t.Setenv("TMP", tmp) // Windows

	result := &doctorResult{}
	captureStdout(t, func() { checkSymlinkSupport(result) })

	if result.errors != 0 {
		t.Errorf("link support reported as missing: %+v", result.checks)
	}
}
