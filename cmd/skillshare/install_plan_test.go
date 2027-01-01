package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/install"
)

func TestHandleGitInstall_SubdirPlan(t *testing.T) {
	for _, nested := range []bool{false, true} {
		t.Run(map[bool]string{false: "single", true: "collection"}[nested], func(t *testing.T) {
			repo := t.TempDir()
			subdir := ".claude/skills/explicit"
			paths := []string{"."}
			want := []installPlannedSkill{{Name: "explicit", Path: subdir}}
			if nested {
				paths = []string{"a", "b"}
				want = []installPlannedSkill{{Name: "a", Path: subdir + "/a"}, {Name: "b", Path: subdir + "/b"}}
			}
			for _, path := range paths {
				dir := filepath.Join(repo, subdir, path)
				if err := os.MkdirAll(dir, 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("# Skill"), 0644); err != nil {
					t.Fatal(err)
				}
			}
			initGitRepoForTest(t, repo)
			source := &install.Source{Type: install.SourceTypeGitHTTPS, Raw: "file://" + repo + "/" + subdir, CloneURL: "file://" + repo, Subdir: subdir, Name: "explicit"}
			cfg := &config.Config{Source: t.TempDir()}
			captureStdoutStderr(t, func() {
				summary, err := handleGitInstall(source, cfg, install.InstallOptions{DryRun: true, All: true, Force: true})
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(summary.PlannedSkills, want) {
					t.Fatalf("planned = %+v, want %+v", summary.PlannedSkills, want)
				}
			})
		})
	}
}

func TestHandleGitInstall_DryRunCloneURLAndBranch(t *testing.T) {
	repo := t.TempDir()
	subdir := "skills/review"
	dir := filepath.Join(repo, subdir)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("# Review"), 0644); err != nil {
		t.Fatal(err)
	}
	initGitRepoForTest(t, repo)
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, out)
		}
	}
	// Create a branch with a slash to verify resolved branch is returned.
	runGit("checkout", "-b", "feat/new")
	if err := os.WriteFile(filepath.Join(dir, "extra.md"), []byte("v2"), 0644); err != nil {
		t.Fatal(err)
	}
	runGit("add", ".")
	runGit("commit", "-m", "branch commit")

	cloneURL := "file://" + repo
	source := &install.Source{
		Type:     install.SourceTypeGitHTTPS,
		Raw:      cloneURL + "//" + subdir,
		CloneURL: cloneURL,
		Subdir:   subdir,
		Branch:   "feat/new",
		Name:     "review",
	}
	cfg := &config.Config{Source: t.TempDir()}
	var gotSummary installLogSummary
	captureStdoutStderr(t, func() {
		summary, err := handleGitInstall(source, cfg, install.InstallOptions{DryRun: true, All: true, Force: true})
		if err != nil {
			t.Fatal(err)
		}
		gotSummary = summary
	})
	if gotSummary.CloneURL != cloneURL {
		t.Fatalf("CloneURL = %q, want %q", gotSummary.CloneURL, cloneURL)
	}
	if gotSummary.Branch != "feat/new" {
		t.Fatalf("Branch = %q, want %q", gotSummary.Branch, "feat/new")
	}
	out := captureStdoutStderr(t, func() {
		if err := installOutputJSON(gotSummary, time.Now(), nil); err != nil {
			t.Fatal(err)
		}
	})
	var parsed map[string]any
	if err := json.Unmarshal([]byte(out), &parsed); err != nil {
		t.Fatalf("unmarshal install JSON: %v\n%s", err, out)
	}
	if parsed["clone_url"] != cloneURL || parsed["branch"] != "feat/new" {
		t.Fatalf("install JSON = %v, want clone_url=%q branch=%q", parsed, cloneURL, "feat/new")
	}
}
