package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/install"
	versionpkg "skillshare/internal/version"
)

func envValue(env []string, key string) (string, bool) {
	prefix := key + "="
	for i := len(env) - 1; i >= 0; i-- {
		item := env[i]
		if strings.HasPrefix(item, prefix) {
			return strings.TrimPrefix(item, prefix), true
		}
	}
	return "", false
}

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v (%s)", args, err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out))
}

func TestCommitSourceFiles_CommitFailureIsReturned(t *testing.T) {
	repo := t.TempDir()

	runGit(t, repo, "init")
	runGit(t, repo, "config", "user.email", "test@example.com")
	runGit(t, repo, "config", "user.name", "Test User")

	hookPath := filepath.Join(repo, ".git", "hooks", "pre-commit")
	if err := os.WriteFile(hookPath, []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatalf("write pre-commit hook: %v", err)
	}

	skillDir := filepath.Join(repo, "demo-skill")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatalf("mkdir skill dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("# Demo"), 0o644); err != nil {
		t.Fatalf("write SKILL.md: %v", err)
	}

	err := commitSourceFiles(repo, &config.Config{Source: repo})
	if err == nil {
		t.Fatal("expected commitSourceFiles to return error when git commit fails")
	}
	if !strings.Contains(err.Error(), "git commit failed") {
		t.Fatalf("expected git commit failure message, got: %v", err)
	}
}

func TestCommitSourceFiles_NoChangesReturnsNil(t *testing.T) {
	repo := t.TempDir()

	runGit(t, repo, "init")
	runGit(t, repo, "config", "user.email", "test@example.com")
	runGit(t, repo, "config", "user.name", "Test User")

	if err := os.WriteFile(filepath.Join(repo, ".gitignore"), []byte(".DS_Store\n"), 0o644); err != nil {
		t.Fatalf("write .gitignore: %v", err)
	}
	runGit(t, repo, "add", ".")
	runGit(t, repo, "commit", "-m", "initial")

	if err := commitSourceFiles(repo, &config.Config{Source: repo}); err != nil {
		t.Fatalf("expected nil error when nothing to commit, got: %v", err)
	}
}

func TestRemoteFetchEnv_DisablesInteractivePrompts(t *testing.T) {
	t.Setenv("GIT_SSH_COMMAND", "")
	env := remoteFetchEnv("https://github.com/org/repo.git", install.ParseOptions{})

	if v, ok := envValue(env, "GIT_TERMINAL_PROMPT"); !ok || v != "0" {
		t.Fatalf("expected GIT_TERMINAL_PROMPT=0, got %q (present=%v)", v, ok)
	}
	if v, ok := envValue(env, "GIT_ASKPASS"); !ok || v != "" {
		t.Fatalf("expected empty GIT_ASKPASS, got %q (present=%v)", v, ok)
	}
	if v, ok := envValue(env, "SSH_ASKPASS"); !ok || v != "" {
		t.Fatalf("expected empty SSH_ASKPASS, got %q (present=%v)", v, ok)
	}
	if v, ok := envValue(env, "GIT_SSH_COMMAND"); !ok || !strings.Contains(v, "BatchMode=yes") {
		t.Fatalf("expected default GIT_SSH_COMMAND with BatchMode=yes, got %q (present=%v)", v, ok)
	}
	if v, ok := envValue(env, "LC_ALL"); !ok || v != "C" {
		t.Fatalf("expected LC_ALL=C for locale-independent git output, got %q (present=%v)", v, ok)
	}
}

func TestRemoteFetchEnv_RespectsExistingSSHCommand(t *testing.T) {
	custom := "ssh -i /tmp/custom-key"
	t.Setenv("GIT_SSH_COMMAND", custom)

	env := remoteFetchEnv("https://github.com/org/repo.git", install.ParseOptions{})
	if v, ok := envValue(env, "GIT_SSH_COMMAND"); !ok || v != custom {
		t.Fatalf("expected existing GIT_SSH_COMMAND to be preserved, got %q (present=%v)", v, ok)
	}
}

// A skillshare folder that is a link (here a dangling one, which
// hasBuiltinSkill does not count) is refused before the download, so neither
// the install nor the fallback writes into its target.
func TestInstallBuiltinSkill_RefusesLinkedFolder(t *testing.T) {
	source := t.TempDir()
	external := filepath.Join(t.TempDir(), "elsewhere")
	if err := os.Symlink(external, filepath.Join(source, "skillshare")); err != nil {
		t.Fatal(err)
	}
	if _, err := installBuiltinSkill(source); err == nil || !strings.Contains(err.Error(), "is a link") {
		t.Fatalf("installBuiltinSkill = %v, want a link refusal", err)
	}
	if _, err := os.Lstat(external); !os.IsNotExist(err) {
		t.Fatalf("link target was created: %v", err)
	}
}

