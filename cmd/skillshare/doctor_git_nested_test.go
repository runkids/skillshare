package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/testutil"
)

func TestCheckGitStatus_WarnsOnNestedGitRepos(t *testing.T) {
	source := t.TempDir()
	if err := os.WriteFile(filepath.Join(source, ".gitignore"), []byte("_team/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	initGitRepoForTest(t, source)

	// Hand-cloned nested git repository inside source (not ignored by .gitignore).
	vendor := filepath.Join(source, "vendor")
	if err := os.MkdirAll(vendor, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(vendor, "SKILL.md"), []byte("# vendor\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	initGitRepoForTest(t, vendor)

	// Ignored tracked repo (_team) must NOT be flagged as a blocking nested repo.
	team := filepath.Join(source, "_team")
	if err := os.MkdirAll(team, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(team, "SKILL.md"), []byte("# team\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	initGitRepoForTest(t, team)

	result := &doctorResult{}
	out := captureStdout(t, func() {
		checkGitStatus(&config.Config{Source: source}, result)
	})

	if result.warnings == 0 {
		t.Fatalf("expected warning for nested git repo, got warnings=0\nout:\n%s", out)
	}
	if !strings.Contains(out, "nested git repo") || !strings.Contains(out, "vendor") {
		t.Errorf("doctor output should warn about nested git repo 'vendor':\n%s", out)
	}
	if strings.Contains(out, "_team") {
		t.Errorf("doctor output should not flag ignored tracked repo '_team':\n%s", out)
	}
	if len(result.checks) != 1 || result.checks[0].Name != "git_status" || result.checks[0].Status != checkWarning {
		t.Fatalf("unexpected checks: %+v", result.checks)
	}
	if !strings.Contains(result.checks[0].Message, "vendor") || len(result.checks[0].Details) != 1 || result.checks[0].Details[0] != "vendor" {
		t.Errorf("check JSON should include nested repo detail 'vendor', got: %+v", result.checks[0])
	}
	if len(result.checks[0].Suggestions) == 0 {
		t.Errorf("expected remediation suggestion for nested git repo, got none")
	}
}

// The hint is copied into a shell, so a folder name must not run there.
func TestCheckGitStatus_QuotesNestedRepoInHint(t *testing.T) {
	source := t.TempDir()
	testutil.RunGit(t, source, "init")
	vendor := filepath.Join(source, "a $(b)")
	if err := os.MkdirAll(vendor, 0o755); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, vendor, "init")

	_, _, _, _, suggestions := gitSourceStatus(&config.Config{Source: source})

	if want := "mv '" + filepath.Join(vendor, ".git") + "' "; len(suggestions) != 1 || !strings.Contains(suggestions[0], want) {
		t.Fatalf("suggestions = %q, want %q", suggestions, want)
	}
}
