package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSelectAgentCheckResults(t *testing.T) {
	dir := t.TempDir()
	for _, repo := range []string{"_team", "_other"} {
		path := filepath.Join(dir, repo)
		if err := exec.Command("git", "init", "-q", path).Run(); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(path, "editor.md"), []byte("# Editor"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	for _, groups := range [][]string{nil, {"_team"}} {
		trace := filepath.Join(t.TempDir(), "git.log")
		t.Setenv("GIT_TRACE", trace)
		results, err := selectAgentCheckResults(dir, []string{"_team/editor"}, groups)
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 1 || results[0].Name != "_team/editor" {
			t.Fatalf("unexpected selection: %+v", results)
		}
		log, err := os.ReadFile(trace)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Count(string(log), "git remote get-url origin"); got != 1 {
			t.Errorf("groups %v: got %d remote lookups, want 1", groups, got)
		}
	}
}
