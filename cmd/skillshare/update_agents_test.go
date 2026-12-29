package main

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"skillshare/internal/check"
	"skillshare/internal/testutil"
	"skillshare/internal/ui"
)

func TestAgentUpdateNoChangesSummary(t *testing.T) {
	tests := []struct {
		name          string
		noun          string
		modifiedCount int
		dirtyCount    int
		unknownCount  int
		wantMark      string
		wantMsg       string
	}{
		{
			name:          "no modified agents reports up to date",
			noun:          "agents",
			modifiedCount: 0,
			wantMark:      ui.MarkOK,
			wantMsg:       "All agents are up to date",
		},
		{
			name:          "one skipped modified agent warns",
			noun:          "agents",
			modifiedCount: 1,
			wantMark:      ui.MarkWarn,
			wantMsg:       "No agents updated (1 agent skipped due to local changes)",
		},
		{
			name:          "multiple skipped project agents warn",
			noun:          "project agents",
			modifiedCount: 2,
			wantMark:      ui.MarkWarn,
			wantMsg:       "No project agents updated (2 agents skipped due to local changes)",
		},
		{
			name:       "one dirty tracked repo warns",
			noun:       "agents",
			dirtyCount: 1,
			wantMark:   ui.MarkWarn,
			wantMsg:    "No agents updated (1 tracked repo skipped due to uncommitted changes)",
		},
		{
			name:          "modified agents and dirty tracked repos both appear",
			noun:          "agents",
			modifiedCount: 1,
			dirtyCount:    2,
			wantMark:      ui.MarkWarn,
			wantMsg:       "No agents updated (1 agent skipped due to local changes, 2 tracked repos skipped due to uncommitted changes)",
		},
		{
			name:         "one agent of unknown version warns",
			noun:         "project agents",
			unknownCount: 1,
			wantMark:     ui.MarkWarn,
			wantMsg:      "No project agents updated (1 agent of unknown version skipped)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotMark, gotMsg := agentUpdateNoChangesSummary(tt.noun, tt.modifiedCount, tt.dirtyCount, tt.unknownCount)
			if gotMark != tt.wantMark {
				t.Errorf("mark = %q, want %q", gotMark, tt.wantMark)
			}
			if gotMsg != tt.wantMsg {
				t.Errorf("msg = %q, want %q", gotMsg, tt.wantMsg)
			}
		})
	}
}

func TestRunAgentUpdates_DirtyTrackedRepo(t *testing.T) {
	runGit := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test",
			"GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test",
			"GIT_COMMITTER_EMAIL=test@example.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %s in %s failed: %v\n%s", strings.Join(args, " "), dir, err, out)
		}
	}

	tmp := t.TempDir()
	remoteDir := filepath.Join(tmp, "remote.git")
	seedDir := filepath.Join(tmp, "seed")
	agentsDir := filepath.Join(tmp, "agents")
	trackedDir := filepath.Join(agentsDir, "_team")
	if err := os.MkdirAll(agentsDir, 0o755); err != nil {
		t.Fatal(err)
	}

	runGit(tmp, "init", "--bare", remoteDir)
	runGit(tmp, "clone", remoteDir, seedDir)
	if err := os.WriteFile(filepath.Join(seedDir, "alpha.md"), []byte("# alpha\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(seedDir, "beta.md"), []byte("# beta\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(seedDir, "add", ".")
	runGit(seedDir, "commit", "-m", "initial agents")
	runGit(seedDir, "push", "origin", "HEAD")

	runGit(agentsDir, "clone", remoteDir, trackedDir)

	// Advance beta.md upstream while editing alpha.md locally without committing.
	if err := os.WriteFile(filepath.Join(seedDir, "beta.md"), []byte("# beta v2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(seedDir, "add", "beta.md")
	runGit(seedDir, "commit", "-m", "update beta")
	runGit(seedDir, "push", "origin", "HEAD")

	editedContent := "# alpha local edit\n"
	if err := os.WriteFile(filepath.Join(trackedDir, "alpha.md"), []byte(editedContent), 0o644); err != nil {
		t.Fatal(err)
	}

	results := check.CheckAgents(agentsDir, nil)
	if len(results) != 2 {
		t.Fatalf("expected 2 discovered agents, got %d: %+v", len(results), results)
	}
	for _, r := range results {
		if r.Status != "dirty" {
			t.Fatalf("expected dirty status for %s, got %q (%s)", r.Name, r.Status, r.Message)
		}
	}

	origStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	var buf bytes.Buffer
	done := make(chan struct{})
	go func() {
		_, _ = io.Copy(&buf, r)
		close(done)
	}()

	runErr := runAgentUpdates(agentUpdateScope{
		agentsDir:  agentsDir,
		configPath: filepath.Join(tmp, "config.yaml"),
		noun:       "agents",
	}, results, &updateAgentArgs{all: true}, time.Now(), nil)

	_ = w.Close()
	os.Stdout = origStdout
	<-done
	_ = r.Close()

	if runErr != nil {
		t.Fatalf("runAgentUpdates returned unexpected error: %v", runErr)
	}

	output := buf.String()
	if strings.Contains(output, "All agents are up to date") {
		t.Errorf("unexpected up-to-date summary in output:\n%s", output)
	}
	if !strings.Contains(output, "_team") {
		t.Errorf("expected skipped repository name _team in output:\n%s", output)
	}
	if !strings.Contains(output, "tracked repo has uncommitted changes") {
		t.Errorf("expected dirty reason in output:\n%s", output)
	}
	if !strings.Contains(output, "No agents updated (1 tracked repo skipped due to uncommitted changes)") {
		t.Errorf("expected warning summary in output:\n%s", output)
	}
	if got := strings.Count(output, "tracked repo has uncommitted changes"); got != 1 {
		t.Errorf("expected skipped repo _team to be listed once, got %d times:\n%s", got, output)
	}

	gotAlpha, err := os.ReadFile(filepath.Join(trackedDir, "alpha.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(gotAlpha) != editedContent {
		t.Errorf("local uncommitted edit changed: got %q, want %q", string(gotAlpha), editedContent)
	}
}

func TestSelectAgentCheckResults(t *testing.T) {
	dir := t.TempDir()
	for _, repo := range []string{"_team", "_other"} {
		path := filepath.Join(dir, repo)
		writeAgentFile(t, path, "editor.MD")
		testutil.RunGit(t, path, "init", "-q")
	}

	for _, groups := range [][]string{nil, {"_team"}} {
		trace := filepath.Join(t.TempDir(), "git.log")
		t.Setenv("GIT_TRACE", trace)
		results, err := selectAgentCheckResults(dir, nil, []string{"_team/editor"}, groups)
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
