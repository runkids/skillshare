package memory

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"skillshare/internal/config"
	syncpkg "skillshare/internal/sync"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

func TestHandoffLifecycle(t *testing.T) {
	state, project := t.TempDir(), t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	// A project below the home folder has a label, which the preview has to show too.
	t.Setenv("HOME", filepath.Dir(project))
	t.Setenv("USERPROFILE", filepath.Dir(project))
	req := HandoffRequest{Action: "create", ID: "build", Content: "# Goal\n測試\n---\n\n"}
	preview, err := PreviewHandoff(project, req)
	if err != nil || preview.Content != req.Content || preview.Status != "pending" || preview.UpdatedAt != "" || preview.Warnings == nil {
		t.Fatalf("preview: %+v %v", preview, err)
	}
	if list, err := ListHandoffs(project); err != nil || list.Active == nil || list.Invalid == nil || len(list.Active) != 0 || len(list.Invalid) != 0 {
		t.Fatalf("active before save: %+v %+v %v", list, list.Invalid, err)
	}
	if entries, err := os.ReadDir(state); err != nil || len(entries) > 0 {
		t.Fatalf("preview created files: %v %v", entries, err)
	}
	saved, err := UpdateHandoff(project, req)
	// Only storage assigns the lasting instance and version.
	if saved.Instance == "" || preview.Version == "" {
		t.Fatal("missing instance or preview hash")
	}
	preview.Instance, preview.Version = saved.Instance, saved.Version
	preview.UpdatedAt = saved.UpdatedAt
	if err != nil || !reflect.DeepEqual(saved, preview) || saved.Version == "" || saved.UpdatedAt == "" {
		t.Fatalf("create: %+v %v", saved, err)
	}
	if _, err := UpdateHandoff(project, req); !errors.Is(err, os.ErrExist) {
		t.Fatalf("duplicate: %v", err)
	}
	req.ID = "other"
	if _, err := UpdateHandoff(project, req); err != nil {
		t.Fatal(err)
	}
	if list, err := ListHandoffs(project); err != nil || len(list.Active) != 2 || !reflect.DeepEqual(list.Active[0], saved) {
		t.Fatalf("active: %+v %v", list, err)
	}
	root, err := HandoffRoot(project)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Path != filepath.Join(root, "build.md") {
		t.Fatalf("preview destination: %s", saved.Path)
	}
	if runtime.GOOS != "windows" {
		for _, path := range []string{root, filepath.Join(root, "build.md")} {
			if info, err := os.Stat(path); err != nil || info.Mode().Perm()&0077 != 0 {
				t.Fatalf("expected private storage: %v %v", info, err)
			}
		}
	}
	if notes, err := List(project, ""); err != nil || len(notes) != 0 {
		t.Fatalf("handoffs leaked into project: %v %v", notes, err)
	}
	claim := HandoffRequest{Action: "claim", ID: saved.ID, Version: saved.Version, Owner: "agent"}
	if _, err := PreviewHandoff(project, claim); err != nil {
		t.Fatal(err)
	}
	if read, err := ReadHandoff(project, saved.ID); err != nil || !reflect.DeepEqual(read, saved) {
		t.Fatalf("reading changed pending task: %+v %v", read, err)
	}
	claimed, err := UpdateHandoff(project, claim)
	if err != nil || claimed.Status != "claimed" || claimed.Owner != claim.Owner || claimed.Version == saved.Version {
		t.Fatalf("claim: %+v %v", claimed, err)
	}
	claim.Version = claimed.Version
	claim.Owner = "another"
	if _, err := UpdateHandoff(project, claim); !errors.Is(err, ErrConflict) {
		t.Fatalf("reclaim: %v", err)
	}
	done := HandoffRequest{Action: "complete", ID: saved.ID, Version: saved.Version}
	if _, err := UpdateHandoff(project, done); !errors.Is(err, ErrConflict) {
		t.Fatalf("stale completion: %v", err)
	}
	done.Version = claimed.Version
	completed, err := UpdateHandoff(project, done)
	if err != nil || completed.Status != "completed" || completed.Owner != claimed.Owner {
		t.Fatalf("complete: %+v %v", completed, err)
	}
	if list, err := ListHandoffs(project); err != nil || len(list.Active) != 1 || list.Active[0].ID != "other" {
		t.Fatalf("active after completion: %+v %v", list, err)
	}
	if read, err := ReadHandoff(project, saved.ID); err != nil || !reflect.DeepEqual(read, completed) {
		t.Fatalf("archive: %+v %v", read, err)
	}
}

