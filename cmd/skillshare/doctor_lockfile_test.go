package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/install"
)

func setupTestProjectDir(t *testing.T) (string, string) {
	t.Helper()
	root := t.TempDir()
	projDir := filepath.Join(root, ".skillshare")
	skillsDir := filepath.Join(projDir, "skills")
	if err := os.MkdirAll(skillsDir, 0755); err != nil {
		t.Fatal(err)
	}
	cfg := "targets:\n  - claude\n"
	if err := os.WriteFile(filepath.Join(projDir, "config.yaml"), []byte(cfg), 0644); err != nil {
		t.Fatal(err)
	}
	return root, projDir
}

func TestCheckProjectLockfile_InvalidJSON(t *testing.T) {
	root, projDir := setupTestProjectDir(t)
	broken := "{\n<<<<<<< HEAD\n  \"version\": 1\n"
	if err := os.WriteFile(filepath.Join(projDir, install.LockFileName), []byte(broken), 0644); err != nil {
		t.Fatal(err)
	}

	result := &doctorResult{}
	output := captureStdout(t, func() { checkProjectLockfile(root, result) })

	if result.errors != 1 {
		t.Fatalf("errors = %d, want 1", result.errors)
	}
	if len(result.checks) != 1 || result.checks[0].Name != "lockfile" || result.checks[0].Status != checkError {
		t.Fatalf("unexpected checks: %+v", result.checks)
	}
	if !strings.Contains(result.checks[0].Message, "invalid "+install.LockFileName) {
		t.Fatalf("unexpected error message: %q", result.checks[0].Message)
	}
	if !strings.Contains(output, "Lockfile") {
		t.Fatalf("missing Lockfile row in output: %q", output)
	}
}

func TestCheckProjectLockfile_MissingOrValid(t *testing.T) {
	root, projDir := setupTestProjectDir(t)

	result := &doctorResult{}
	captureStdout(t, func() { checkProjectLockfile(root, result) })
	if result.errors != 0 || result.warnings != 0 || len(result.checks) != 0 {
		t.Fatalf("missing lockfile should pass silently, got errors=%d warnings=%d checks=%+v",
			result.errors, result.warnings, result.checks)
	}

	valid := `{"version":1,"skills":{}}`
	if err := os.WriteFile(filepath.Join(projDir, install.LockFileName), []byte(valid), 0644); err != nil {
		t.Fatal(err)
	}
	result = &doctorResult{}
	captureStdout(t, func() { checkProjectLockfile(root, result) })
	if result.errors != 0 || result.warnings != 0 || len(result.checks) != 0 {
		t.Fatalf("valid lockfile should pass silently, got errors=%d warnings=%d checks=%+v",
			result.errors, result.warnings, result.checks)
	}
}

func TestCmdCheckProject_InvalidLockfile(t *testing.T) {
	root, projDir := setupTestProjectDir(t)
	broken := "{\n<<<<<<< HEAD\n"
	if err := os.WriteFile(filepath.Join(projDir, install.LockFileName), []byte(broken), 0644); err != nil {
		t.Fatal(err)
	}

	err := cmdCheckProject(root, &checkOptions{})
	if err == nil || !strings.Contains(err.Error(), "invalid "+install.LockFileName) {
		t.Fatalf("expected invalid lockfile error, got: %v", err)
	}
}
