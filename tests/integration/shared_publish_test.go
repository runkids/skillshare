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
	a := testutil.NewSandbox(t)
	defer a.Cleanup()
	bare := testutil.SetupBareRemoteRepo(t, a.Home)
	testutil.RunGit(t, a.SourcePath, "init")
	testutil.ConfigureGitUser(t, a.SourcePath)
	testutil.RunGit(t, a.SourcePath, "remote", "add", "origin", bare)
	testutil.RunGit(t, a.SourcePath, "commit", "--allow-empty", "-m", "initial")
	initial := testutil.RunGit(t, a.SourcePath, "rev-parse", "HEAD")
	shared := filepath.Join(a.SourcePath, "team.yaml")
	a.WriteConfig("source: " + a.SourcePath + "\ntargets: {}\nshared: {path: " + shared + "}\n")
	token := "gh" + "p_" + strings.Repeat("a", 36)
	if err := os.WriteFile(shared, []byte("version: 1\n# "+token+"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	before := testutil.RunGit(t, a.SourcePath, "rev-parse", "HEAD")
	for _, args := range [][]string{{"commit", "--dry-run"}, {"push", "--dry-run"}, {"commit"}, {"push"}} {
		result := a.RunCLI(args...)
		result.AssertFailure(t)
		if out := result.Stdout + result.Stderr; strings.Contains(out, token) {
			t.Fatalf("worktree refusal: %s", out)
		}
		if got := testutil.RunGit(t, a.SourcePath, "rev-parse", "HEAD"); got != before {
			t.Fatal("HEAD changed")
		}
		if got := testutil.RunGit(t, a.SourcePath, "diff", "--cached", "--name-only"); got != "" {
			t.Fatal("index changed")
		}
	}
	testutil.RunGit(t, a.SourcePath, "add", "team.yaml")
	testutil.RunGit(t, a.SourcePath, "commit", "-m", "unsafe")
	if err := os.WriteFile(shared, []byte("version: 1\nextras: []\n"), 0644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, a.SourcePath, "add", "team.yaml")
	testutil.RunGit(t, a.SourcePath, "commit", "-m", "clean")
	for _, args := range [][]string{{"push"}, {"push", "--pull"}} {
		result := a.RunCLI(args...)
		result.AssertFailure(t)
		if out := result.Stdout + result.Stderr; strings.Contains(out, token) || !strings.Contains(out, "outgoing commits contain an unsafe shared file") || !strings.Contains(out, "git rebase -i "+initial[:7]) {
			t.Fatalf("history refusal: %s", result.Stdout+result.Stderr)
		}
	}
	logDir := filepath.Join(a.Home, ".local", "state", "skillshare", "logs")
	if err := filepath.WalkDir(logDir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if strings.Contains(string(data), token) {
			t.Fatal("secret in operation log")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if refs := testutil.RunGit(t, bare, "for-each-ref", "--format=%(refname)"); refs != "" {
		t.Fatalf("remote changed: %s", refs)
	}
	// A second isolated machine remains unable to fetch a refused first push.
	b := testutil.NewSandbox(t)
	defer b.Cleanup()
	testutil.RunGit(t, b.SourcePath, "init")
	testutil.RunGit(t, b.SourcePath, "remote", "add", "origin", bare)
	if refs := testutil.RunGit(t, b.SourcePath, "ls-remote", "origin"); refs != "" {
		t.Fatal("remote received commits")
	}
}

func TestSharedPublicationRenamedPointer(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	bare := testutil.SetupBareRemoteRepo(t, sb.Home)
	testutil.RunGit(t, sb.SourcePath, "init")
	testutil.ConfigureGitUser(t, sb.SourcePath)
	testutil.RunGit(t, sb.SourcePath, "remote", "add", "origin", bare)
	old := filepath.Join(sb.SourcePath, "old.yaml")
	current := filepath.Join(sb.SourcePath, "current.yaml")
	if err := os.WriteFile(old, []byte("version: 1\nextras: []\n"), 0644); err != nil {
		t.Fatal(err)
	}
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nshared: {path: " + old + "}\n")
	sb.RunCLI("status").AssertSuccess(t)
	token := strings.Join([]string{"pass", "word"}, "") + ": " + strings.Repeat("aB7", 8)
	if err := os.WriteFile(old, []byte("version: 1\n"+token+"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, sb.SourcePath, "add", "old.yaml")
	testutil.RunGit(t, sb.SourcePath, "commit", "-m", "unsafe")
	if err := os.WriteFile(old, []byte("version: 1\nextras: []\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(current, []byte("version: 1\nextras: []\n"), 0644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, sb.SourcePath, "add", "old.yaml", "current.yaml")
	testutil.RunGit(t, sb.SourcePath, "commit", "-m", "clean")
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nshared: {path: " + current + "}\n")
	result := sb.RunCLI("push")
	result.AssertFailure(t)
	if strings.Contains(result.Stdout+result.Stderr, token) || !strings.Contains(result.Stdout+result.Stderr, "old.yaml") {
		t.Fatalf("unexpected output: %s", result.Stdout+result.Stderr)
	}
}

func TestSharedPublicationOutsidePointerChecksRememberedHistory(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	bare := testutil.SetupBareRemoteRepo(t, sb.Home)
	testutil.RunGit(t, sb.SourcePath, "init")
	testutil.ConfigureGitUser(t, sb.SourcePath)
	testutil.RunGit(t, sb.SourcePath, "remote", "add", "origin", bare)
	old := filepath.Join(sb.SourcePath, "old.yaml")
	if err := os.WriteFile(old, []byte("version: 1\n"), 0644); err != nil {
		t.Fatal(err)
	}
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nshared: {path: " + old + "}\n")
	sb.RunCLI("status").AssertSuccess(t)
	token := "gh" + "p_" + strings.Repeat("a", 36)
	for _, content := range []string{"version: 1\n# " + token + "\n", "version: 1\n"} {
		if err := os.WriteFile(old, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
		testutil.RunGit(t, sb.SourcePath, "add", "old.yaml")
		testutil.RunGit(t, sb.SourcePath, "commit", "-m", "fixture")
	}
	outside := filepath.Join(t.TempDir(), "outside.yaml")
	if err := os.WriteFile(outside, []byte("version: 1\n"), 0644); err != nil {
		t.Fatal(err)
	}
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nshared: {path: " + outside + "}\n")
	result := sb.RunCLI("push")
	result.AssertFailure(t)
	out := result.Stdout + result.Stderr
	if !strings.Contains(out, "old.yaml") || strings.Contains(out, token) {
		t.Fatalf("history refusal: %s", out)
	}
	if refs := testutil.RunGit(t, bare, "for-each-ref", "--format=%(refname)"); refs != "" {
		t.Fatalf("remote changed: %s", refs)
	}
}

func TestSharedPublicationStateOutsideRoot(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := filepath.Dir(sb.ConfigPath)
	testutil.RunGit(t, root, "init")
	testutil.ConfigureGitUser(t, root)
	if err := os.WriteFile(filepath.Join(root, "config.shared.yaml"), []byte("version: 1\nextras: []\n"), 0644); err != nil {
		t.Fatal(err)
	}
	sb.WriteConfig("git_root: root\nsource: " + sb.SourcePath + "\ntargets: {}\nshared: {path: ./config.shared.yaml}\n")
	sb.RunCLI("commit").AssertSuccess(t)
	files := testutil.RunGit(t, root, "ls-files")
	if strings.Contains(files, "shared/") || !strings.Contains(files, "config.shared.yaml") {
		t.Fatalf("tracked files: %s", files)
	}
}

func TestSharedPublicationPushPullRefusesUnsafeMerge(t *testing.T) {
	local := testutil.NewSandbox(t)
	defer local.Cleanup()
	bare := testutil.SetupBareRemoteRepo(t, local.Home)
	// YAML joins the continued lines. Each machine changes one end of the
	// source path, so only the merged scalar matches the token rule.
	document := func(prefix, suffix string) string {
		return "version: 1\nextras:\n  - name: rules\n    source: \"" + prefix + "\\\n      abc\\\n      " + suffix + "\"\n"
	}
	const name = "team.yaml"
	prefix := "gh" + "p_"
	suffix := strings.Repeat("x", 33)
	testutil.SeedRemoteBranch(t, local.Home, bare, "main", map[string]string{name: document("rules", "end")})
	checkout := func(sb *testutil.Sandbox, content string) {
		t.Helper()
		testutil.RunGit(t, "", "clone", bare, sb.SourcePath)
		testutil.ConfigureGitUser(t, sb.SourcePath)
		sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nshared: {path: " + filepath.Join(sb.SourcePath, name) + "}\n")
		if err := os.WriteFile(filepath.Join(sb.SourcePath, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	checkout(local, document(prefix, "end"))
	local.RunCLI("commit").AssertSuccess(t)
	localTip := testutil.RunGit(t, local.SourcePath, "rev-parse", "HEAD")
	func() {
		remote := testutil.NewSandbox(t)
		defer remote.Cleanup()
		checkout(remote, document("rules", suffix))
		remote.RunCLI("push").AssertSuccess(t)
	}()
	remoteTip := testutil.RunGit(t, bare, "rev-parse", "main")
	before := testutil.RunGit(t, bare, "show-ref")

	result := local.RunCLI("push", "--pull")
	result.AssertFailure(t)
	if parents := testutil.RunGit(t, local.SourcePath, "show", "-s", "--format=%P", "HEAD"); parents != localTip+" "+remoteTip {
		t.Fatalf("expected local and remote tips as merge parents, got %s", parents)
	}
	output := result.Stdout + result.Stderr
	if strings.Contains(output, prefix+"abc"+suffix) {
		t.Fatal("refusal printed the matched value")
	}
	for _, want := range []string{name, "privacy"} {
		if !strings.Contains(output, want) {
			t.Errorf("refusal missing %q", want)
		}
	}
	if after := testutil.RunGit(t, bare, "show-ref"); after != before {
		t.Fatalf("remote refs changed from %s to %s", before, after)
	}
}

func TestSharedPublicationCLIDryRunRecordsState(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	testutil.RunGit(t, sb.SourcePath, "init")
	testutil.ConfigureGitUser(t, sb.SourcePath)
	testutil.RunGit(t, sb.SourcePath, "commit", "--allow-empty", "-m", "initial")
	bare := testutil.SetupBareRemoteRepo(t, sb.Home)
	testutil.RunGit(t, sb.SourcePath, "remote", "add", "origin", bare)
	shared := filepath.Join(sb.SourcePath, "team.yaml")
	if err := os.WriteFile(shared, []byte("version: 1\n"), 0644); err != nil {
		t.Fatal(err)
	}
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nshared: {path: " + shared + "}\n")
	for _, command := range []string{"commit", "push"} {
		sb.RunCLI(command, "--dry-run").AssertSuccess(t)
		state := filepath.Join(sb.Home, ".local", "state", "skillshare", "shared")
		if _, err := os.Stat(state); err != nil {
			t.Fatalf("%s --dry-run did not record state: %v", command, err)
		}
	}
}

func TestSharedPublicationUnusableDoesNotStage(t *testing.T) {
	for _, tc := range []struct {
		name, content, reason string
		missing               bool
	}{
		{"missing", "", "missing", true}, {"version", "version: 2\n", "version", false}, {"unknown", "version: 1\nunknown: true\n", "unknown-key", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			testutil.RunGit(t, sb.SourcePath, "init")
			testutil.ConfigureGitUser(t, sb.SourcePath)
			testutil.RunGit(t, sb.SourcePath, "commit", "--allow-empty", "-m", "initial")
			bare := testutil.SetupBareRemoteRepo(t, sb.Home)
			testutil.RunGit(t, sb.SourcePath, "remote", "add", "origin", bare)
			path := filepath.Join(sb.SourcePath, "team.yaml")
			if !tc.missing {
				if err := os.WriteFile(path, []byte(tc.content), 0644); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(filepath.Join(sb.SourcePath, "notes.txt"), []byte("pending"), 0644); err != nil {
				t.Fatal(err)
			}
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nshared: {path: " + path + "}\n")
			before := testutil.RunGit(t, sb.SourcePath, "rev-parse", "HEAD")
			for _, cmd := range []string{"commit", "push"} {
				result := sb.RunCLI(cmd)
				result.AssertFailure(t)
				output := result.Stdout + result.Stderr
				if !strings.Contains(output, tc.reason) {
					t.Fatalf("%s: %s", cmd, output)
				}
				if got := testutil.RunGit(t, sb.SourcePath, "rev-parse", "HEAD"); got != before {
					t.Fatal("HEAD changed")
				}
				if got := testutil.RunGit(t, sb.SourcePath, "diff", "--cached", "--name-only"); got != "" {
					t.Fatalf("index changed: %s", got)
				}
			}
		})
	}
}

func TestSharedPublicationSymlinkHistory(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	bare := testutil.SetupBareRemoteRepo(t, sb.Home)
	testutil.RunGit(t, sb.SourcePath, "init")
	testutil.ConfigureGitUser(t, sb.SourcePath)
	testutil.RunGit(t, sb.SourcePath, "remote", "add", "origin", bare)
	shared := filepath.Join(sb.SourcePath, "team.yaml")
	token := "gh" + "p_" + strings.Repeat("a", 36)
	if err := os.WriteFile(shared, []byte("version: 1\n# "+token+"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, sb.SourcePath, "add", "team.yaml")
	testutil.RunGit(t, sb.SourcePath, "commit", "-m", "unsafe")
	if err := os.Remove(shared); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sb.SourcePath, "clean.yaml"), []byte("version: 1\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("clean.yaml", shared); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, sb.SourcePath, "add", "team.yaml", "clean.yaml")
	testutil.RunGit(t, sb.SourcePath, "commit", "-m", "link")
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nshared: {path: " + shared + "}\n")
	result := sb.RunCLI("push")
	result.AssertFailure(t)
	out := result.Stdout + result.Stderr
	if !strings.Contains(out, "team.yaml") || strings.Contains(out, token) {
		t.Fatalf("refusal: %s", out)
	}
	if refs := testutil.RunGit(t, bare, "for-each-ref", "--format=%(refname)"); refs != "" {
		t.Fatalf("remote changed: %s", refs)
	}
}

func TestSharedPublicationPushPullRefusesRemoteInvalidFile(t *testing.T) {
	for _, content := range []string{"version: 2\n", "version: 1\nunknown: true\n"} {
		t.Run(strings.TrimSpace(content), func(t *testing.T) {
			local := testutil.NewSandbox(t)
			defer local.Cleanup()
			bare := testutil.SetupBareRemoteRepo(t, local.Home)
			testutil.SeedRemoteBranch(t, local.Home, bare, "main", map[string]string{"team.yaml": "version: 1\n"})
			testutil.RunGit(t, "", "clone", bare, local.SourcePath)
			testutil.ConfigureGitUser(t, local.SourcePath)
			local.WriteConfig("source: " + local.SourcePath + "\ntargets: {}\nshared: {path: " + filepath.Join(local.SourcePath, "team.yaml") + "}\n")
			remote := testutil.NewSandbox(t)
			defer remote.Cleanup()
			testutil.RunGit(t, "", "clone", bare, remote.SourcePath)
			testutil.ConfigureGitUser(t, remote.SourcePath)
			if err := os.WriteFile(filepath.Join(remote.SourcePath, "team.yaml"), []byte(content), 0644); err != nil {
				t.Fatal(err)
			}
			testutil.RunGit(t, remote.SourcePath, "add", "team.yaml")
			testutil.RunGit(t, remote.SourcePath, "commit", "-m", "invalid")
			testutil.RunGit(t, remote.SourcePath, "push")
			if err := os.WriteFile(filepath.Join(local.SourcePath, "notes.txt"), []byte("local"), 0644); err != nil {
				t.Fatal(err)
			}
			before := testutil.RunGit(t, bare, "show-ref")
			result := local.RunCLI("push", "--pull")
			result.AssertFailure(t)
			if out := result.Stdout + result.Stderr; strings.Contains(out, "nothing staged") {
				t.Fatalf("misleading refusal: %s", out)
			}
			if after := testutil.RunGit(t, bare, "show-ref"); after != before {
				t.Fatalf("remote changed: %s", after)
			}
		})
	}
}

func TestSharedPublicationPushRejectsInvalidOutgoingVersions(t *testing.T) {
	for _, tc := range []struct{ name, content string }{
		{"version", "version: 2\n"}, {"unknown", "version: 1\nunknown: sentinelvalue\n"}, {"parse", "version: [sentinelvalue\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			bare := testutil.SetupBareRemoteRepo(t, sb.Home)
			testutil.RunGit(t, sb.SourcePath, "init")
			testutil.ConfigureGitUser(t, sb.SourcePath)
			testutil.RunGit(t, sb.SourcePath, "remote", "add", "origin", bare)
			shared := filepath.Join(sb.SourcePath, "team.yaml")
			for _, content := range []string{tc.content, "version: 1\n"} {
				if err := os.WriteFile(shared, []byte(content), 0644); err != nil {
					t.Fatal(err)
				}
				testutil.RunGit(t, sb.SourcePath, "add", "team.yaml")
				testutil.RunGit(t, sb.SourcePath, "commit", "-m", "fixture")
			}
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nshared: {path: " + shared + "}\n")
			result := sb.RunCLI("push")
			result.AssertFailure(t)
			if out := result.Stdout + result.Stderr; !strings.Contains(out, "outgoing commits contain an unsafe shared file") || strings.Contains(out, "sentinelvalue") {
				t.Fatalf("history: %s", out)
			}
			if refs := testutil.RunGit(t, bare, "for-each-ref", "--format=%(refname)"); refs != "" {
				t.Fatalf("remote changed: %s", refs)
			}
		})
	}
}