func TestHandoffListReportsInvalidFiles(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	project := t.TempDir()
	h, err := UpdateHandoff(project, HandoffRequest{Action: "create", ID: "task", Content: "goal"})
	if err != nil {
		t.Fatal(err)
	}
	broken := filepath.Join(filepath.Dir(h.Path), "broken.md")
	if err := os.WriteFile(broken, []byte{0xff}, 0600); err != nil {
		t.Fatal(err)
	}
	overview, err := ListHandoffs(project)

	active, invalid := overview.Active, overview.Invalid
	if err != nil || len(active) != 1 || active[0].ID != h.ID ||
		len(invalid) != 1 || invalid[0].Path != broken || invalid[0].Error == "" {
		t.Fatalf("list: %+v %+v %v", active, invalid, err)
	}
}

func TestHandoffDuplicateCaseAlias(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	project := t.TempDir()
	req := HandoffRequest{Action: "create", ID: "Build", Content: "goal"}
	saved, err := UpdateHandoff(project, req)
	if err != nil {
		t.Fatal(err)
	}
	req.ID = "build"
	alias := filepath.Join(filepath.Dir(saved.Path), req.ID+".md")
	// On a case-sensitive filesystem, simulate a lookup resolving to the same file.
	if _, err := os.Stat(alias); os.IsNotExist(err) {
		if err := os.Link(saved.Path, alias); err != nil {
			t.Fatal(err)
		}
	}
	for _, create := range []func(string, HandoffRequest) (Handoff, error){PreviewHandoff, UpdateHandoff} {
		if _, err := create(project, req); !errors.Is(err, os.ErrExist) {
			t.Fatalf("duplicate case alias: %v", err)
		}
	}
}

