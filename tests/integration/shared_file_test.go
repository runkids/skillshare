//go:build !online

package integration

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

func TestSharedFile_PullAppliesExtraOnSecondMachine(t *testing.T) {
	requireWorkingGit(t)
	a := testutil.NewSandbox(t)
	defer a.Cleanup()
	b := testutil.NewSandbox(t)
	defer b.Cleanup()
	rootA := filepath.Dir(a.ConfigPath)
	rootB := filepath.Dir(b.ConfigPath)
	bare := testutil.SetupBareRemoteRepo(t, t.TempDir())
	grWrite(t, filepath.Join(rootA, ".gitignore"), "config.yaml\n")
	grWrite(t, filepath.Join(rootA, "config.shared.yaml"), "version: 1\nextras:\n  - name: rules\n    source: ./extras/rules\n    targets:\n      - path: ~/.claude/rules\n        mode: copy\n")
	grWrite(t, filepath.Join(rootA, "extras", "rules", "coding.md"), "# Shared rule\n")
	testutil.RunGit(t, rootA, "init")
	testutil.ConfigureGitUser(t, rootA)
	testutil.RunGit(t, rootA, "add", "-A")
	testutil.RunGit(t, rootA, "commit", "-m", "share rules")
	testutil.RunGit(t, rootA, "branch", "-M", "main")
	testutil.RunGit(t, rootA, "remote", "add", "origin", bare)
	testutil.RunGit(t, rootA, "push", "-u", "origin", "main")
	testutil.RunGit(t, bare, "symbolic-ref", "HEAD", "refs/heads/main")
	testutil.RunGit(t, rootB, "init")
	testutil.ConfigureGitUser(t, rootB)
	testutil.RunGit(t, rootB, "remote", "add", "origin", bare)
	testutil.RunGit(t, rootB, "fetch", "origin")
	testutil.RunGit(t, rootB, "checkout", "-B", "main", "--track", "origin/main")
	b.WriteConfig("git_root: root\nsource: " + b.SourcePath + "\ntargets: {}\nshared:\n  path: ./config.shared.yaml\n")
	grWrite(t, filepath.Join(rootA, "extras", "rules", "coding.md"), "# Updated shared rule\n")
	testutil.RunGit(t, rootA, "add", "-A")
	testutil.RunGit(t, rootA, "commit", "-m", "update rules")
	testutil.RunGit(t, rootA, "push", "origin", "main")
	result := b.RunCLI("pull")
	result.AssertSuccess(t)
	data, err := os.ReadFile(filepath.Join(b.Home, ".claude", "rules", "coding.md"))
	if err != nil || string(data) != "# Updated shared rule\n" {
		t.Fatalf("shared rule was not applied: %q, %v", data, err)
	}
}

