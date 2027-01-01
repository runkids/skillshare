package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/oplog"
	"skillshare/internal/trash"
)

func TestTrashDelete_LogsOperation(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_DATA_HOME", root)
	t.Setenv("XDG_STATE_HOME", root)
	cfgPath := filepath.Join(root, "config.yaml")
	t.Setenv("SKILLSHARE_CONFIG", cfgPath)

	src := filepath.Join(root, "skills", "myskill")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "SKILL.md"), []byte("---\nname: myskill\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := trash.MoveToTrash(src, "myskill", trash.TrashDir()); err != nil {
		t.Fatal(err)
	}

	if err := trashDelete(modeGlobal, root, []string{"myskill"}, kindSkills); err != nil {
		t.Fatalf("trashDelete() error = %v", err)
	}

	entries, err := oplog.Read(config.ConfigPath(), oplog.OpsFile, 0)
	if err != nil {
		t.Fatalf("oplog.Read() error = %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("got %d log entries, want 1: %+v", len(entries), entries)
	}
	e := entries[0]
	if e.Command != "trash" || e.Status != "ok" {
		t.Errorf("entry cmd/status = %q/%q, want trash/ok", e.Command, e.Status)
	}
	if got := e.Args["action"]; got != "delete" {
		t.Errorf("args.action = %v, want delete", got)
	}
	if e.Args["kind"] != "skill" || !strings.Contains(formatLogDetail(e, false), "delete skill") {
		t.Errorf("missing skill kind: %+v", e)
	}
	if got := e.Args["name"]; got != "myskill" {
		t.Errorf("args.name = %v, want myskill", got)
	}
	if got := e.Args["items"]; got != float64(1) {
		t.Errorf("args.items = %v, want 1", got)
	}
}

func TestTrashDelete_MissingItemLogsError(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_DATA_HOME", root)
	t.Setenv("XDG_STATE_HOME", root)
	cfgPath := filepath.Join(root, "config.yaml")
	t.Setenv("SKILLSHARE_CONFIG", cfgPath)

	if err := trashDelete(modeGlobal, root, []string{"missing"}, kindSkills); err == nil {
		t.Fatal("trashDelete() succeeded for a missing item, want error")
	}

	entries, err := oplog.Read(config.ConfigPath(), oplog.OpsFile, 0)
	if err != nil {
		t.Fatalf("oplog.Read() error = %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("got %d log entries, want 1: %+v", len(entries), entries)
	}
	e := entries[0]
	if e.Command != "trash" || e.Status != "error" {
		t.Errorf("entry cmd/status = %q/%q, want trash/error", e.Command, e.Status)
	}
	if got := e.Args["action"]; got != "delete" {
		t.Errorf("args.action = %v, want delete", got)
	}
}

func TestTrashDelete_ProjectSameName(t *testing.T) {
	root := t.TempDir()
	for _, base := range []string{trash.ProjectTrashDir(root), trash.ProjectAgentTrashDir(root)} {
		if _, err := trash.MoveToTrash(t.TempDir(), "same", base); err != nil {
			t.Fatal(err)
		}
	}
	if err := trashDelete(modeProject, root, []string{"same"}, kindSkills); err != nil {
		t.Fatal(err)
	}
	if err := trashDelete(modeProject, root, []string{"same"}, kindAll); err != nil {
		t.Fatal(err)
	}
	entries, err := oplog.Read(config.ProjectConfigPath(root), oplog.OpsFile, 0)
	if err != nil || len(entries) != 2 {
		t.Fatalf("project log = %v, err = %v", entries, err)
	}
	for i, want := range []string{"agent", "skill"} {
		e := entries[i]
		if e.Args["kind"] != want || !strings.Contains(formatLogDetail(e, false), "delete "+want) {
			t.Errorf("want %s deletion, got %+v", want, e)
		}
	}
}
