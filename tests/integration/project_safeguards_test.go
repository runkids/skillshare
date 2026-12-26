//go:build !online

package integration

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofrs/flock"
	"skillshare/internal/config"
	"skillshare/internal/testutil"
)

func TestProject_ReadOnlyCommandsRequireInit(t *testing.T) {
	sb, _ := projectFixture(t)
	for _, args := range [][]string{
		{"status"},
		{"list"},
		{"diff"},
		{"diff", "agents"},
		{"target", "list"},
		{"target", "claude"},
		{"target", "claude", "--skills=false", "--dry-run"},
		{"sync", "--dry-run"},
		{"sync", "-n", "agents"},
		{"sync", "skills", "--dry-run"},
		{"sync", "--all", "--dry-run"},
		{"sync", "extras", "--dry-run"},
		{"sync", "--dry-run", "mcp"},
		{"sync", "hooks", "--dry-run"},
		{"hooks", "sync", "--dry-run"},
		{"sync", "plugins", "--dry-run"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			for _, jsonOutput := range []bool{false, true} {
				root := t.TempDir()
				command := append(append([]string(nil), args...), "-p")
				if jsonOutput {
					command = append(command, "--json")
				}
				result := sb.RunCLIInDir(root, command...)
				if result.ExitCode != 1 {
					t.Errorf("%v: exit %d, stdout=%q, stderr=%q", command, result.ExitCode, result.Stdout, result.Stderr)
				}
				if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
					t.Errorf("%v changed the project directory: %v (%v)", command, entries, err)
				}
				const want = "project not initialized: run 'skillshare init -p' first"
				if jsonOutput {
					if got := projectJSON(t, result)["error"]; got != want {
						t.Errorf("%v: JSON error = %q, want %q", command, got, want)
					}
				} else if !strings.Contains(result.Stdout+result.Stderr, want) {
					t.Errorf("%v: missing init hint in stdout=%q, stderr=%q", command, result.Stdout, result.Stderr)
				}
			}
		})
	}
}

// Every sync kind writes, so like plain sync it initializes a fresh folder and
// then succeeds.
func TestProject_SyncKindsInitializeFreshFolder(t *testing.T) {
	sb, _ := projectFixture(t)
	for _, args := range [][]string{
		{"sync"}, {"sync", "agents"}, {"sync", "extras"}, {"sync", "--all"},
		{"sync", "mcp"}, {"sync", "hooks"}, {"sync", "plugins"},
	} {
		root := t.TempDir()
		sb.RunCLIInDir(root, append(args, "-p")...).AssertSuccess(t)
		if !sb.FileExists(filepath.Join(root, ".skillshare", "config.yaml")) {
			t.Errorf("%v -p did not initialize the project", args)
		}
	}
}

// A --dry-run of a command that writes is a preview, so it refuses a fresh
// folder like the read-only commands do, and leaves nothing behind.
func TestProject_WriteCommandPreviewsRequireInit(t *testing.T) {
	sb, _ := projectFixture(t)
	skill := filepath.Join(t.TempDir(), "demo")
	sb.WriteFile(filepath.Join(skill, "SKILL.md"), "---\nname: demo\n---\n# Demo")
	for _, args := range [][]string{
		{"install", skill, "--dry-run"},
		{"update", "--all", "--dry-run"},
		{"update", "agents", "--all", "--dry-run"},
		{"uninstall", "demo", "--dry-run", "--force"},
		{"target", "remove", "claude", "--dry-run"},
		{"move", "demo", "other", "--dry-run"},
	} {
		root := t.TempDir()
		result := sb.RunCLIInDir(root, append(args, "-p")...)
		result.AssertFailure(t)
		result.AssertAnyOutputContains(t, "project not initialized: run 'skillshare init -p' first")
		if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
			t.Errorf("%v -p changed the folder: %v (%v)", args, entries, err)
		}
	}
}