func TestSharedFile_PullThenDetachDepartures(t *testing.T) {
	requireWorkingGit(t)
	a := testutil.NewSandbox(t)
	defer a.Cleanup()
	b := testutil.NewSandbox(t)
	defer b.Cleanup()
	rootA, rootB := filepath.Dir(a.ConfigPath), filepath.Dir(b.ConfigPath)
	bare := testutil.SetupBareRemoteRepo(t, t.TempDir())
	shared := "version: 1\nextras:\n  - name: one\n    source: ./extras/one\n    targets:\n      - path: ~/.test/one\n        mode: copy\n  - name: two\n    source: ./extras/two\n    targets:\n      - path: ~/.test/two\n        mode: copy\n"
	grWrite(t, filepath.Join(rootA, ".gitignore"), "config.yaml\n")
	grWrite(t, filepath.Join(rootA, "config.shared.yaml"), shared)
	grWrite(t, filepath.Join(rootA, "extras/one/a.md"), "one\n")
	grWrite(t, filepath.Join(rootA, "extras/one/edited.md"), "original\n")
	grWrite(t, filepath.Join(rootA, "extras/two/b.md"), "two\n")
	testutil.RunGit(t, rootA, "init")
	testutil.ConfigureGitUser(t, rootA)
	testutil.RunGit(t, rootA, "add", "-A")
	testutil.RunGit(t, rootA, "commit", "-m", "share")
	testutil.RunGit(t, rootA, "branch", "-M", "main")
	testutil.RunGit(t, rootA, "remote", "add", "origin", bare)
	testutil.RunGit(t, rootA, "push", "-u", "origin", "main")
	testutil.RunGit(t, bare, "symbolic-ref", "HEAD", "refs/heads/main")
	testutil.RunGit(t, rootB, "init")
	testutil.ConfigureGitUser(t, rootB)
	testutil.RunGit(t, rootB, "remote", "add", "origin", bare)
	testutil.RunGit(t, rootB, "fetch", "origin")
	testutil.RunGit(t, rootB, "checkout", "-B", "main", "--track", "origin/main")
	config := "git_root: root\nsource: " + b.SourcePath + "\ntargets: {}\nshared: {path: ./config.shared.yaml}\n"
	b.WriteConfig(config)
	b.RunCLI("pull").AssertSuccess(t)
	first := filepath.Join(b.Home, ".test/one/a.md")
	second := filepath.Join(b.Home, ".test/two/b.md")
	for _, p := range []string{first, second} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("missing pulled placement %s: %v", p, err)
		}
	}
	edited := filepath.Join(b.Home, ".test/one/edited.md")
	neighbor := filepath.Join(b.Home, ".test/one/local.md")
	grWrite(t, edited, "edited\n")
	grWrite(t, neighbor, "local\n")
	b.WriteConfig(strings.Replace(config, "path: ./config.shared.yaml", "path: ./config.shared.yaml, skip: {extras: [one]}", 1))
	dry := b.RunCLI("sync", "extras", "--dry-run", "--json", "-g")
	dry.AssertSuccess(t)
	if _, err := os.Stat(first); err != nil {
		t.Fatalf("dry run changed target: %v", err)
	}
	result := b.RunCLI("sync", "extras", "--json", "-g")
	result.AssertSuccess(t)
	if !strings.Contains(result.Stdout, edited) {
		t.Fatalf("edited path not reported: %s", result.Stdout)
	}
	if _, err := os.Lstat(first); !os.IsNotExist(err) {
		t.Fatalf("skipped placement remains: %v", err)
	}
	for _, p := range []string{edited, neighbor} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("local content lost: %s: %v", p, err)
		}
	}
	if _, err := os.Stat(second); err != nil {
		t.Fatalf("other placement lost: %v", err)
	}
	grWrite(t, filepath.Join(rootA, "config.shared.yaml"), strings.Replace(shared, "~/.test/two", "~/.test/moved", 1))
	testutil.RunGit(t, rootA, "add", "-A")
	testutil.RunGit(t, rootA, "commit", "-m", "move")
	testutil.RunGit(t, rootA, "push", "origin", "main")
	b.RunCLI("pull").AssertSuccess(t)
	if _, err := os.Lstat(second); !os.IsNotExist(err) {
		t.Fatalf("old target remains: %v", err)
	}
	moved := filepath.Join(b.Home, ".test/moved/b.md")
	if _, err := os.Stat(moved); err != nil {
		t.Fatalf("moved target missing: %v", err)
	}
	grWrite(t, filepath.Join(rootA, "config.shared.yaml"), "version: 1\nextras: []\n")
	if err := os.Remove(filepath.Join(rootA, "extras/two/b.md")); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, rootA, "add", "-A")
	testutil.RunGit(t, rootA, "commit", "-m", "remove")
	testutil.RunGit(t, rootA, "push", "origin", "main")
	b.RunCLI("pull").AssertSuccess(t)
	if _, err := os.Lstat(moved); !os.IsNotExist(err) {
		t.Fatalf("removed placement remains: %v", err)
	}
}

