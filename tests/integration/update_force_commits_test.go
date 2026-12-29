//go:build !online

package integration

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

// Issue 1498: update --all --force dropped a commit made in a tracked repo and
// reported success. A commit that conflicts with upstream is reported instead.
func TestUpdate_AllForce_KeepsCommitsInTrackedRepo(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	setupGlobalConfig(sb)

	const base = "---\nname: guide\ndescription: Write notes\n---\n# Guide\n\nOne\n\nTwo\n\nThree\n"
	remote := testutil.SetupBareRemoteRepo(t, sb.Root)
	testutil.SeedRemoteBranch(t, sb.Root, remote, "main", map[string]string{"guide/SKILL.md": base})
	seed := filepath.Join(sb.Root, "seed-main")
	sb.RunCLI("install", "file://"+remote, "--track", "--name", "team").AssertSuccess(t)
	repo := filepath.Join(sb.SourcePath, "_team")
	testutil.ConfigureGitUser(t, repo)

	edit := func(dir, old, new string) {
		t.Helper()
		path := filepath.Join(dir, "guide", "SKILL.md")
		data, err := os.ReadFile(path)
		if err != nil || !strings.Contains(string(data), old) {
			t.Fatalf("%s has no %q: %v", path, old, err)
		}
		if err := os.WriteFile(path, []byte(strings.Replace(string(data), old, new, 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		testutil.RunGit(t, dir, "commit", "-am", new)
	}
	skill := func() string { return sb.ReadFile(filepath.Join(repo, "guide", "SKILL.md")) }

	edit(repo, "One", "One, our rule")
	edit(seed, "Three", "Three, upstream")
	testutil.RunGit(t, seed, "push", "origin", "HEAD:main")
	sb.RunCLI("update", "--all", "--force").AssertSuccess(t)
	if got := skill(); !strings.Contains(got, "our rule") || !strings.Contains(got, "Three, upstream") {
		t.Fatalf("after --all --force:\n%s", got)
	}

	edit(seed, "One", "One, their rule")
	testutil.RunGit(t, seed, "push", "origin", "HEAD:main")
	head := testutil.RunGit(t, repo, "rev-parse", "HEAD")
	for _, args := range [][]string{{"update", "--all", "--force"}, {"update", "_team", "--force"}, {"update", "_team"}} {
		result := sb.RunCLI(args...)
		result.AssertFailure(t)
		result.AssertAnyOutputContains(t, "your commits conflict with upstream in guide/SKILL.md")
		result.AssertOutputNotContains(t, "try --force")
	}
	if got := testutil.RunGit(t, repo, "rev-parse", "HEAD"); got != head || !strings.Contains(skill(), "our rule") {
		t.Fatalf("a conflict changed the checkout: %s, want %s", got, head)
	}

	// Two repos take the batch path, which still updates the other one.
	other := testutil.SetupBareRemoteRepo(t, filepath.Join(sb.Root, "other"))
	testutil.SeedRemoteBranch(t, filepath.Join(sb.Root, "other"), other, "main", map[string]string{"extra/SKILL.md": strings.ReplaceAll(base, "guide", "extra")})
	sb.RunCLI("install", "file://"+other, "--track", "--name", "other").AssertSuccess(t)
	batch := sb.RunCLI("update", "--all", "--force")
	batch.AssertFailure(t)
	batch.AssertAnyOutputContains(t, "_team: your commits conflict with upstream in guide/SKILL.md")
	batch.AssertAnyOutputContains(t, "1 tracked repo not updated: local commits conflict with upstream")

	result := sb.RunCLI("update", "--all", "--force", "--json")
	result.AssertFailure(t)
	var out struct {
		Items []struct{ Name, Type, Status string }
	}
	if err := json.Unmarshal([]byte(result.Stdout), &out); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, result.Stdout)
	}
	found := false
	for _, item := range out.Items {
		found = found || item.Name == "_team" && item.Type == "repo" && item.Status == "conflict"
	}
	if !found {
		t.Errorf("no conflict item for _team: %+v", out.Items)
	}
}