// Under --json a refused preview prints only the error, as there is no result.
func TestProject_WriteCommandPreviewsJSONReportOnlyTheError(t *testing.T) {
	sb, _ := projectFixture(t)
	skill := filepath.Join(t.TempDir(), "demo")
	sb.WriteFile(filepath.Join(skill, "SKILL.md"), "---\nname: demo\n---\n# Demo")
	for _, args := range [][]string{
		{"install", skill, "--dry-run"},
		{"install", "--frozen"},
		{"update", "--all", "--dry-run"},
		{"update", "agents", "--all", "--dry-run"},
	} {
		result := sb.RunCLIInDir(t.TempDir(), append(args, "-p", "--json")...)
		result.AssertFailure(t)
		if got := projectJSON(t, result); len(got) != 1 || got["error"] == nil {
			t.Errorf("%v -p --json = %v, want only an error", args, got)
		}
	}
}

// link and unlink check their arguments before they initialize a project.
func TestProject_LinkUsageErrorsLeaveFreshFolder(t *testing.T) {
	sb, _ := projectFixture(t)
	for _, args := range [][]string{{"link", "--bogus"}, {"link"}, {"unlink"}, {"link", "missing"}} {
		root := t.TempDir()
		sb.RunCLIInDir(root, append(args, "-p")...).AssertFailure(t)
		if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
			t.Errorf("%v -p changed the folder: %v (%v)", args, entries, err)
		}
	}
}

// Commands that need an existing project report it the same way under --json.
func TestProject_ChecksReportInitHint(t *testing.T) {
	sb, _ := projectFixture(t)
	for _, cmd := range []string{"audit", "check", "analyze", "doctor"} {
		root := t.TempDir()
		result := sb.RunCLIInDir(root, cmd, "-p", "--json")
		result.AssertFailure(t)
		if got := projectJSON(t, result)["error"]; got != "project not initialized: run 'skillshare init -p' first" {
			t.Errorf("%s -p --json: error = %q, want the init hint", cmd, got)
		}
		if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
			t.Errorf("%s -p changed the folder: %v (%v)", cmd, entries, err)
		}
	}
}

func TestProject_ReadOnlyCommandsProjectControls(t *testing.T) {
	sb, _ := projectFixture(t)

	t.Run("configured project", func(t *testing.T) {
		root := sb.SetupProjectDir("claude")
		sb.CreateProjectSkill(root, "alpha", map[string]string{"SKILL.md": "# Alpha"})
		for _, args := range [][]string{
			{"status", "--json"}, {"list", "--json"}, {"diff", "--json"},
			{"diff", "agents", "--json"}, {"target", "list", "--json"},
			{"target", "claude"}, {"sync", "--dry-run", "--json"},
			{"sync", "hooks", "--dry-run", "--json"}, {"hooks", "sync", "--dry-run", "--json"},
		} {
			sb.RunCLIInDir(root, append(args, "-p")...).AssertSuccess(t)
		}
		if sb.FileExists(filepath.Join(root, ".claude", "skills", "alpha")) {
			t.Fatal("sync preview installed the skill")
		}
	})

	t.Run("target add initializes", func(t *testing.T) {
		root := t.TempDir()
		sb.RunCLIInDir(root, "target", "add", "claude", "-p").AssertSuccess(t)
		result := sb.RunCLIInDir(root, "target", "list", "-p", "--json")
		result.AssertSuccess(t)
		result.AssertOutputContains(t, "claude")
	})

	t.Run("authored skills without config", func(t *testing.T) {
		root := t.TempDir()
		sb.CreateProjectSkill(root, "alpha", map[string]string{"SKILL.md": "# Alpha"})
		before := projectTree(t, root)
		for _, args := range [][]string{{"diff"}, {"sync", "--dry-run"}, {"target", "claude"}} {
			result := sb.RunCLIInDir(root, append(args, "-p", "--json")...)
			result.AssertFailure(t)
			message, _ := projectJSON(t, result)["error"].(string)
			if !strings.Contains(message, "Restore it from version control") {
				t.Errorf("%v: missing recovery guidance in %q", args, message)
			}
		}
		if !reflect.DeepEqual(before, projectTree(t, root)) {
			t.Fatal("missing-config checks changed the existing project")
		}
	})

	// A failed write can leave .skillshare/ with only its log, and a project
	// whose config was lost can keep empty skills/ and agents/ folders. Neither
	// is a shared repo that ignores config.yaml, so a read-only command must
	// not initialize it.
	for name, files := range map[string][]string{
		"log left by a failed command":   {".skillshare/logs/operations.log"},
		"empty folders without a config": {".skillshare/skills/.keep", ".skillshare/agents/.keep"},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			for _, rel := range files {
				sb.WriteFile(filepath.Join(root, rel), "")
			}
			before := projectTree(t, root)
			for _, args := range [][]string{{"status"}, {"list"}, {"diff"}, {"target", "list"}, {"sync", "--dry-run"}} {
				result := sb.RunCLIInDir(root, append(args, "-p", "--json")...)
				result.AssertFailure(t)
				if got := projectJSON(t, result)["error"]; got != "project not initialized: run 'skillshare init -p' first" {
					t.Errorf("%v: JSON error = %q, want the init hint", args, got)
				}
			}
			if !reflect.DeepEqual(before, projectTree(t, root)) {
				t.Fatal("a read-only command initialized the partial project")
			}
		})
	}
}

