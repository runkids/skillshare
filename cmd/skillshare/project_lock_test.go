package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"skillshare/internal/config"
	"skillshare/internal/oplog"
	"skillshare/internal/projects"
	"skillshare/internal/search"
	"skillshare/internal/trash"
)

func TestLockProject_SaysItWaitsAndGivesUp(t *testing.T) {
	defer func(wait time.Duration) { projectLockWait = wait }(projectLockWait)
	projectLockWait = 50 * time.Millisecond
	root := holdProject(t)
	var err error

	out := captureStdout(t, func() { _, _, err = lockProject(root) })

	if !strings.Contains(out, "Waiting for another skillshare command") {
		t.Errorf("printed %q, want it to say why nothing happens", out)
	}
	if err == nil || !strings.Contains(err.Error(), "another skillshare process is still changing this project") {
		t.Errorf("err = %v, want it to name the other command", err)
	}
}

// Without a home folder the state directory is a relative path, so the lock
// would end up among the project's own files.
func TestLockProject_LeavesNoLockInTheProject(t *testing.T) {
	for _, name := range []string{"HOME", "USERPROFILE", "LOCALAPPDATA", "XDG_STATE_HOME"} {
		t.Setenv(name, "")
	}
	root := t.TempDir()
	t.Chdir(root)

	release, warning, err := lockProject(root)

	if err != nil || warning == "" {
		t.Fatalf("warning = %q, err = %v, want a warning only", warning, err)
	}
	release()
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
		t.Errorf("left in the project: %v, %v", entries, err)
	}
}

// A --json command that waits keeps its output a single JSON document.
func TestLockProjectChange_JSONKeepsTheNoticeOffStdout(t *testing.T) {
	defer func(wait time.Duration) { projectLockWait = wait }(projectLockWait)
	projectLockWait = 50 * time.Millisecond
	root := holdProject(t)

	out := captureStdout(t, func() { _, _ = lockProjectChange(root, false, true) })

	if out != "" {
		t.Errorf("stdout = %q, want nothing", out)
	}
}

// Giving up is a failed command, so the operation log has it.
func TestLockProjectChange_GivingUpIsLogged(t *testing.T) {
	defer func(wait time.Duration) { projectLockWait = wait }(projectLockWait)
	projectLockWait = 50 * time.Millisecond
	for op, run := range map[string]func() error{
		"move":             func() error { return cmdMove([]string{"alpha", "grp", "-p"}) },
		"link":             func() error { return cmdLink([]string{"./kit", "-p"}) },
		"unlink":           func() error { return cmdUnlink([]string{"box", "-p"}) },
		"uninstall":        func() error { return cmdUninstall([]string{"alpha", "-p", "--force"}) },
		"uninstall agents": func() error { return cmdUninstall([]string{"agents", "helper", "-p", "--force"}) },
		"update":           func() error { return cmdUpdate([]string{"alpha", "-p"}) },
		"update agents":    func() error { return cmdUpdate([]string{"agents", "--all", "-p"}) },
		"restore":          func() error { return cmdTrash([]string{"restore", "alpha", "-p"}) },
		"plugin unpack":    func() error { return cmdPlugin([]string{"unpack", "./kit", "--all-skills", "--no-mcp", "-p"}) },
		"plugin update":    func() error { return cmdPlugin([]string{"update", "kit", "-p"}) },
		"plugin remove":    func() error { return cmdPlugin([]string{"remove", "kit", "-p"}) },
	} {
		t.Run(op, func(t *testing.T) {
			root := holdProject(t)
			t.Chdir(root)

			captureStdout(t, func() {
				if err := run(); !errors.Is(err, projects.ErrBusy) {
					t.Errorf("err = %v, want busy", err)
				}
			})

			entries, err := oplog.Read(config.ProjectConfigPath(root), oplog.OpsFile, 10)
			if err != nil || len(entries) != 1 || entries[0].Status != "error" {
				t.Errorf("log = %+v, %v, want one failed entry", entries, err)
			}
		})
	}
}