func TestSharedFile_CLIRefusesOwnedMutations(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := filepath.Dir(sb.ConfigPath)
	shared := filepath.Join(root, "team.yaml")
	target := filepath.Join(sb.Home, "target")
	raw := "version: 1\nextras:\n  - name: rules\n    targets:\n      - path: " + target + "\n"
	grWrite(t, shared, raw)
	grWrite(t, filepath.Join(target, "keep.md"), "untouched\n")
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nshared: {path: ./team.yaml}\n")
	before, _ := os.ReadFile(sb.ConfigPath)
	targetBefore, _ := os.ReadFile(filepath.Join(target, "keep.md"))
	targetHash := sha256.Sum256(targetBefore)
	for _, args := range [][]string{{"extras", "init", "rules", "--target", target, "--force", "-g"}, {"extras", "remove", "rules", "--force", "-g"}, {"extras", "rules", "--add-target", target + "2", "-g"}, {"extras", "rules", "--remove-target", target, "-g"}, {"extras", "rules", "--mode", "copy", "-g"}} {
		result := sb.RunCLI(args...)
		if result.ExitCode == 0 || !strings.Contains(result.Stdout+result.Stderr, "shared_owned") || !strings.Contains(result.Stdout+result.Stderr, "copy its entry into the extras list in config.yaml") {
			t.Errorf("%v: %+v", args, result)
		}
	}
	after, _ := os.ReadFile(sb.ConfigPath)
	if sha256.Sum256(after) != sha256.Sum256(before) {
		t.Fatal("config changed")
	}
	after, _ = os.ReadFile(shared)
	if sha256.Sum256(after) != sha256.Sum256([]byte(raw)) {
		t.Fatal("shared file changed")
	}
	targetAfter, err := os.ReadFile(filepath.Join(target, "keep.md"))
	if err != nil || sha256.Sum256(targetAfter) != targetHash {
		t.Fatal("target changed")
	}
	entries, err := os.ReadDir(target)
	if err != nil || len(entries) != 1 {
		t.Fatal("target entries changed")
	}
}

func TestSharedFile_StatusJSONUsesSharedFileKey(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	grWrite(t, filepath.Join(filepath.Dir(sb.ConfigPath), "team.yaml"), "version: 1\nextras: []\n")
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nshared: {path: ./team.yaml}\n")
	status := sb.RunCLI("status", "--json", "-g")
	status.AssertSuccess(t)
	if !strings.Contains(status.Stdout, `"shared_file"`) || strings.Contains(status.Stdout, `"sharedFile"`) {
		t.Fatalf("status: %s", status.Stdout)
	}
}