func TestHandoffPaths(t *testing.T) {
	state, project := t.TempDir(), t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	for _, req := range []HandoffRequest{
		{Action: "create", ID: "../escape", Content: "bad"},
		{Action: "create", ID: "empty", Content: "  "},
		{Action: "create", ID: "bad", Content: string([]byte{0xff})},
		{Action: "create", ID: "large", Content: strings.Repeat("A", MaxNoteBytes)},
	} {
		if _, err := PreviewHandoff(project, req); err == nil {
			t.Fatalf("accepted invalid request for %q", req.ID)
		}
	}
	root, err := HandoffRoot(project)
	if err != nil {
		t.Fatal(err)
	}
	if other, err := HandoffRoot(t.TempDir()); err != nil || other == root {
		t.Fatalf("unexpected shared root: %q %v", other, err)
	}
	if _, err := HandoffRoot(state); err == nil {
		t.Fatal("storage accepted inside checkout")
	}
	if runtime.GOOS == "windows" {
		return
	}
	alias := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(project, alias); err != nil {
		t.Fatal(err)
	}
	if dir, err := HandoffRoot(alias); err != nil || dir != root {
		t.Fatalf("alias: %q %v", dir, err)
	}
	if err := os.MkdirAll(filepath.Dir(root), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(project, root); err != nil {
		t.Fatal(err)
	}
	if _, err := UpdateHandoff(project, HandoffRequest{Action: "create", ID: "test", Content: "secret"}); err == nil {
		t.Fatal("followed linked handoff root")
	}
}

func TestHandoffRefusesSyncedState(t *testing.T) {
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	cfg := filepath.Join(t.TempDir(), "config.yaml")
	t.Setenv("SKILLSHARE_CONFIG", cfg)
	data := "extras:\n  - name: memory\n    source: " + filepath.ToSlash(state) + "\n"
	if err := os.WriteFile(cfg, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	_, err := UpdateHandoff(t.TempDir(), HandoffRequest{Action: "create", ID: "private", Content: "task"})
	if err == nil || !strings.Contains(err.Error(), "outside the project") {
		t.Fatalf("expected overlapping storage error, got %v", err)
	}
	if entries, err := os.ReadDir(state); err != nil || len(entries) != 0 {
		t.Fatalf("unexpected write to shared state: %v %v", entries, err)
	}
}

func TestHandoffCheckoutWarnings(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	project := t.TempDir()
	testutil.RunGit(t, project, "init", "-b", "main")
	testutil.ConfigureGitUser(t, project)
	testutil.RunGit(t, project, "commit", "--allow-empty", "-m", "base")
	h, err := UpdateHandoff(project, HandoffRequest{Action: "create", ID: "test", Content: "goal"})
	if err != nil || h.Branch != "main" || h.Commit == "" || h.Warning != "" {
		t.Fatalf("create: %+v %v", h, err)
	}
	testutil.RunGit(t, project, "checkout", "-b", "other")
	if got, err := ReadHandoff(project, h.ID); err != nil || got.Warning == "" || got.Version != h.Version ||
		got.CurrentBranch != "other" || !slices.Equal(got.Warnings, []string{"branch_mismatch"}) {
		t.Fatalf("branch mismatch: %+v %v", got, err)
	}
	testutil.RunGit(t, project, "checkout", "main")
	testutil.RunGit(t, project, "commit", "--allow-empty", "-m", "next")
	if got, err := ListHandoffs(project); err != nil || len(got.Active) != 1 || got.Active[0].Warning == "" ||
		got.Active[0].CurrentCommit == h.Commit || !slices.Equal(got.Active[0].Warnings, []string{"commit_mismatch"}) {
		t.Fatalf("commit mismatch: %+v %v", got, err)
	}
}

func TestHandoffConcurrentClaim(t *testing.T) {
	if project := os.Getenv("SKILLSHARE_TEST_HANDOFF_PROJECT"); project != "" {
		_, err := UpdateHandoff(project, HandoffRequest{Action: "claim", ID: "task", Owner: "agent", Version: os.Getenv("SKILLSHARE_TEST_HANDOFF_VERSION")})
		if errors.Is(err, ErrConflict) {
			os.Exit(3)
		}
		if err != nil {
			t.Fatal(err)
		}
		return
	}
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	project := t.TempDir()
	h, err := UpdateHandoff(project, HandoffRequest{Action: "create", ID: "task", Content: "goal"})
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("SKILLSHARE_TEST_HANDOFF_PROJECT", project)
	t.Setenv("SKILLSHARE_TEST_HANDOFF_VERSION", h.Version)
	var claims []*exec.Cmd
	for range 2 {
		cmd := exec.Command(os.Args[0], "-test.run=^TestHandoffConcurrentClaim$")
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		claims = append(claims, cmd)
	}
	wins := 0
	for _, cmd := range claims {
		if err := cmd.Wait(); err == nil {
			wins++
		} else if cmd.ProcessState.ExitCode() != 3 {
			t.Fatal(err)
		}
	}
	if wins != 1 {
		t.Fatalf("expected one successful claim, got %d", wins)
	}
}

func TestGlobalHandoffOverview(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	project, other := t.TempDir(), t.TempDir()
	testutil.RunGit(t, project, "init", "-b", "main")
	testutil.ConfigureGitUser(t, project)
	testutil.RunGit(t, project, "commit", "--allow-empty", "-m", "base")
	t.Chdir(project)
	req := HandoffRequest{Action: "create", ID: "task", Content: "same body"}
	global, err := UpdateHandoff("", req)
	if err != nil || global.Project != "" || global.Commit != "" || global.Branch != "" || global.CurrentBranch != "" {
		t.Fatalf("%+v %v", global, err)
	}
	h, err := UpdateHandoff(project, req)
	if err != nil || !filepath.IsAbs(h.Project) || h.Commit == "" {
		t.Fatalf("%+v %v", h, err)
	}
	second, err := UpdateHandoff(other, req)
	if err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, project, "checkout", "-b", "next")
	bad := filepath.Join(filepath.Dir(second.Path), "bad.md")
	if err := os.WriteFile(bad, []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	overview, err := ListHandoffs("")

	all, invalid := overview.Active, overview.Invalid
	if err != nil || len(all) != 3 || len(invalid) != 1 || invalid[0].Path != bad {
		t.Fatalf("%+v %+v %v", all, invalid, err)
	}
	for _, task := range all {
		if task.Project == h.Project {
			if !slices.Equal(task.Warnings, []string{"branch_mismatch"}) || task.CurrentBranch != "next" {
				t.Fatal(task)
			}
		} else if len(task.Warnings) != 0 || task.CurrentBranch != "" {
			t.Fatal(task)
		}
	}
	if _, err := UpdateListedHandoff(other+string(filepath.Separator), HandoffRequest{Action: "complete", ID: "task", Version: second.Version}); err == nil {
		t.Fatal("accepted alias")
	}
	if err := os.Rename(other, filepath.Join(t.TempDir(), "moved")); err != nil {
		t.Fatal(err)
	}
	done, err := UpdateListedHandoff(second.Project, HandoffRequest{Action: "complete", ID: "task", Version: second.Version})
	if err != nil || !done.ProjectMissing || len(done.Warnings) != 0 || done.Status != "completed" {
		t.Fatalf("%+v %v", done, err)
	}
	for _, dir := range []string{"", project} {
		got, err := ReadHandoff(dir, "task")
		if err != nil || got.Status != "pending" {
			t.Fatalf("%+v %v", got, err)
		}
	}
}

func TestHandoffDeletion(t *testing.T) {
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	project := t.TempDir()
	create := HandoffRequest{Action: "create", ID: "shared", Content: "review"}
	update := func(req HandoffRequest) Handoff {
		t.Helper()
		h, err := UpdateHandoff(project, req)
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	pending := update(create)
	remove := HandoffRequest{Action: "delete", ID: pending.ID, Version: pending.Version}
	if _, err := UpdateHandoff(project, remove); !errors.Is(err, ErrHandoffActive) {
		t.Fatal(err)
	}
	claimed := update(HandoffRequest{Action: "claim", ID: pending.ID, Version: pending.Version, Owner: "dev"})
	remove.Version = claimed.Version
	if _, err := UpdateHandoff(project, remove); !errors.Is(err, ErrHandoffActive) {
		t.Fatal(err)
	}
	finish := HandoffRequest{Action: "complete", ID: pending.ID, Version: claimed.Version}
	done := update(finish)
	if _, err := UpdateHandoff(project, remove); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	remove.Version = done.Version
	preview, err := PreviewHandoff(project, remove)
	if err != nil || !reflect.DeepEqual(done, preview) {
		t.Fatalf("%+v %v", preview, err)
	}
	blocked := filepath.Join(config.StateDir(), "extras")
	if err := os.WriteFile(blocked, []byte("not a directory"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := UpdateHandoff(project, remove); err == nil {
		t.Fatal("deleted without backup")
	}
	if got, err := ReadHandoff(project, done.ID); err != nil || got.Version != done.Version {
		t.Fatalf("%+v %v", got, err)
	}
	if err := os.Remove(blocked); err != nil {
		t.Fatal(err)
	}
	deleted := update(remove)
	if _, err := os.Stat(done.Path); !os.IsNotExist(err) || deleted.BackupID == "" {
		t.Fatalf("%+v %v", deleted, err)
	}
	if _, err := syncpkg.RestoreFileBackup(done.Path, deleted.BackupID, false); err != nil {
		t.Fatal(err)
	}
	restored, err := ReadHandoff(project, done.ID)
	if err != nil || restored.Status != "completed" || restored.Version != done.Version {
		t.Fatalf("%+v %v", restored, err)
	}
	if info, err := os.Stat(done.Path); err != nil || runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0 {
		t.Fatalf("restored permissions %v %v", info, err)
	}
	if got := update(remove); got.BackupID != deleted.BackupID {
		t.Fatal("deduplicated backup ID lost")
	}
	replacement := update(create)
	if _, err := UpdateHandoff(project, HandoffRequest{Action: "claim", ID: pending.ID, Version: pending.Version, Owner: "dev"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("stale claim after ID reuse: %v", err)
	}
	claimed = update(HandoffRequest{Action: "claim", ID: pending.ID, Version: replacement.Version, Owner: "dev"})
	finish.Version = claimed.Version
	update(finish)
	if _, err := UpdateHandoff(project, remove); !errors.Is(err, ErrConflict) {
		t.Fatalf("old delete applied after ID reuse: %v", err)
	}
}