// projectLockPath is where projects.LockConfig locks the sandbox config: the
// state dir, keyed by the resolved config file.
func projectLockPath(t *testing.T, sb *testutil.Sandbox) string {
	t.Helper()
	localPath, err := config.LocalProjectsPath(sb.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(localPath), 0700); err != nil {
		t.Fatal(err)
	}
	return strings.TrimSuffix(localPath, ".yaml") + ".lock"
}

func TestProject_AddRerunAndSync(t *testing.T) {
	sb, root := projectFixture(t)
	sb.CreateSkill("alpha", map[string]string{"SKILL.md": "---\nname: alpha\n---\n# Alpha\n"})
	args := []string{"project", "add", root, "--target", "claude", "--sync", "--json"}
	sb.RunCLI(args...).AssertSuccess(t)
	before, _ := os.ReadFile(sb.ConfigPath)
	if err := os.Remove(filepath.Join(root, ".claude", "skills", "alpha")); err != nil {
		t.Fatal(err)
	}
	previewTree := projectTree(t, sb.Home)
	preview := sb.RunCLI(append(args, "--dry-run")...)
	preview.AssertSuccess(t)
	payload := projectJSON(t, preview)
	if payload["unchanged"] != true || payload["applied"] != false || payload["sync"] == nil || payload["registration"] != "kept" || payload["detach"] == nil {
		t.Fatalf("rerun preview: %s", preview.Stdout)
	}
	if !reflect.DeepEqual(previewTree, projectTree(t, sb.Home)) {
		t.Fatal("rerun preview wrote files")
	}
	result := sb.RunCLI(args...)
	result.AssertSuccess(t)
	got := projectJSON(t, result)
	if got["unchanged"] != true || got["applied"] != false || got["sync"] == nil || got["registration"] != "kept" || got["detach"] == nil {
		t.Fatalf("rerun: %s", result.Stdout)
	}
	if _, err := os.Stat(filepath.Join(root, ".claude", "skills", "alpha", "SKILL.md")); err != nil {
		t.Fatal("rerun skipped sync", err)
	}
	if after, _ := os.ReadFile(sb.ConfigPath); !bytes.Equal(before, after) {
		t.Fatal("rerun rewrote config")
	}
	result = sb.RunCLI("project", "add", root, "--target", "codex", "--json")
	if result.ExitCode == 0 || !strings.Contains(result.Stdout, "project edit") {
		t.Fatalf("different rerun: %+v", result)
	}
}

