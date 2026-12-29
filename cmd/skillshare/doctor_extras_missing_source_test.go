package main

import (
	"path/filepath"
	"testing"

	"skillshare/internal/config"
)

// An extra whose source folder is missing counts as an error in the
// summary, so the extras check itself must report error too; otherwise
// `doctor --json` shows "errors": 0 with a warning while the command
// exits 1 (#1855).
func TestCheckExtras_MissingSourceIsAnErrorCheck(t *testing.T) {
	root := t.TempDir()
	extras := []config.ExtraConfig{{
		Name:    "rules",
		Source:  filepath.Join(root, "does-not-exist"),
		Targets: []config.ExtraTargetConfig{{Path: filepath.Join(root, "target", "rules"), Mode: "symlink"}},
	}}
	result := &doctorResult{}

	captureStdout(t, func() {
		checkExtras(extras, result, false, filepath.Join(root, "skills"), filepath.Join(root, "extras"), "", "", func() error { return nil })
	})

	if result.errors != 1 {
		t.Fatalf("errors = %d; want 1", result.errors)
	}
	if len(result.checks) != 1 || result.checks[0].Name != "extras" {
		t.Fatalf("checks = %+v; want one extras check", result.checks)
	}
	if got := result.checks[0].Status; got != checkError {
		t.Fatalf("extras check status = %q; want %q so the JSON agrees with the exit code", got, checkError)
	}
}