func TestSharedFile_PullRejectsBrokenThenAppliesRepair(t *testing.T) {
	token := "gh" + "p_" + strings.Repeat("x", 36)
	cases := []struct{ name, text, reason, secret string }{
		{"version", "version: 2\n", "version", ""},
		{"comment", "version: 1\n# " + token + "\n", "privacy", token},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			root := filepath.Dir(sb.ConfigPath)
			bare := testutil.SetupBareRemoteRepo(t, t.TempDir())
			grWrite(t, filepath.Join(root, ".gitignore"), "config.yaml\n")
			grWrite(t, filepath.Join(root, "team.yaml"), "version: 1\nextras: []\n")
			testutil.RunGit(t, root, "init")
			testutil.ConfigureGitUser(t, root)
			testutil.RunGit(t, root, "add", "-A")
			testutil.RunGit(t, root, "commit", "-m", "initial")
			testutil.RunGit(t, root, "branch", "-M", "main")
			testutil.RunGit(t, root, "remote", "add", "origin", bare)
			testutil.RunGit(t, root, "push", "-u", "origin", "main")
			testutil.RunGit(t, bare, "symbolic-ref", "HEAD", "refs/heads/main")
			sb.WriteConfig("git_root: root\nsource: " + sb.SourcePath + "\ntargets: {}\nshared: {path: ./team.yaml}\n")
			other := filepath.Join(t.TempDir(), "other")
			testutil.RunGit(t, "", "clone", "-b", "main", bare, other)
			testutil.ConfigureGitUser(t, other)
			grWrite(t, filepath.Join(other, "team.yaml"), tc.text)
			testutil.RunGit(t, other, "add", "-A")
			testutil.RunGit(t, other, "commit", "-m", "broken")
			testutil.RunGit(t, other, "push", "origin", "main")
			brokenHead := testutil.RunGit(t, other, "rev-parse", "HEAD")
			res := sb.RunCLI("pull")
			if res.ExitCode == 0 || !strings.Contains(res.Stdout+res.Stderr, tc.reason) {
				t.Fatalf("pull: %+v", res)
			}
			if got := testutil.RunGit(t, root, "rev-parse", "HEAD"); got != brokenHead {
				t.Fatal("pull did not retain fetched commit")
			}
			outputs := res.Stdout + res.Stderr
			for _, args := range [][]string{{"sync", "extras", "-g"}, {"sync", "extras", "--json", "-g"}, {"status", "-g"}, {"doctor", "-g", "--json"}} {
				r := sb.RunCLI(args...)
				outputs += r.Stdout + r.Stderr
				if !strings.Contains(r.Stdout+r.Stderr, tc.reason) {
					t.Errorf("%v lacks reason: %+v", args, r)
				}
				if args[0] == "sync" && r.ExitCode == 0 {
					t.Error("sync succeeded")
				}
			}
			if tc.secret != "" && strings.Contains(outputs, tc.secret) {
				t.Fatal("secret in command output")
			}
			logdata, _ := os.ReadFile(filepath.Join(sb.Home, ".local", "state", "skillshare", "logs", "operations.log"))
			if tc.secret != "" && strings.Contains(string(logdata), tc.secret) {
				t.Fatal("secret in operation log")
			}
			grWrite(t, filepath.Join(other, "team.yaml"), "version: 1\nextras:\n  - name: rules\n    source: ./extras/rules\n    targets:\n      - path: ~/.claude/rules\n        mode: copy\n")
			grWrite(t, filepath.Join(other, "extras", "rules", "fixed.md"), "fixed\n")
			testutil.RunGit(t, other, "add", "-A")
			testutil.RunGit(t, other, "commit", "-m", "repair")
			testutil.RunGit(t, other, "push", "origin", "main")
			res = sb.RunCLI("pull")
			res.AssertSuccess(t)
			data, err := os.ReadFile(filepath.Join(sb.Home, ".claude", "rules", "fixed.md"))
			if err != nil || string(data) != "fixed\n" {
				t.Fatalf("repair not applied: %q %v", data, err)
			}
		})
	}
}

func TestSharedFile_BrokenFileBlocksJSONSyncAllExtras(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := filepath.Dir(sb.ConfigPath)
	target := filepath.Join(sb.Home, "local-target")
	grWrite(t, filepath.Join(root, "team.yaml"), "version: 2\n")
	grWrite(t, filepath.Join(root, "extras", "local", "file.md"), "local\n")
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nshared: {path: ./team.yaml}\nextras:\n  - name: local\n    targets:\n      - path: " + target + "\n        mode: copy\n")
	res := sb.RunCLI("sync", "--all", "--json", "-g")
	if res.ExitCode == 0 || !strings.Contains(res.Stdout+res.Stderr, "version") {
		t.Fatalf("sync: %+v", res)
	}
	if _, err := os.Stat(filepath.Join(target, "file.md")); !os.IsNotExist(err) {
		t.Fatalf("local extra was placed: %v", err)
	}
}

func TestSharedFile_BrokenFileBlocksOtherExtrasSync(t *testing.T) {
	for _, args := range [][]string{
		{"sync", "extras", "-g"},
		{"sync", "extras", "--json", "-g"},
		{"sync", "--all", "-g"},
	} {
		t.Run(strings.Join(args, "_"), func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			root := filepath.Dir(sb.ConfigPath)
			target := filepath.Join(sb.Home, "local-target")
			grWrite(t, filepath.Join(root, "team.yaml"), "version: 2\n")
			grWrite(t, filepath.Join(root, "extras", "local", "file.md"), "local\n")
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nshared: {path: ./team.yaml}\nextras:\n  - name: local\n    targets:\n      - path: " + target + "\n        mode: copy\n")
			res := sb.RunCLI(args...)
			if res.ExitCode == 0 || !strings.Contains(res.Stdout+res.Stderr, "version") {
				t.Fatalf("sync: %+v", res)
			}
			if _, err := os.Stat(filepath.Join(target, "file.md")); !os.IsNotExist(err) {
				t.Fatalf("local extra was placed: %v", err)
			}
		})
	}
}