func TestProject_MutationWaitsAndReloads(t *testing.T) {
	sb, root := projectFixture(t)
	gate := flock.New(projectLockPath(t, sb))
	if err := gate.Lock(); err != nil {
		t.Fatal(err)
	}
	defer gate.Close()
	done := make(chan *testutil.Result, 1)
	go func() { done <- sb.RunCLI("project", "add", root, "--target", "claude", "--json") }()
	select {
	case r := <-done:
		t.Fatalf("mutation bypassed lock: %+v", r)
	case <-time.After(150 * time.Millisecond):
	}
	other := filepath.Join(sb.Home, "other")
	if err := os.Mkdir(other, 0755); err != nil {
		t.Fatal(err)
	}
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nprojects:\n  " + filepath.ToSlash(other) + ":\n    targets: [codex]\n    skills: {}\n")
	if err := gate.Unlock(); err != nil {
		t.Fatal(err)
	}
	select {
	case r := <-done:
		r.AssertSuccess(t)
	case <-time.After(5 * time.Second):
		t.Fatal("mutation did not complete")
	}
	r := sb.RunCLI("project", "list", "--json")
	r.AssertSuccess(t)
	if len(projectJSON(t, r)["projects"].([]any)) != 2 {
		t.Fatal("lost concurrent registration", r.Stdout)
	}
	// An edit must patch the state reloaded after acquisition, preserving other fields.
	gate = flock.New(projectLockPath(t, sb))
	if err := gate.Lock(); err != nil {
		t.Fatal(err)
	}
	defer gate.Close()
	go func() { done <- sb.RunCLI("project", "edit", root, "--skills-mode", "copy", "--json") }()
	select {
	case r := <-done:
		t.Fatalf("edit bypassed lock: %+v", r)
	case <-time.After(150 * time.Millisecond):
	}
	// Add agents to the project in config.yaml while holding its lock.
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nprojects:\n  " + filepath.ToSlash(other) + ":\n    targets: [codex]\n    skills: {}\n  " + filepath.ToSlash(root) + ":\n    targets: [claude, codex]\n    skills: {}\n    agents: {}\n")
	if err := gate.Unlock(); err != nil {
		t.Fatal(err)
	}
	select {
	case r := <-done:
		r.AssertSuccess(t)
	case <-time.After(5 * time.Second):
		t.Fatal("edit did not complete")
	}
	r = sb.RunCLI("project", "show", root, "--json")
	r.AssertSuccess(t)
	if projectJSON(t, r)["project"].(map[string]any)["agents"] == nil {
		t.Fatal("patch lost concurrent agents setting", r.Stdout)
	}
}

func TestProject_PartialEditSaveFailure(t *testing.T) {
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("fixture needs Unix directory permissions")
	}
	for _, jsonOutput := range []bool{false, true} {
		t.Run(map[bool]string{false: "text", true: "json"}[jsonOutput], func(t *testing.T) {
			sb, root := projectFixture(t)
			sb.RunCLI("project", "add", root, "--target", "claude", "--json").AssertSuccess(t)
			target := filepath.Join(root, ".claude", "skills")
			if err := os.MkdirAll(target, 0755); err != nil {
				t.Fatal(err)
			}
			manifest := filepath.Join(target, ".skillshare-manifest.json")
			if err := os.WriteFile(manifest, []byte("{}"), 0644); err != nil {
				t.Fatal(err)
			}
			// The lock stays usable; creating the config.yaml temporary file fails.
			configDir := filepath.Dir(sb.ConfigPath)
			if err := os.Chmod(configDir, 0555); err != nil {
				t.Fatal(err)
			}
			defer os.Chmod(configDir, 0700)
			args := []string{"project", "edit", root, "--no-skills"}
			if jsonOutput {
				args = append(args, "--json")
			}
			r := sb.RunCLI(args...)
			if r.ExitCode == 0 {
				t.Fatal("save unexpectedly succeeded")
			}
			if _, err := os.Stat(manifest); !os.IsNotExist(err) {
				t.Fatalf("fixture failed before detach: %v %+v", err, r)
			}
			if jsonOutput {
				got := projectJSON(t, r)
				if got["applied"] != false || got["registration"] != "kept" || got["detach"] == nil {
					t.Fatalf("partial result: %s", r.Stdout)
				}
			} else if !strings.Contains(r.Stdout, "kept") || !strings.Contains(r.Stdout, "Removed") {
				t.Fatalf("partial text lost work: %+v", r)
			}
			entries := projectLogs(t, sb)
			if len(entries) != 2 || entries[1]["status"] != "partial" {
				t.Fatalf("partial edit not logged once: %+v", entries)
			}
		})
	}
}

