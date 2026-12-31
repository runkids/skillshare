package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/config"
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

func TestCheckSourceLogins(t *testing.T) {
	const clean, login = "https://example.com/o/r.git/x", "https://user:s3cret@example.com/o/r.git/x"
	for name, tt := range map[string]struct {
		config, lock  string
		configIsLocal bool
		want          []string
	}{
		"both files":           {config: login, lock: login, want: []string{"config.yaml: x", "skills.lock.json: x"}},
		"left in the lockfile": {config: clean, lock: login, want: []string{"skills.lock.json: x"}},
		"config not shared":    {config: login, lock: clean, configIsLocal: true},
		"none":                 {config: clean, lock: clean},
	} {
		t.Run(name, func(t *testing.T) {
			root, projDir := setupTestProjectDir(t)
			cfg := &config.ProjectConfig{Skills: []config.SkillEntry{{Name: "x", Source: tt.config}}}
			if err := cfg.Save(root); err != nil {
				t.Fatal(err)
			}
			lock := install.Lock{Skills: map[string]install.LockEntry{"x": {Source: tt.lock}}}
			if err := lock.Save(projDir); err != nil {
				t.Fatal(err)
			}
			if tt.configIsLocal {
				if err := os.WriteFile(filepath.Join(projDir, ".gitignore"), []byte("config.yaml\n"), 0644); err != nil {
					t.Fatal(err)
				}
			}
			result := &doctorResult{}
			output := captureStdout(t, func() { checkSourceLogins(root, result) })
			var got []string
			for _, check := range result.checks {
				got = append(got, check.Details...)
			}
			if !slices.Equal(got, tt.want) || result.warnings != min(1, len(tt.want)) {
				t.Errorf("details = %q, warnings = %d, want %q", got, result.warnings, tt.want)
			}
			if strings.Contains(output, "s3cret") {
				t.Errorf("the output repeats the login: %s", output)
			}
		})
	}
}
