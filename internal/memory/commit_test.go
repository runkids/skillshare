package memory

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/synctest"

	syncpkg "skillshare/internal/sync"
)

func TestCommitNoteRechecksPreparedDraft(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	for _, change := range []string{"edited", "deleted", "created"} {
		t.Run(change, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "note.md")
			version := ""
			if change != "created" {
				note, err := Write(root, "note.md", "reviewed", "")
				if err != nil {
					t.Fatal(err)
				}
				version = note.Version
				if err := syncpkg.BackupFile(path, syncpkg.BackupReasonEdit); err != nil {
					t.Fatal(err)
				}
			}
			draft := filepath.Join(root, ".memory-draft")
			if err := os.WriteFile(draft, []byte("my draft"), 0600); err != nil {
				t.Fatal(err)
			}
			if change == "deleted" {
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
			} else if err := os.WriteFile(path, []byte("external edit"), 0644); err != nil {
				t.Fatal(err)
			}
			if err := commitNote(root, "note.md", draft, version); !errors.Is(err, ErrConflict) {
				t.Fatalf("expected conflict before committing %s, got %v", change, err)
			}
			if change == "deleted" {
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Fatal("deleted note recreated")
				}
			} else if data, err := os.ReadFile(path); err != nil || string(data) != "external edit" {
				t.Fatalf("external edit lost: %q, %v", data, err)
			}
		})
	}
}

func TestRemoveNoteRechecksAfterBackup(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	root := t.TempDir()
	note, err := Write(root, "note.md", "reviewed", "")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "note.md")
	if err := syncpkg.BackupFile(path, syncpkg.BackupReasonDelete); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("external edit after backup"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := removeNote(root, note.Path, note.Version); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected conflict before removal, got %v", err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "external edit after backup" {
		t.Fatalf("external edit lost: %q, %v", data, err)
	}
}

func TestCommitNoteConcurrentCreates(t *testing.T) {
	checkConcurrentCommits(t, t.TempDir(), "")
}

func TestWriteConcurrentEdits(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	root := t.TempDir()
	note, err := Write(root, "note.md", strings.Repeat("a", MaxNoteBytes), "")
	if err != nil {
		t.Fatal(err)
	}
	checkConcurrentCommits(t, root, note.Version)
}

func checkConcurrentCommits(t *testing.T, root, version string) {
	t.Helper()
	drafts := []string{"first", "second"}
	if version == "" {
		for _, draft := range drafts {
			if err := os.WriteFile(filepath.Join(root, ".memory-"+draft), []byte(draft), 0644); err != nil {
				t.Fatal(err)
			}
		}
	}
	type result struct {
		draft string
		err   error
	}
	results := make(chan result, len(drafts))
	start := make(chan struct{})
	for _, draft := range drafts {
		go func() {
			<-start
			var err error
			if version == "" {
				err = commitNote(root, "note.md", filepath.Join(root, ".memory-"+draft), version)
			} else {
				_, err = Write(root, "note.md", draft, version)
			}
			results <- result{draft, err}
		}()
	}
	close(start)
	winner, conflicts := "", 0
	for range drafts {
		res := <-results
		if res.err == nil {
			winner = res.draft
		} else if errors.Is(res.err, ErrConflict) {
			conflicts++
		} else {
			t.Fatal(res.err)
		}
	}
	if winner == "" || conflicts != 1 {
		t.Fatalf("winner = %q, conflicts = %d", winner, conflicts)
	}
	data, err := os.ReadFile(filepath.Join(root, "note.md"))
	if err != nil || string(data) != winner {
		t.Fatalf("winner overwritten: %q, %v", data, err)
	}
}

func TestNoteMutationsTimeOutOnHeldLock(t *testing.T) {
	root := os.Getenv("SKILLSHARE_TEST_LOCKED_MEMORY")
	if root == "" {
		t.Setenv("XDG_STATE_HOME", t.TempDir())
		root = t.TempDir()
		if _, err := Write(root, "note.md", "original", ""); err != nil {
			t.Fatal(err)
		}
		lock, err := lockWrites()
		if err != nil {
			t.Fatal(err)
		}
		defer lock.Close()

		cmd := exec.Command(os.Args[0], "-test.run=^TestNoteMutationsTimeOutOnHeldLock$")
		cmd.Env = append(os.Environ(), "SKILLSHARE_TEST_LOCKED_MEMORY="+root)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("child mutations: %v\n%s", err, out)
		}
		return
	}

	note, err := Read(root, "note.md")
	if err != nil {
		t.Fatal(err)
	}
	synctest.Test(t, func(t *testing.T) {
		_, writeErr := Write(root, note.Path, "edited", note.Version)
		_, deleteErr := Delete(root, note.Path, note.Version)
		_, moveErr := Move(root, note.Path, "moved.md", note.Version)
		// Even with no index, linking must take the lock before reading the target.
		_, linkErr := LinkFromIndex(root, note.Path, "stale", "")
		for op, err := range map[string]error{"write": writeErr, "delete": deleteErr, "move": moveErr, "link": linkErr} {
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("%s: expected lock timeout, got %v", op, err)
			}
		}
	})
}

func TestWriteLockUsesLocalWindowsState(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows default state location")
	}
	local := t.TempDir()
	t.Setenv("XDG_STATE_HOME", "")
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("LOCALAPPDATA", local)
	lock, err := lockWrites()
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	if _, err := os.Stat(filepath.Join(local, "skillshare", "state", "memory-write.lock")); err != nil {
		t.Fatal(err)
	}
}

func TestWriteConcurrentRemoval(t *testing.T) {
	for _, op := range []string{"delete", "move"} {
		t.Run(op, func(t *testing.T) {
			t.Setenv("XDG_STATE_HOME", t.TempDir())
			root := t.TempDir()
			note, err := Write(root, "note.md", "original", "")
			if err != nil {
				t.Fatal(err)
			}
			start := make(chan struct{})
			saved := make(chan error, 1)
			go func() {
				<-start
				_, err := Write(root, note.Path, "edited", note.Version)
				saved <- err
			}()
			close(start)
			if op == "move" {
				_, err = Move(root, note.Path, "moved.md", note.Version)
			} else {
				_, err = Delete(root, note.Path, note.Version)
			}
			saveErr := <-saved
			switch {
			case saveErr == nil && errors.Is(err, ErrConflict):
				got, err := Read(root, note.Path)
				if err != nil || got.Content != "edited" {
					t.Fatalf("saved edit lost: %q, %v", got.Content, err)
				}
			case err == nil && errors.Is(saveErr, ErrConflict):
				if _, err := Read(root, note.Path); !os.IsNotExist(err) {
					t.Fatalf("expected missing source, got %v", err)
				}
			default:
				t.Fatalf("write = %v, %s = %v", saveErr, op, err)
			}
			if op == "delete" {
				return
			}
			moved, readErr := Read(root, "moved.md")
			if saveErr == nil && !os.IsNotExist(readErr) {
				t.Fatalf("expected missing destination, got %v", readErr)
			}
			if err == nil && (readErr != nil || moved.Content != note.Content) {
				t.Fatalf("moved note = %q, %v", moved.Content, readErr)
			}
		})
	}
}
