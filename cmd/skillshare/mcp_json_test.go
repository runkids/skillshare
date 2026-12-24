package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"skillshare/internal/mcp"
)

func captureCmdStdout(t *testing.T, fn func() error) (string, error) {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	done := make(chan string, 1)
	go func() {
		var buf bytes.Buffer
		_, _ = io.Copy(&buf, r)
		done <- buf.String()
	}()
	cmdErr := fn()
	_ = w.Close()
	os.Stdout = old
	out := <-done
	_ = r.Close()
	return out, cmdErr
}

func TestCLI_SyncMCP_JSONConflictOutputsValidJSON(t *testing.T) {
	setupReplaceEntry(t, "docs")

	for _, tc := range []struct {
		name string
		run  func() error
		plan bool
	}{
		{
			name: "sync mcp --dry-run --json",
			run:  func() error { return cmdSyncMCP([]string{"-g", "--dry-run", "--json"}) },
			plan: true,
		},
		{
			name: "sync mcp --json",
			run:  func() error { return cmdSyncMCP([]string{"-g", "--json"}) },
		},
		{
			name: "sync --json mcp",
			run:  func() error { return cmdSync([]string{"-g", "--json", "mcp"}) },
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := captureCmdStdout(t, tc.run)
			if err == nil {
				t.Fatal("expected conflict error")
			}
			var silent *jsonSilentError
			if !errors.As(err, &silent) {
				t.Fatalf("expected *jsonSilentError so main exits without plain-text noise, got %T (%v)", err, err)
			}
			if tc.plan {
				var p mcp.Plan
				if jerr := json.Unmarshal([]byte(out), &p); jerr != nil {
					t.Fatalf("stdout is not valid JSON: %v\nstdout:\n%s", jerr, out)
				}
				if !p.Blocked {
					t.Fatalf("expected blocked plan in JSON output:\n%s", out)
				}
			} else {
				var res mcp.Result
				if jerr := json.Unmarshal([]byte(out), &res); jerr != nil {
					t.Fatalf("stdout is not valid JSON: %v\nstdout:\n%s", jerr, out)
				}
				if res.Plan == nil || !res.Plan.Blocked {
					t.Fatalf("expected blocked result plan in JSON output:\n%s", out)
				}
			}
		})
	}
}

func TestCLI_SyncMCP_JSONEarlyErrorOutputsValidJSON(t *testing.T) {
	setupReplaceEntry(t, "docs")

	out, err := captureCmdStdout(t, func() error {
		return cmdSyncMCP([]string{"-g", "--json", "--replace-entry", "bad"})
	})
	if err == nil {
		t.Fatal("expected error for invalid --replace-entry")
	}
	var silent *jsonSilentError
	if !errors.As(err, &silent) {
		t.Fatalf("expected *jsonSilentError, got %T (%v)", err, err)
	}
	var payload map[string]string
	if jerr := json.Unmarshal([]byte(out), &payload); jerr != nil {
		t.Fatalf("stdout is not valid JSON: %v\nstdout:\n%s", jerr, out)
	}
	if payload["error"] == "" {
		t.Fatalf("expected non-empty error field in JSON payload:\n%s", out)
	}
}

func TestCLI_MCPMutation_JSONConflictOutputsValidJSON(t *testing.T) {
	setupReplaceEntry(t, "extra")

	out, err := captureCmdStdout(t, func() error {
		return cmdMCP([]string{"add", "extra", "-g", "--target", "antigravity", "--dry-run", "--json", "--", "uvx", "extra"})
	})
	if err == nil {
		t.Fatal("expected conflict error")
	}
	var silent *jsonSilentError
	if !errors.As(err, &silent) {
		t.Fatalf("expected *jsonSilentError, got %T (%v)", err, err)
	}
	var p mcp.Plan
	if jerr := json.Unmarshal([]byte(out), &p); jerr != nil {
		t.Fatalf("stdout is not valid JSON: %v\nstdout:\n%s", jerr, out)
	}
	if !p.Blocked {
		t.Fatalf("expected blocked plan in JSON output:\n%s", out)
	}
}

func TestCLI_MCPRestore_JSONConflictOutputsSingleValidJSON(t *testing.T) {
	agyPath := setupReplaceEntry(t)

	syncOut, err := captureCmdStdout(t, func() error {
		return cmdSyncMCP([]string{"-g", "--json"})
	})
	if err != nil {
		t.Fatalf("initial sync mcp --json failed: %v\nstdout:\n%s", err, syncOut)
	}
	var synced mcp.Result
	if err := json.Unmarshal([]byte(syncOut), &synced); err != nil {
		t.Fatalf("initial sync stdout is not valid JSON: %v\nstdout:\n%s", err, syncOut)
	}
	if len(synced.BackupIDs) != 1 {
		t.Fatalf("expected 1 backup ID, got %v", synced.BackupIDs)
	}
	backupID := synced.BackupIDs[0]

	if err := os.WriteFile(agyPath, []byte(`{"mcpServers":{"aws-mcp":{"command":"uvx","args":["edited-by-hand"]},"docs":{"command":"uvx","args":["docs==2.0.0"]}}}`), 0644); err != nil {
		t.Fatal(err)
	}

	for _, args := range [][]string{
		{"restore", backupID, "-g", "--dry-run", "--json"},
		{"restore", backupID, "-g", "--json"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			out, err := captureCmdStdout(t, func() error {
				return cmdMCP(args)
			})
			if err == nil {
				t.Fatal("expected restore conflict error")
			}
			var silent *jsonSilentError
			if !errors.As(err, &silent) {
				t.Fatalf("expected *jsonSilentError, got %T (%v)", err, err)
			}
			var p mcp.Plan
			if jerr := json.Unmarshal([]byte(out), &p); jerr != nil {
				t.Fatalf("stdout is not a single valid JSON document: %v\nstdout:\n%s", jerr, out)
			}
			if !p.Blocked {
				t.Fatalf("expected blocked restore plan:\n%s", out)
			}
		})
	}
}

func TestCLI_SyncMCP_JSONWriteFailurePreservesErrorInJSON(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("directory chmod read-only check requires non-root POSIX")
	}
	agyPath := setupReplaceEntry(t)
	agyDir := filepath.Dir(agyPath)
	if err := os.Chmod(agyDir, 0555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(agyDir, 0755) })

	out, err := captureCmdStdout(t, func() error {
		return cmdSyncMCP([]string{"-g", "--json"})
	})
	if err == nil {
		t.Fatal("expected write error on read-only target directory")
	}
	var silent *jsonSilentError
	if !errors.As(err, &silent) {
		t.Fatalf("expected *jsonSilentError, got %T (%v)", err, err)
	}
	var payload struct {
		Plan  *mcp.Plan `json:"plan"`
		Error string    `json:"error"`
	}
	if jerr := json.Unmarshal([]byte(out), &payload); jerr != nil {
		t.Fatalf("stdout is not valid JSON: %v\nstdout:\n%s", jerr, out)
	}
	if payload.Plan == nil || payload.Plan.Blocked {
		t.Fatalf("expected unblocked plan before write failure, got %+v", payload.Plan)
	}
	if !strings.Contains(payload.Error, "MCP write failed") {
		t.Fatalf("expected write diagnostic in JSON error field, got %q\nstdout:\n%s", payload.Error, out)
	}
}