func TestSharedFile_CollectSharedExtra(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := filepath.Dir(sb.ConfigPath)
	source := filepath.Join(root, "shared-rules")
	target := filepath.Join(sb.Home, "target")
	grWrite(t, filepath.Join(target, "new.md"), "local\n")
	grWrite(t, filepath.Join(root, "team.yaml"), "version: 1\nextras:\n  - name: rules\n    source: ./shared-rules\n    targets:\n      - path: "+target+"\n        mode: copy\n")
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nshared: {path: ./team.yaml}\n")
	sb.RunCLI("extras", "collect", "rules", "--from", target, "-g").AssertSuccess(t)
	data, err := os.ReadFile(filepath.Join(source, "new.md"))
	if err != nil || string(data) != "local\n" {
		t.Fatalf("collected: %q %v", data, err)
	}
}

func TestSharedFile_PullSkipsEmptyEffectiveExtras(t *testing.T) {
	requireWorkingGit(t)
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := filepath.Dir(sb.ConfigPath)
	bare := testutil.SetupBareRemoteRepo(t, t.TempDir())
	grWrite(t, filepath.Join(root, ".gitignore"), "config.yaml\n")
	grWrite(t, filepath.Join(root, "team.yaml"), "version: 1\nextras: [{name: rules}]\n")
	testutil.RunGit(t, root, "init")
	testutil.ConfigureGitUser(t, root)
	testutil.RunGit(t, root, "add", "-A")
	testutil.RunGit(t, root, "commit", "-m", "initial")
	testutil.RunGit(t, root, "remote", "add", "origin", bare)
	testutil.RunGit(t, root, "push", "-u", "origin", "HEAD")
	sb.WriteConfig("git_root: extras\nsource: " + sb.SourcePath + "\nextras_source: " + root + "\ntargets: {}\nshared: {path: ./team.yaml, skip: {extras: ['*']}}\n")
	result := sb.RunCLI("pull", "-g")
	result.AssertSuccess(t)
	if strings.Contains(result.Stdout+result.Stderr, "No extras configured") {
		t.Fatalf("unexpected guide: %s %s", result.Stdout, result.Stderr)
	}
}

// The shared file at the top of the skills source, the default place outside
// git_root: root, is not a skill: list, audit and collect ignore it, also when
// a symlink-mode target shows it.
func TestSharedFile_SkillsSourceRootFileIsNotASkill(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.CreateSkill("alpha", map[string]string{"SKILL.md": "---\nname: alpha\n---\n# Alpha\n"})
	// A token-shaped comment: audit would report it if it scanned the file.
	token := "gh" + "p_" + strings.Repeat("y", 36)
	grWrite(t, filepath.Join(sb.SourcePath, "config.shared.yaml"), "version: 1\n# "+token+"\nextras: []\n")
	target := sb.CreateTarget("claude")
	sb.WriteConfig("source: " + sb.SourcePath + "\nshared: {path: " + filepath.Join(sb.SourcePath, "config.shared.yaml") + "}\ntargets:\n  claude:\n    path: " + target + "\n    mode: symlink\n")
	sb.RunCLI("sync", "-g").AssertSuccess(t)
	if _, err := os.Stat(filepath.Join(target, "config.shared.yaml")); err != nil {
		t.Fatalf("symlink-mode target does not show the file: %v", err)
	}
	for _, args := range [][]string{{"list", "--json", "-g"}, {"audit", "--json", "-g"}, {"collect", "claude", "--dry-run", "-g"}} {
		r := sb.RunCLI(args...)
		r.AssertSuccess(t)
		out := r.Stdout + r.Stderr
		if strings.Contains(out, "config.shared") || strings.Contains(out, "hardcoded-secret") {
			t.Errorf("%v treats the shared file as a skill: %s", args, out)
		}
		if args[0] == "list" && !strings.Contains(out, "alpha") {
			t.Errorf("list lacks the skill: %s", out)
		}
	}
}