// The interactive installs and the trash screen take the lock too.
func TestProjectLock_InteractiveChangesWait(t *testing.T) {
	defer func(wait time.Duration) { projectLockWait = wait }(projectLockWait)
	projectLockWait = 50 * time.Millisecond
	root := holdProject(t)
	picked := search.SearchResult{Name: "one", Source: filepath.Join(root, "kit", "skills", "one")}
	for name, run := range map[string]func() error{
		"search one": func() error { return installFromSearchResultProject(picked, root) },
		"search several": func() error {
			return batchInstallFromSearchWithProgress([]search.SearchResult{picked}, modeProject, root)
		},
		"trash screen": func() error {
			dir := filepath.Join(root, ".skillshare")
			m := newTrashTUIModel(nil, "", "", filepath.Join(dir, "skills"), filepath.Join(dir, "agents"), config.ProjectConfigPath(root), "project")
			m.confirmAction, m.confirmEntries = "restore", []trash.TrashEntry{{Name: "alpha"}}
			_, cmd := m.startOperation()
			msg := cmd()
			if batch, ok := msg.(tea.BatchMsg); ok {
				for _, c := range batch {
					if done, ok := c().(trashOpDoneMsg); ok {
						msg = done
					}
				}
			}
			return msg.(trashOpDoneMsg).err
		},
	} {
		var err error
		captureStdout(t, func() { err = run() })
		if err == nil || !strings.Contains(err.Error(), projects.ErrBusy.Error()) {
			t.Errorf("%s: err = %v, want busy", name, err)
		}
	}
}

// A preview that writes a missing gitignored config again is a change.
func TestLockProjectChange_PreviewWaitsOnlyWhenItWritesTheConfig(t *testing.T) {
	defer func(wait time.Duration) { projectLockWait = wait }(projectLockWait)
	projectLockWait = 50 * time.Millisecond
	root := holdProject(t)
	preview := func() (err error) {
		captureStdout(t, func() { _, err = lockProjectChange(root, true, false) })
		return err
	}

	if err := preview(); err != nil {
		t.Errorf("preview = %v, want no wait", err)
	}
	if err := os.WriteFile(filepath.Join(root, ".skillshare", ".gitignore"), []byte("config.yaml\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(config.ProjectConfigPath(root)); err != nil {
		t.Fatal(err)
	}
	if err := preview(); !errors.Is(err, projects.ErrBusy) {
		t.Errorf("preview that writes config.yaml = %v, want busy", err)
	}
}

// Without a usable state directory the change goes on, and says so where it
// does not break the output.
func TestLockProjectChange_WarnsWhenItCannotProtect(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "file"))
	if err := os.WriteFile(filepath.Join(root, "file"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, jsonOutput := range []bool{false, true} {
		var err error
		var stdout string
		errFile, realStderr := filepath.Join(root, "stderr"), os.Stderr
		f, openErr := os.Create(errFile)
		if openErr != nil {
			t.Fatal(openErr)
		}
		os.Stderr = f
		stdout = captureStdout(t, func() { _, err = lockProjectChange(root, false, jsonOutput) })
		os.Stderr = realStderr
		f.Close()
		raw, _ := os.ReadFile(errFile)
		stderr := string(raw)
		shown, quiet := stdout, stderr
		if jsonOutput {
			shown, quiet = stderr, stdout
		}
		if err != nil || !strings.Contains(shown, "not protected") || quiet != "" {
			t.Errorf("json=%t: err = %v, stdout = %q, stderr = %q", jsonOutput, err, stdout, stderr)
		}
	}
}

// holdProject is a project another command is changing, with an unpacked
// bundle named kit.
func holdProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	t.Setenv("HOME", filepath.Join(root, "home"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
	for path, body := range map[string]string{
		".skillshare/config.yaml":        "targets: []\nbundles:\n  - name: kit\n    source: ./kit\n",
		".skillshare/agents/helper.md":   "---\nname: helper\n---\n",
		".skillshare/skills/.keep":       "",
		"kit/.claude-plugin/plugin.json": `{"name":"kit","version":"1.0.0"}`,
		"kit/skills/one/SKILL.md":        "---\nname: one\ndescription: One\n---\n",
	} {
		full := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	held, err := projects.LockConfig(context.Background(), config.ProjectConfigPath(root))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(held)
	return root
}
