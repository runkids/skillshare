//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

func TestSharedPublicationPush(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	bare := testutil.SetupBareRemoteRepo(t, sb.Home)
	testutil.RunGit(t, sb.SourcePath, "init")
	testutil.ConfigureGitUser(t, sb.SourcePath)
	testutil.RunGit(t, sb.SourcePath, "remote", "add", "origin", bare)
	testutil.RunGit(t, sb.SourcePath, "commit", "--allow-empty", "-m", "initial")
	initial := testutil.RunGit(t, sb.SourcePath, "rev-parse", "HEAD")
	shared := filepath.Join(sb.SourcePath, "team.yaml")
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nshared: {path: " + shared + "}\n")
	token := "gh" + "p_" + strings.Repeat("a", 36)
	if err := os.WriteFile(shared, []byte("version: 1\n# "+token+"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"commit", "--dry-run"}, {"push", "--dry-run"}, {"commit"}, {"push"}} {
		result := sb.RunCLI(args...)
		result.AssertFailure(t)
		if out := result.Stdout + result.Stderr; !strings.Contains(out, "privacy") {
			t.Fatalf("%v: %s", args, out)
		}
		if got := testutil.RunGit(t, sb.SourcePath, "rev-parse", "HEAD"); got != initial {
			t.Fatal("HEAD changed")
		}
		if got := testutil.RunGit(t, sb.SourcePath, "diff", "--cached", "--name-only"); got != "" {
			t.Fatal("index changed")
		}
	}
	testutil.RunGit(t, sb.SourcePath, "add", "team.yaml")
	testutil.RunGit(t, sb.SourcePath, "commit", "-m", "unsafe")
	if err := os.WriteFile(shared, []byte("version: 1\nextras: []\n"), 0644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, sb.SourcePath, "add", "team.yaml")
	testutil.RunGit(t, sb.SourcePath, "commit", "-m", "clean")
	result := sb.RunCLI("push")
	result.AssertFailure(t)
	if out := result.Stdout + result.Stderr; !strings.Contains(out, "outgoing commits contain an unsafe shared file") || !strings.Contains(out, "git rebase -i "+initial[:7]) {
		t.Fatalf("push: %s", out)
	}
	if refs := testutil.RunGit(t, bare, "for-each-ref", "--format=%(refname)"); refs != "" {
		t.Fatalf("remote changed: %s", refs)
	}
}

func TestSharedPublicationPushPullRefusesRemoteInvalidFile(t *testing.T) {
	local := testutil.NewSandbox(t)
	defer local.Cleanup()
	bare := testutil.SetupBareRemoteRepo(t, local.Home)
	testutil.SeedRemoteBranch(t, local.Home, bare, "main", map[string]string{"team.yaml": "version: 1\n"})
	testutil.RunGit(t, "", "clone", bare, local.SourcePath)
	testutil.ConfigureGitUser(t, local.SourcePath)
	local.WriteConfig("source: " + local.SourcePath + "\ntargets: {}\nshared: {path: " + filepath.Join(local.SourcePath, "team.yaml") + "}\n")
	other := filepath.Join(t.TempDir(), "other")
	testutil.RunGit(t, "", "clone", bare, other)
	testutil.ConfigureGitUser(t, other)
	if err := os.WriteFile(filepath.Join(other, "team.yaml"), []byte("version: 2\n"), 0644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, other, "commit", "-am", "invalid")
	testutil.RunGit(t, other, "push")
	before := testutil.RunGit(t, bare, "show-ref")
	result := local.RunCLI("push", "--pull")
	result.AssertFailure(t)
	if out := result.Stdout + result.Stderr; !strings.Contains(out, "unavailable: version") {
		t.Fatalf("refusal: %s", out)
	}
	if after := testutil.RunGit(t, bare, "show-ref"); after != before {
		t.Fatalf("remote changed: %s", after)
	}
}

func TestSharedPublicationPushPullRefusesBeforeMerge(t *testing.T) {
	local := testutil.NewSandbox(t)
	defer local.Cleanup()
	bare := testutil.SetupBareRemoteRepo(t, local.Home)
	testutil.SeedRemoteBranch(t, local.Home, bare, "main", map[string]string{"team.yaml": "version: 1\n"})
	testutil.RunGit(t, "", "clone", bare, local.SourcePath)
	testutil.ConfigureGitUser(t, local.SourcePath)
	shared := filepath.Join(local.SourcePath, "team.yaml")
	local.WriteConfig("source: " + local.SourcePath + "\ntargets: {}\nshared: {path: " + shared + "}\n")
	token := "gh" + "p_" + strings.Repeat("a", 36)
	if err := os.WriteFile(shared, []byte("version: 1\n# "+token+"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, local.SourcePath, "commit", "-am", "unsafe")
	if err := os.WriteFile(shared, []byte("version: 1\n"), 0644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, local.SourcePath, "commit", "-am", "clean")
	before := testutil.RunGit(t, local.SourcePath, "rev-parse", "HEAD")
	other := filepath.Join(t.TempDir(), "other")
	testutil.RunGit(t, "", "clone", bare, other)
	testutil.ConfigureGitUser(t, other)
	if err := os.WriteFile(filepath.Join(other, "remote.txt"), []byte("remote"), 0644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, other, "add", "remote.txt")
	testutil.RunGit(t, other, "commit", "-m", "remote")
	testutil.RunGit(t, other, "push")
	result := local.RunCLI("push", "--pull")
	result.AssertFailure(t)
	if got := testutil.RunGit(t, local.SourcePath, "rev-parse", "HEAD"); got != before {
		t.Fatalf("HEAD changed before refusal: %s -> %s; output: %s %s", before, got, result.Stdout, result.Stderr)
	}
}
