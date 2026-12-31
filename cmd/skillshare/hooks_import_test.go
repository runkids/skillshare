package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/hooks"
)

func TestHooksImportFilePreservesAdoptWithoutAdoptSource(t *testing.T) {
	dir := t.TempDir()
	home := filepath.Join(dir, "home")
	configPath := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(configPath, []byte("targets: {}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	settingsPath := filepath.Join(home, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0755); err != nil {
		t.Fatal(err)
	}
	settings := `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"echo stop"}]}]}}`
	if err := os.WriteFile(settingsPath, []byte(settings), 0644); err != nil {
		t.Fatal(err)
	}

	service := &hooks.Service{
		ConfigPath: configPath,
		Home:       home,
		StateDir:   filepath.Join(dir, "state"),
	}
	if err := runHooksImport(service, hooksOptions{
		from: "claude",
		file: settingsPath,
		name: "stop",
		json: true,
	}); err != nil {
		t.Fatalf("runHooksImport --file: %v", err)
	}

	plan, err := service.Preview()
	if err != nil {
		t.Fatalf("Preview after hooks import --file: %v", err)
	}
	if plan.Blocked || len(plan.Changes) != 1 || plan.Changes[0].Action != "adopt" {
		t.Fatalf("expected unblocked adopt after hooks import --file, got blocked=%t changes=%+v", plan.Blocked, plan.Changes)
	}

	// For a code file supplied via --file, AdoptSource is not set so an unrelated native file is not retired.
	codeSnippet := filepath.Join(dir, "snippet.ts")
	if err := os.WriteFile(codeSnippet, []byte("export default function () {}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := runHooksImport(service, hooksOptions{
		from: "pi",
		file: codeSnippet,
		name: "snippet",
		json: true,
	}); err != nil {
		t.Fatalf("runHooksImport pi --file: %v", err)
	}
}

func TestHooksImportReplaceUnblocksSubsequentSync(t *testing.T) {
	t.Run("replace from file", func(t *testing.T) {
		testHooksImportReplace(t, "", false)
	})
	for name, edited := range map[string]string{
		"edit second":  `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"echo A"}]},{"hooks":[{"type":"command","command":"echo v2"}]}]}}`,
		"remove first": `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"echo v1"}]}]}}`,
		"insert first": `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"echo new"}]},{"hooks":[{"type":"command","command":"echo A"}]},{"hooks":[{"type":"command","command":"echo v1"}]}]}}`,
	} {
		t.Run(name, func(t *testing.T) {
			testHooksImportReplace(t, edited, name != "insert first")
		})
	}
}

func testHooksImportReplace(t *testing.T, edited string, wantConflict bool) {
	t.Helper()
	dir := t.TempDir()
	home := filepath.Join(dir, "home")
	configPath := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(configPath, []byte("targets: {}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	settingsPath := filepath.Join(home, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settingsPath, []byte(`{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"echo A"}]},{"hooks":[{"type":"command","command":"echo v1"}]}]}}`), 0644); err != nil {
		t.Fatal(err)
	}

	service := &hooks.Service{
		ConfigPath: configPath,
		Home:       home,
		StateDir:   filepath.Join(dir, "state"),
	}
	// Initial import + sync so claude-stop is managed by Skillshare.
	if err := runHooksImport(service, hooksOptions{
		from: "claude",
		name: "claude-stop",
		sync: true,
		json: true,
	}); err != nil {
		t.Fatalf("initial runHooksImport: %v", err)
	}

	if edited == "" {
		file := filepath.Join(dir, "only-second.json")
		if err := os.WriteFile(file, []byte(`{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"echo v1"}]}]}}`), 0644); err != nil {
			t.Fatal(err)
		}
		if err := runHooksImport(service, hooksOptions{from: "claude", name: "claude-stop", file: file, replace: true, sync: true, json: true}); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(settingsPath)
		if err != nil || strings.Contains(string(got), "echo A") || strings.Count(string(got), "echo v1") != 1 {
			t.Fatalf("file replacement left unexpected hooks: %s, err=%v", got, err)
		}
		return
	}

	// Edit ~/.claude/settings.json outside Skillshare.
	if err := os.WriteFile(settingsPath, []byte(edited), 0644); err != nil {
		t.Fatal(err)
	}
	if p, err := service.Preview(); err != nil || p.Blocked != wantConflict {
		t.Fatalf("after external edit, want blocked=%v, got blocked=%v err=%v", wantConflict, p != nil && p.Blocked, err)
	}

	// Run `hooks import claude-stop --from claude --replace` (without --sync).
	if err := runHooksImport(service, hooksOptions{
		from:    "claude",
		name:    "claude-stop",
		replace: true,
		json:    true,
	}); err != nil {
		t.Fatalf("runHooksImport --replace: %v", err)
	}

	// Subsequent plain sync must adopt in place without conflict.
	plan, err := service.Preview()
	if err != nil {
		t.Fatalf("Preview after import --replace: %v", err)
	}
	if plan.Blocked || len(plan.Changes) != 1 || plan.Changes[0].Action != "adopt" {
		t.Fatalf("expected unblocked adopt after import --replace, got blocked=%t changes=%+v", plan.Blocked, plan.Changes)
	}
	res, err := service.Mutate(hooks.Mutation{}, plan.Revision, true)
	if err != nil {
		t.Fatalf("sync after import --replace: %v", err)
	}
	if len(res.Applied) != 0 {
		t.Fatalf("expected zero file rewrites during adoption, got applied=%v", res.Applied)
	}
}