// The dashboard can move the built-in skill into a folder; init must not install a second copy.
func TestHasBuiltinSkill_MovedIntoFolder(t *testing.T) {
	source := t.TempDir()
	writeSkill(t, source, "tools/skillshare")
	if !hasBuiltinSkill(source) {
		t.Fatal("hasBuiltinSkill = false for a skill moved into tools/")
	}
}

// The built-in skill is local to the machine when Git ignores it without
// tracking it and .metadata.json has no record of it (#1041), for a repo at the
// source (git_root: skills) or at the folder above it (git_root: root). A
// tracked .metadata.json that still records it gets its entry dropped once; a
// record outside Git is kept current as before.
func TestBuiltinSkillLocalOnly(t *testing.T) {
	ignore := func(t *testing.T, dir, rule string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(rule+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tests := []struct {
		name       string
		setup      func(t *testing.T) (source string)
		want       bool
		dropRecord bool
	}{
		{"git_root root, not installed yet", func(t *testing.T) string {
			repo := t.TempDir()
			runGit(t, repo, "init", "-q")
			ignore(t, repo, "skills/skillshare/")
			source := filepath.Join(repo, "skills")
			if err := os.Mkdir(source, 0o755); err != nil {
				t.Fatal(err)
			}
			return source
		}, true, false},
		{"git_root skills, installed", func(t *testing.T) string {
			source := t.TempDir()
			runGit(t, source, "init", "-q")
			ignore(t, source, "skillshare/")
			writeSkill(t, source, "skillshare")
			return source
		}, true, false},
		{"moved into a folder", func(t *testing.T) string {
			source := t.TempDir()
			runGit(t, source, "init", "-q")
			ignore(t, source, "tools/skillshare/")
			writeSkill(t, source, "tools/skillshare")
			return source
		}, true, false},
		{"ignored but still tracked", func(t *testing.T) string {
			source := t.TempDir()
			runGit(t, source, "init", "-q")
			writeSkill(t, source, "skillshare")
			runGit(t, source, "add", "skillshare")
			ignore(t, source, "skillshare/")
			return source
		}, false, false},
		{"ignored but recorded outside Git", func(t *testing.T) string {
			source := t.TempDir()
			runGit(t, source, "init", "-q")
			ignore(t, source, "skillshare/")
			store := install.NewMetadataStore()
			store.Set("skillshare", &install.MetadataEntry{Source: skillshareSkillSource})
			if err := store.Save(source); err != nil {
				t.Fatal(err)
			}
			return source
		}, false, false},
		{"ignored but recorded in a tracked .metadata.json", func(t *testing.T) string {
			source := t.TempDir()
			runGit(t, source, "init", "-q")
			ignore(t, source, "skillshare/")
			store := install.NewMetadataStore()
			store.Set("skillshare", &install.MetadataEntry{Source: skillshareSkillSource})
			if err := store.Save(source); err != nil {
				t.Fatal(err)
			}
			runGit(t, source, "add", install.MetadataFileName)
			return source
		}, true, true},
		{"whole source ignored, .metadata.json too", func(t *testing.T) string {
			repo := t.TempDir()
			runGit(t, repo, "init", "-q")
			ignore(t, repo, "skills/")
			source := filepath.Join(repo, "skills")
			writeSkill(t, source, "skillshare")
			return source
		}, false, false},
		{"not ignored", func(t *testing.T) string {
			source := t.TempDir()
			runGit(t, source, "init", "-q")
			return source
		}, false, false},
		{"not a repo", func(t *testing.T) string { return t.TempDir() }, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := tt.setup(t)
			skill, found := versionpkg.FindLocalSkill(source)
			dir := filepath.Join(source, "skillshare")
			if found {
				dir = skill.Dir
			}
			localOnly, dropRecord := builtinSkillLocalOnly(source, dir)
			if localOnly != tt.want || dropRecord != tt.dropRecord {
				t.Errorf("builtinSkillLocalOnly = %v, %v; want %v, %v", localOnly, dropRecord, tt.want, tt.dropRecord)
			}
		})
	}
}

func TestDropBuiltinSkillRecord_KeepsOtherEntries(t *testing.T) {
	source := t.TempDir()
	store := install.NewMetadataStore()
	store.Set("tools/skillshare", &install.MetadataEntry{Source: skillshareSkillSource})
	store.Set("pdf", &install.MetadataEntry{Source: "github.com/acme/skills/pdf"})
	if err := store.Save(source); err != nil {
		t.Fatal(err)
	}
	if err := dropBuiltinSkillRecord(source, filepath.Join(source, "tools", "skillshare")); err != nil {
		t.Fatal(err)
	}
	if got := install.LoadMetadataOrNew(source).List(); len(got) != 1 || got[0] != "pdf" {
		t.Errorf("entries = %v, want [pdf]", got)
	}
}

func TestCommitSourceFiles_WarnsSourceLinkAtConfigRoot(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	repo := config.BaseDir()
	skills := filepath.Join(repo, "skills")
	if err := os.MkdirAll(skills, 0755); err != nil {
		t.Fatal(err)
	}
	runGit(t, repo, "init", "-q")
	runGit(t, repo, "config", "user.email", "test@example.com")
	runGit(t, repo, "config", "user.name", "Test User")
	if err := os.Symlink(t.TempDir(), filepath.Join(skills, "_dev-skills")); err != nil {
		t.Fatal(err)
	}
	output := captureStdout(t, func() {
		if err := commitSourceFiles(repo, &config.Config{GitRoot: "root", Source: skills}); err != nil {
			t.Fatal(err)
		}
	})
	if strings.Count(output, "init will stage source link") != 1 || !strings.Contains(output, "/skills/_dev-skills") {
		t.Fatalf("warning: %s", output)
	}
	if got := runGit(t, repo, "ls-tree", "--name-only", "HEAD", "skills/_dev-skills"); got != "skills/_dev-skills" {
		t.Fatalf("link was not committed: %s", got)
	}

	moved := filepath.Join(t.TempDir(), "skills")
	if err := os.Rename(skills, moved); err != nil {
		t.Fatal(err)
	}
	head := runGit(t, repo, "rev-parse", "HEAD")
	err := commitSourceFiles(repo, &config.Config{GitRoot: "root", Source: moved})
	if err == nil || !strings.Contains(err.Error(), "skills/_dev-skills") {
		t.Fatalf("expected removal guidance, got %v", err)
	}
	if runGit(t, repo, "rev-parse", "HEAD") != head || runGit(t, repo, "diff", "--cached", "--name-only") != "" {
		t.Fatal("init staged or committed the removal")
	}
}

func TestCommitSourceFiles_LeftoverIsNothingToCommit(t *testing.T) {
	repo := t.TempDir()
	runGit(t, repo, "init")
	runGit(t, repo, "config", "user.email", "test@example.com")
	runGit(t, repo, "config", "user.name", "Test User")
	runGit(t, repo, "commit", "--allow-empty", "-m", "initial")
	leftover := filepath.Join(repo, ".skillshare-notes.old.dnrfdebdvb94")
	if err := os.MkdirAll(leftover, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(leftover, "SKILL.md"), []byte("# old"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := commitSourceFiles(repo, &config.Config{Source: repo}); err != nil {
		t.Fatalf("expected nil error when only a leftover is there, got: %v", err)
	}
	if out, err := exec.Command("git", "-C", repo, "ls-files").Output(); err != nil || len(out) != 0 {
		t.Errorf("committed %q, %v, want nothing", out, err)
	}
}

func TestApplyInitPlan_CountsExistingSkillsInSource(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	source := filepath.Join(t.TempDir(), "skills")
	writeSkill(t, source, "alpha")
	writeSkill(t, source, "beta")

	p := &initPlan{base: source, mode: "merge"}
	res, err := applyInitPlan(p)
	if err != nil {
		t.Fatalf("applyInitPlan: %v", err)
	}
	if res.existing != 2 {
		t.Fatalf("res.existing = %d, want 2", res.existing)
	}

	out := captureStdout(t, func() {
		printInitDone(p, res)
	})
	if !strings.Contains(out, "2 existing") {
		t.Errorf("output = %q, want %q", out, "2 existing")
	}
	if strings.Contains(out, "empty") {
		t.Errorf("output unexpectedly reports empty: %q", out)
	}
}

func TestPrintInitDone_EmptyWhenNoSkillsPresent(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	source := filepath.Join(t.TempDir(), "skills")
	if err := os.MkdirAll(filepath.Join(source, "not-a-skill"), 0o755); err != nil {
		t.Fatal(err)
	}

	p := &initPlan{base: source, mode: "merge"}
	res, err := applyInitPlan(p)
	if err != nil {
		t.Fatalf("applyInitPlan: %v", err)
	}
	if res.existing != 0 {
		t.Fatalf("res.existing = %d, want 0", res.existing)
	}

	out := captureStdout(t, func() {
		printInitDone(p, res)
	})
	if !strings.Contains(out, "empty") {
		t.Errorf("output = %q, want %q", out, "empty")
	}
}
