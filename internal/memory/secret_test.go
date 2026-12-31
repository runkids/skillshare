package memory

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	syncpkg "skillshare/internal/sync"
)

var fakeToken = "gh" + "p_" + strings.Repeat("a1B2", 9)

// found counts the files below dir that hold the value, in text or in name.
func found(t *testing.T, dir, value string) (n int) {
	t.Helper()
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if strings.Contains(entry.Name(), value) {
			n++
		}
		if entry.Type().IsRegular() {
			if data, err := os.ReadFile(path); err != nil {
				return err
			} else if strings.Contains(string(data), value) {
				n++
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func secretHome(t *testing.T) (home, root string) {
	t.Helper()
	home = t.TempDir()
	for _, name := range []string{"HOME", "USERPROFILE"} {
		t.Setenv(name, home)
	}
	for _, name := range []string{"XDG_CONFIG_HOME", "XDG_STATE_HOME", "XDG_DATA_HOME", "XDG_CACHE_HOME"} {
		t.Setenv(name, filepath.Join(home, strings.ToLower(name)))
	}
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(home, "config", "config.yaml"))
	root = filepath.Join(home, "notes")
	if err := Init(root, true); err != nil {
		t.Fatal(err)
	}
	return home, root
}

func TestASecretIsRefusedBeforeAnythingIsWritten(t *testing.T) {
	home, root := secretHome(t)
	a, err := Write(root, "a.md", "---\ntype: guide\n---\n# A\n", "")
	if err != nil {
		t.Fatal(err)
	}
	project := filepath.Join(home, "repo")
	if err := os.Mkdir(project, 0755); err != nil {
		t.Fatal(err)
	}
	h, err := UpdateHandoff(project, HandoffRequest{Action: "create", ID: "task", Content: "## Goal\n"})
	if err != nil {
		t.Fatal(err)
	}
	handoff := func(run func(string, HandoffRequest) (Handoff, error), req HandoffRequest) func() error {
		return func() error { _, err := run(project, req); return err }
	}
	write := func(rel, content, version string) func() error {
		return func() error { _, err := Write(root, rel, content, version); return err }
	}
	for name, run := range map[string]func() error{
		"text of a new note":   write("b.md", "# B\n\n"+fakeToken+"\n", ""),
		"text of a saved note": write("a.md", a.Content+fakeToken+"\n", a.Version),
		"text, stale version":  write("a.md", a.Content+fakeToken+"\n", "0"),
		"frontmatter":          write("a.md", "---\ntype: guide\nresource: "+fakeToken+"\n---\n# A\n", a.Version),
		"a file name":          write(fakeToken+".md", "# B\n", ""),
		"a folder name":        write("ops/"+fakeToken+"/b.md", "# B\n", ""),
		"an invalid file name": write("../"+fakeToken+".md", "# B\n", ""),
		"a new name":           func() error { _, err := Move(root, "a.md", fakeToken+".md", a.Version); return err },
		"an archive reason":    func() error { _, err := Archive(root, "a.md", "leaked "+fakeToken, a.Version, time.Now()); return err },
		"a quoted reason": func() error {
			_, err := Archive(root, "a.md", "pass"+`word: "`+strings.Repeat("a1", 10)+`"`, a.Version, time.Now())
			return err
		},
		"a handoff":              handoff(UpdateHandoff, HandoffRequest{Action: "create", ID: "b", Content: fakeToken}),
		"a handoff's name":       handoff(UpdateHandoff, HandoffRequest{Action: "create", ID: fakeToken, Content: "x"}),
		"a handoff's owner":      handoff(UpdateHandoff, HandoffRequest{Action: "claim", ID: "task", Version: h.Version, Owner: fakeToken}),
		"a preview of a handoff": handoff(PreviewHandoff, HandoffRequest{Action: "create", ID: "b", Content: fakeToken}),
	} {
		if err := run(); !errors.Is(err, ErrSecret) || strings.Contains(err.Error(), fakeToken) {
			t.Errorf("%s: %v", name, err)
		}
		if n := found(t, home, fakeToken); n != 0 {
			t.Errorf("%s: the value is in %d files", name, n)
		}
	}
	if now, err := Read(root, "a.md"); err != nil || now.Version != a.Version {
		t.Errorf("the note changed: %v", err)
	}
	if _, err := Write(root, "env.md", "# Env\n\nUse `api_key: \"${DEPLOY_TOKEN_FOR_STAGING}\"`.\n", ""); err != nil {
		t.Errorf("naming a variable: %v", err)
	}
}

// A folder can hold such a value from before. It can still be worked with, and
// above all cleaned, and the log takes no new copy of it.
func TestASavedSecretCanBeTakenOut(t *testing.T) {
	_, root := secretHome(t)
	other := "sk" + "_live_" + strings.Repeat("a1", 10)
	for rel, text := range map[string]string{"old.md": "# Old\n\n" + fakeToken + "\n" + other + "\n", fakeToken + ".md": "# Named\n"} {
		if err := os.WriteFile(filepath.Join(root, rel), []byte(text), 0644); err != nil {
			t.Fatal(err)
		}
	}
	note, err := Read(root, "old.md")
	if err != nil {
		t.Fatal(err)
	}
	if note, err = Write(root, "old.md", note.Content+"\nMore.\n", note.Version); err != nil {
		t.Fatalf("an edit beside it: %v", err)
	}
	if note, err = Archive(root, "old.md", "No longer used", note.Version, time.Now()); err != nil {
		t.Fatalf("archive: %v", err)
	}
	if note, err = Write(root, "old.md", strings.Replace(note.Content, other, "[removed]", 1), note.Version); err != nil {
		t.Fatalf("one of two out: %v", err)
	}
	if note, err = Write(root, "old.md", strings.Replace(note.Content, fakeToken, "[removed]", 1), note.Version); err != nil {
		t.Fatalf("the last one out: %v", err)
	}
	if _, err = Write(root, "old.md", note.Content+fakeToken, note.Version); !errors.Is(err, ErrSecret) {
		t.Errorf("put back: %v", err)
	}

	named, err := Read(root, fakeToken+".md")
	if err != nil {
		t.Fatal(err)
	}
	moved, err := Move(root, fakeToken+".md", "clean.md", named.Version)
	if err != nil || moved.LogCode != "secret" || strings.Contains(moved.LogError, fakeToken) {
		t.Errorf("renamed: %+v %v", moved.LogFailure, err)
	}
	if n := found(t, root, fakeToken); n != 0 {
		t.Errorf("the value is still in %d places", n)
	}
	if err := os.WriteFile(filepath.Join(root, fakeToken+".md"), []byte("# Named\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if gone, err := Delete(root, fakeToken+".md", named.Version); err != nil || gone.LogCode != "secret" {
		t.Errorf("deleted: %+v %v", gone.LogFailure, err)
	}
	if n := found(t, root, fakeToken); n != 0 {
		t.Errorf("the value is still in %d places after a deletion", n)
	}
}

func TestAnErrorDoesNotRepeatASecret(t *testing.T) {
	_, err := Read(t.TempDir(), fakeToken+".md")
	if !strings.Contains(err.Error(), fakeToken) {
		t.Fatalf("the system no longer names the file: %v", err)
	}
	safe := SafeError(err)
	if strings.Contains(safe.Error(), fakeToken) || !errors.Is(safe, os.ErrNotExist) {
		t.Errorf("safe = %v", safe)
	}
	if plain := errors.New("plain"); SafeError(plain) != plain || SafeError(nil) != nil {
		t.Error("another error was changed")
	}
	if Loggable(fakeToken+".md") != Hidden || Loggable("ops/a.md") != "ops/a.md" {
		t.Error("log text")
	}
}

// Taking a value out keeps the old text as a backup, which must not be the way
// back in. The backup itself stays, and files that are no notes are left alone.
func TestARestoreDoesNotBringASecretBack(t *testing.T) {
	home, _ := secretHome(t)
	project := filepath.Join(home, "repo")
	root := filepath.Join(project, ".skillshare", "extras", "memory")
	if err := os.MkdirAll(root, 0755); err != nil {
		t.Fatal(err)
	}
	for file, text := range map[string]string{
		filepath.Join(project, ".skillshare", "config.yaml"): "targets: []\n",
		filepath.Join(root, "clean.md"):                      "# Clean\n\n" + fakeToken + "\n",
		filepath.Join(project, "AGENTS.md"):                  "# Mine\n\n" + fakeToken + "\n",
	} {
		if err := os.WriteFile(file, []byte(text), 0644); err != nil {
			t.Fatal(err)
		}
	}
	note, err := Read(root, "clean.md")
	if err != nil {
		t.Fatal(err)
	}
	if note, err = Write(root, "clean.md", "# Clean\n\nRotated.\n", note.Version); err != nil {
		t.Fatal(err)
	}
	if note, err = Write(root, "clean.md", "# Clean\n\nRotated twice.\n", note.Version); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "clean.md")
	versions, err := syncpkg.FileBackupVersions(path)
	if err != nil || len(versions) != 2 {
		t.Fatalf("%d versions, %v", len(versions), err)
	}
	old, clean := versions[1].ID, versions[0].ID
	if data, _, err := syncpkg.ReadFileBackupVersion(path, old); err != nil || !strings.Contains(string(data), fakeToken) {
		old, clean = clean, old
	}
	if saved, _, err := RestoreBackup(path, old, false); !errors.Is(err, ErrSecretBackup) || saved != "" || strings.Contains(err.Error(), fakeToken) {
		t.Errorf("over the clean note: %q %v", saved, err)
	}
	if now, err := Read(root, "clean.md"); err != nil || now.Version != note.Version {
		t.Errorf("the note changed: %v", err)
	}
	if after, err := syncpkg.FileBackupVersions(path); err != nil || len(after) != len(versions) {
		t.Errorf("%d backups, had %d, %v", len(after), len(versions), err)
	}
	if _, _, err := RestoreBackup(path, clean, false); err != nil {
		t.Errorf("a clean version: %v", err)
	}
	// The value is there already, so putting back what else changed adds nothing.
	if err := os.WriteFile(path, []byte("# Still\n\n"+fakeToken+"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := RestoreBackup(path, old, false); err != nil {
		t.Errorf("over a note that holds the value: %v", err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, _, err := RestoreBackup(path, old, false); !errors.Is(err, ErrSecretBackup) {
		t.Errorf("after a deletion: %v", err)
	}
	named := filepath.Join(root, fakeToken+".md")
	if err := os.WriteFile(named, []byte("# Clean text\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := syncpkg.BackupFile(named, syncpkg.BackupReasonDelete); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(named); err != nil {
		t.Fatal(err)
	}
	if versions, err := syncpkg.FileBackupVersions(named); err != nil || len(versions) != 1 {
		t.Fatalf("%d versions, %v", len(versions), err)
	} else if _, _, err := RestoreBackup(named, versions[0].ID, false); !errors.Is(err, ErrSecretBackup) {
		t.Errorf("under its name: %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("the note is back: %v", err)
	}

	agents := filepath.Join(project, "AGENTS.md")
	if err := syncpkg.BackupFile(agents, syncpkg.BackupReasonEdit); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(agents, []byte("# Mine\n"), 0644); err != nil {
		t.Fatal(err)
	}
	versions, err = syncpkg.FileBackupVersions(agents)
	if err != nil || len(versions) == 0 {
		t.Fatal(err)
	}
	if _, _, err := RestoreBackup(agents, versions[0].ID, false); err != nil {
		t.Errorf("a file that is no note: %v", err)
	}
}

func TestAHandoffKeepsNoSecretFromItsBranchOrItsBackup(t *testing.T) {
	home, _ := secretHome(t)
	project := filepath.Join(home, "repo")
	for _, args := range [][]string{
		{"init", "-q", project},
		{"-C", project, "symbolic-ref", "HEAD", "refs/heads/" + fakeToken},
		{"-C", project, "-c", "user.name=t", "-c", "user.email=t@example.invalid", "commit", "-q", "--allow-empty", "-m", "x"},
	} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
	}
	h, err := UpdateHandoff(project, HandoffRequest{Action: "create", ID: "task", Content: "## Goal\n"})
	if err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(h.Path); err != nil || h.Commit == "" || h.Branch != "" || strings.Contains(string(data), fakeToken) {
		t.Errorf("branch %q, %v", h.Branch, err)
	}
	// One saved before the check existed.
	data, _ := os.ReadFile(h.Path)
	if err := os.WriteFile(h.Path, append(data, fakeToken...), 0600); err != nil {
		t.Fatal(err)
	}
	if err := syncpkg.BackupFile(h.Path, syncpkg.BackupReasonDelete); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(h.Path); err != nil {
		t.Fatal(err)
	}
	versions, err := syncpkg.FileBackupVersions(h.Path)
	if err != nil || len(versions) != 1 {
		t.Fatalf("%d versions, %v", len(versions), err)
	}
	if _, _, err := RestoreBackup(h.Path, versions[0].ID, false); !errors.Is(err, ErrSecretBackup) {
		t.Errorf("restored: %v", err)
	}
}

func TestAFolderNamedLikeASecretStaysOutOfHandoffsAndLabels(t *testing.T) {
	home, _ := secretHome(t)
	project := filepath.Join(home, fakeToken, "web")
	if err := os.MkdirAll(project, 0755); err != nil {
		t.Fatal(err)
	}
	create := HandoffRequest{Action: "create", ID: "task", Content: "## Goal\n"}
	for name, run := range map[string]func(string, HandoffRequest) (Handoff, error){"preview": PreviewHandoff, "create": UpdateHandoff} {
		h, err := run(project, create)
		if !errors.Is(err, ErrSecretProject) || strings.Contains(err.Error(), fakeToken) || h.Project != "" {
			t.Errorf("%s: %q, %v", name, h.Project, err)
		}
	}
	// One that is already there can still be claimed and closed.
	if _, err := UpdateHandoff(project, HandoffRequest{Action: "claim", ID: "task", Owner: "me", Version: "0"}); err == nil || errors.Is(err, ErrSecretProject) {
		t.Errorf("claim: %v", err)
	}
	if list, err := ListHandoffs(project); err != nil || len(list.Active) != 0 {
		t.Errorf("%d handoffs, %v", len(list.Active), err)
	}
	if _, err := UpdateHandoff("", create); err != nil {
		t.Errorf("one without a project: %v", err)
	}
	safe := filepath.Join(home, "web")
	if err := os.MkdirAll(safe, 0755); err != nil {
		t.Fatal(err)
	}
	if h, err := UpdateHandoff(safe, create); err != nil {
		t.Error(err)
	} else if read, err := ReadHandoff(safe, h.ID); err != nil || read.ProjectLabel != PathLabel(read.Project, "") {
		t.Errorf("label %q, %v", read.ProjectLabel, err)
	}

	for _, tc := range []struct{ path, project, label string }{
		{filepath.Join(project, "notes"), project, "notes"},
		{filepath.Join(project, fakeToken), project, ""},
		{project, "", ""},
		{filepath.Join(home, "notes"), "", "~/notes"},
		{filepath.Join(home, "notes"), safe, "~/notes"},
		{home + "2/notes", "", ""},
	} {
		if got := PathLabel(tc.path, tc.project); got != tc.label {
			t.Errorf("%s in %s: %q, want %q", tc.path, tc.project, got, tc.label)
		}
	}
	for path, want := range map[string]string{
		safe: "~/web", home + "2/web": "…/web", project: "…/web", filepath.Dir(project): "", home + "2/" + fakeToken: "", home + "2/" + fakeToken + "/web": "…/web",
	} {
		if got := ProjectLabel(path); got != want {
			t.Errorf("project %s: %q, want %q", path, got, want)
		}
	}
}

func TestLoggableArgsHidesInsideListsAndKeepsTheOriginal(t *testing.T) {
	args := map[string]any{"files": []string{"a", fakeToken}, "modes": map[string]string{fakeToken: "x", "b": fakeToken}, "n": 2, "path": fakeToken}
	safe := LoggableArgs(args)
	if text := fmt.Sprint(safe); strings.Contains(text, fakeToken) || !strings.Contains(text, "a") || safe["n"] != 2 {
		t.Error(text)
	}
	if args["files"].([]string)[1] != fakeToken || args["path"] != fakeToken || len(args["modes"].(map[string]string)) != 2 {
		t.Error("the caller's values changed")
	}
}