func TestProject_SyncFailureExitStatus(t *testing.T) {
	for _, tc := range []struct {
		name, part string
		conflict   bool
	}{
		{"invalid config", "config", false},
		{"symlink conflict", "skill", true},
	} {
		for _, action := range []string{"sync", "add", "edit"} {
			t.Run(tc.name+"/"+action, func(t *testing.T) {
				sb, root := projectFixture(t)
				sb.CreateSkill("alpha", map[string]string{"SKILL.md": "---\nname: alpha\n---\n# Alpha\n"})
				sb.RunCLI("project", "add", root, "--target", "claude,codex", "--skills-mode", "symlink", "--json").AssertSuccess(t)
				target := filepath.Join(root, ".claude", "skills")
				if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
					t.Fatal(err)
				}
				if tc.conflict {
					wrong := filepath.Join(sb.Home, "wrong-source")
					if err := os.MkdirAll(wrong, 0755); err != nil {
						t.Fatal(err)
					}
					if err := os.Symlink(wrong, target); err != nil {
						t.Skipf("fixture requires directory symlink: %v", err)
					}
				} else if err := os.WriteFile(target, []byte("blocked"), 0644); err != nil {
					t.Fatal(err)
				}
				args := []string{"project", action, root, "--json"}
				if action != "sync" {
					args = append(args, "--sync")
				}
				if action == "add" {
					args = append(args, "--target", "claude,codex", "--skills-mode", "symlink")
				}
				for _, preview := range []bool{true, false} {
					t.Run(map[bool]string{true: "preview", false: "apply"}[preview], func(t *testing.T) {
						before := projectTree(t, sb.Home)
						command := append([]string{}, args...)
						if preview {
							command = append(command, "--dry-run")
						}
						r := sb.RunCLI(command...)
						wantFailure := !preview || !tc.conflict
						if (r.ExitCode != 0) != wantFailure {
							t.Errorf("exit = %d, want failure %v: %s", r.ExitCode, wantFailure, r.Stdout)
						}
						got := projectJSON(t, r)["sync"].(map[string]any)
						failed, results := got["failed"].([]any), got["results"].([]any)
						if len(failed) != 1 || len(results) != 1 {
							t.Fatalf("lost failure or completed target: %s", r.Stdout)
						}
						failure := failed[0].(map[string]any)
						conflict, _ := failure["conflict"].(bool)
						if failure["target"] != "app@claude" || failure["part"] != tc.part || conflict != tc.conflict || results[0].(map[string]any)["target"] != "app@codex" {
							t.Errorf("incorrect failure classification or completed target: %s", r.Stdout)
						}
						if preview && !reflect.DeepEqual(before, projectTree(t, sb.Home)) {
							t.Fatal("preview wrote state")
						}
					})
				}
			})
		}
	}
}

func TestProject_AddExistingMissingDirectory(t *testing.T) {
	sb, root := projectFixture(t)
	args := []string{"project", "add", root, "--target", "claude", "--json"}
	sb.RunCLI(args...).AssertSuccess(t)
	before, _ := os.ReadFile(sb.ConfigPath)
	if err := os.Rename(root, root+"-moved"); err != nil {
		t.Fatal(err)
	}
	r := sb.RunCLI(args...)
	r.AssertFailure(t)
	if !strings.Contains(r.Stdout, "folder not found") {
		t.Fatal("add accepted a missing directory:", r.Stdout)
	}
	if after, _ := os.ReadFile(sb.ConfigPath); !bytes.Equal(before, after) {
		t.Fatal("failed re-add changed registration")
	}
}

func TestProject_ReAddValidationErrors(t *testing.T) {
	sb, root := projectFixture(t)
	sb.RunCLI("project", "add", root, "--target", "claude", "--json").AssertSuccess(t)
	r := sb.RunCLI("project", "add", root, "--target", "claude", "--skills-mode", "bogus", "--json")
	r.AssertFailure(t)
	if !strings.Contains(r.Stdout, "invalid sync mode") {
		t.Fatal("re-add hides validation error:", r.Stdout)
	}
}

type projectPromptCapture struct {
	mu    sync.Mutex
	buf   bytes.Buffer
	ready chan struct{}
	once  sync.Once
}

func (c *projectPromptCapture) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	n, err := c.buf.Write(p)
	if strings.Contains(c.buf.String(), "[y/N]") {
		c.once.Do(func() { close(c.ready) })
	}
	return n, err
}
func (c *projectPromptCapture) String() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.buf.String()
}

func TestProject_RemovePromptDoesNotHoldLock(t *testing.T) {
	for _, change := range []bool{false, true} {
		t.Run(map[bool]string{false: "cancel", true: "changed registration"}[change], func(t *testing.T) {
			sb, root := projectFixture(t)
			sb.RunCLI("project", "add", root, "--target", "claude", "--json").AssertSuccess(t)
			cmd := exec.Command(sb.BinaryPath, "project", "remove", root)
			cmd.Env = append(os.Environ(), "HOME="+sb.Home, "SKILLSHARE_CONFIG="+sb.ConfigPath)
			output := &projectPromptCapture{ready: make(chan struct{})}
			cmd.Stdout = output
			cmd.Stderr = output
			input, err := cmd.StdinPipe()
			if err != nil {
				t.Fatal(err)
			}
			defer input.Close()
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = cmd.Process.Kill() })
			select {
			case <-output.ready:
			case <-time.After(10 * time.Second):
				t.Fatal("remove never reached confirmation:", output.String())
			}
			gate := flock.New(projectLockPath(t, sb))
			defer gate.Close()
			ok, err := gate.TryLock()
			if err != nil {
				t.Fatal(err)
			}
			if !ok {
				_, _ = input.Write([]byte("n\n"))
				_ = cmd.Wait()
				t.Fatal("unanswered remove holds the mutation lock")
			}
			if change {
				localPath, err := config.LocalProjectsPath(sb.ConfigPath)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(localPath, []byte("version: 1\nprojects:\n  "+filepath.ToSlash(root)+":\n    name: changed\n    targets: [claude]\n    skills: {}\n"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if err := gate.Unlock(); err != nil {
				t.Fatal(err)
			}
			answer := "n\n"
			if change {
				answer = "y\n"
			}
			if _, err := input.Write([]byte(answer)); err != nil {
				t.Fatal(err)
			}
			err = cmd.Wait()
			if change && (err == nil || !strings.Contains(output.String(), "changed while confirming")) {
				t.Fatal("removed changed registration:", output.String(), err)
			}
			if !change && err != nil {
				t.Fatal("cancel failed:", output.String(), err)
			}
			r := sb.RunCLI("project", "show", root, "--json")
			r.AssertSuccess(t)
			if change && projectJSON(t, r)["project"].(map[string]any)["name"] != "changed" {
				t.Fatal("confirmation overwrote new registration")
			}
		})
	}
}

func TestProject_SourceNotAvailable(t *testing.T) {
	for _, change := range [][]string{
		{"remove", "app", "--yes"},
		{"edit", "app", "--target", "cursor"},
		{"edit", "app", "--no-skills"},
	} {
		t.Run(strings.Join(change, " "), func(t *testing.T) {
			sb, root := projectFixture(t)
			sb.CreateSkill("alpha", map[string]string{"SKILL.md": "# Alpha"})
			sb.RunCLI("project", "add", root, "--target", "claude,cursor", "--sync").AssertSuccess(t)
			if err := os.Rename(sb.SourcePath, sb.SourcePath+"-unmounted"); err != nil {
				t.Fatal(err)
			}
			before, config := projectTree(t, root), sb.ReadFile(sb.ConfigPath)
			args := append([]string{"project"}, change...)

			for _, extra := range [][]string{{"--dry-run"}, nil, {"--json"}} {
				result := sb.RunCLI(append(args, extra...)...)
				result.AssertFailure(t)
				result.AssertAnyOutputContains(t, "use --force to remove the links anyway")
			}
			if got := projectTree(t, root); !reflect.DeepEqual(got, before) {
				t.Errorf("a refused change touched the project: %v", got)
			}
			if got := sb.ReadFile(sb.ConfigPath); got != config {
				t.Errorf("a refused change was saved:\n%s", got)
			}

			result := sb.RunCLI(append(args, "-f")...)
			result.AssertSuccess(t)
			result.AssertAnyOutputContains(t, "the skills there are not copied back")
			if _, err := os.Lstat(filepath.Join(root, ".claude", "skills", "alpha")); !os.IsNotExist(err) {
				t.Errorf("--force left the link: %v", err)
			}
		})
	}
}

func TestProject_RefusedRemovalDoesNotAsk(t *testing.T) {
	sb, root := projectFixture(t)
	sb.CreateSkill("alpha", map[string]string{"SKILL.md": "# Alpha"})
	sb.RunCLI("project", "add", root, "--target", "claude", "--sync").AssertSuccess(t)
	if err := os.Rename(sb.SourcePath, sb.SourcePath+"-unmounted"); err != nil {
		t.Fatal(err)
	}
	result := sb.RunCLIWithInput("y\n", "project", "remove", "app")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "use --force to remove the links anyway")
	result.AssertOutputNotContains(t, "Remove project")

	forced := sb.RunCLIWithInput("y\n", "project", "remove", "app", "--force")
	forced.AssertSuccess(t)
}

// A machine-local copy over config.yaml's project still syncs through that one
// when removed alone, so only --shared lets go of the links.
func TestProject_SharedRemovalIsCheckedBeforeAsking(t *testing.T) {
	sb, root := projectFixture(t)
	sb.CreateSkill("alpha", map[string]string{"SKILL.md": "# Alpha"})
	sb.RunCLI("project", "add", root, "--target", "claude").AssertSuccess(t)
	sb.RunCLI("project", "edit", "app", "--target", "claude,cursor", "--sync").AssertSuccess(t)
	sb.RunCLI("project", "localize", "app").AssertSuccess(t)
	if err := os.Rename(sb.SourcePath, sb.SourcePath+"-unmounted"); err != nil {
		t.Fatal(err)
	}
	result := sb.RunCLIWithInput("n\n", "project", "remove", "app", "--shared")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "use --force to remove the links anyway")
}

// The source is there, but the drive of a folder linked into it is not.
func TestRemove_LinkedFolderNotAvailable(t *testing.T) {
	remove := []string{"target", "remove", "claude", "-g"}
	for name, args := range map[string][]string{"project": {"project", "remove", "app", "--yes"}, "merge": remove, "symlink": remove} {
		t.Run(name, func(t *testing.T) {
			sb, root := projectFixture(t)
			sb.CreateSkill("alpha", map[string]string{"SKILL.md": "# Alpha"})
			drive := filepath.Join(sb.Root, "drive")
			sb.WriteFile(filepath.Join(drive, "team", "beta", "SKILL.md"), "---\nname: beta\n---\n# Beta")
			skills := filepath.Join(root, ".claude", "skills")
			if name != "project" {
				skills = filepath.Join(sb.Home, "tool", "skills")
				sb.WriteConfig("source: " + sb.SourcePath + "\nmode: " + name + "\ntargets:\n  claude:\n    path: " + skills + "\n")
			} else {
				sb.RunCLI("project", "add", root, "--target", "claude").AssertSuccess(t)
			}
			sb.RunCLI("link", filepath.Join(drive, "team"), "--enable", "-g").AssertSuccess(t)
			sb.RunCLI("sync", "-g").AssertSuccess(t)
			link := filepath.Join(skills, "_team__beta")
			if name == "symlink" {
				link = skills
			}
			if _, err := os.Stat(link); err != nil {
				t.Fatalf("fixture: %v", err)
			}
			if err := os.Rename(drive, drive+"-unmounted"); err != nil {
				t.Fatal(err)
			}

			refused := sb.RunCLI(args...)
			refused.AssertFailure(t)
			refused.AssertAnyOutputContains(t, "_team")
			if _, err := os.Readlink(link); err != nil {
				t.Fatalf("a refused removal deleted the link: %v", err)
			}

			sb.RunCLI(append(args, "--force")...).AssertSuccess(t)
			if _, err := os.Readlink(link); err == nil {
				t.Error("--force left the link")
			}
			if _, err := os.Stat(filepath.Join(skills, "alpha", "SKILL.md")); err != nil {
				t.Errorf("--force did not copy the available skill back: %v", err)
			}
		})
	}
}

func TestProject_ForceOnlyForEditAndRemove(t *testing.T) {
	sb, root := projectFixture(t)
	result := sb.RunCLI("project", "add", root, "--target", "claude", "--force")
	result.AssertFailure(t)
	result.AssertAnyOutputContains(t, "--force requires project edit or remove")
}
