package shared

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/config"
)

func manifestFixture(t *testing.T) (*config.Config, string) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(home, "config.yaml"))
	cfg := &config.Config{Source: filepath.Join(home, "repo")}
	if err := os.Mkdir(cfg.Source, 0755); err != nil {
		t.Fatal(err)
	}
	return cfg, filepath.Join(cfg.Source, filename)
}

func TestManifestFailClosed(t *testing.T) {
	cfg, path := manifestFixture(t)
	for _, body := range []string{"", "{}", `{"version":2}`, `{"version":1,"oops":true}`, `{"version":1} {}`, `{"version":1,"extras":null}`, `{"version":1,"settings":{"x":{"a":1,"\u0061":2}}}`} {
		if err := os.WriteFile(path, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
		if _, err := Reconcile(cfg, false); err == nil {
			t.Errorf("accepted %q", body)
		}
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(t.TempDir(), "outside"), path); err != nil {
		t.Skip(err)
	}
	if _, err := Reconcile(cfg, false); err == nil {
		t.Error("accepted dangling link")
	}
}

func TestManifestIsolatedStateAndConcurrentEdit(t *testing.T) {
	cfg, path := manifestFixture(t)
	if _, err := Reconcile(cfg, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(config.ProjectStateDir()); !os.IsNotExist(err) {
		t.Fatal("missing manifest wrote state")
	}
	if err := Update(cfg, func(m *Manifest, s *State) error {
		m.Settings = json.RawMessage(`{"setting":true}`)
		s.Off["extras/foo"] = true
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	m, s, err := Read(cfg)
	if err != nil || !s.Off["extras/foo"] || len(m.Settings) == 0 {
		t.Fatalf("missing local state or settings: %v", err)
	}
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(t.TempDir(), "config.yaml"))
	_, other, err := Read(cfg)
	if err != nil || other.Off["extras/foo"] {
		t.Fatalf("state leaked: %v", err)
	}
	incoming := `{"version":1,"settings":{"new":true}}`
	err = Update(cfg, func(m *Manifest, s *State) error {
		m.Settings = nil
		return os.WriteFile(path, []byte(incoming), 0644)
	})
	if err == nil {
		t.Fatal("stale edit allowed")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != incoming {
		t.Fatal("lost concurrent edit")
	}
}

func TestManifestReviewAndPreflight(t *testing.T) {
	cfg, path := manifestFixture(t)
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}
	initial, err := os.ReadFile(config.ConfigPath())
	if err != nil {
		t.Fatal(err)
	}
	write := func(rev string) {
		data := []byte(`{"version":1,"mcp":{"demo":{"command":"` + rev + `","targets":[]}}}`)
		if err := os.WriteFile(path, data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("one")
	reviewed := false
	if _, err := Change(cfg, "review", "mcp", "demo", func(json.RawMessage) (bool, error) {
		reviewed = true
		write("two")
		return true, nil
	}); !reviewed || err == nil || err.Error() != "definition changed, review it again" {
		t.Fatalf("reviewed=%t, expected revision mismatch, got %v", reviewed, err)
	}
	if _, err := Reconcile(cfg, false); err != nil {
		t.Fatal(err)
	}
	if cfg.MCP != nil {
		t.Fatal("imported unreviewed server")
	}
	if ok, err := Change(cfg, "review", "mcp", "demo", func(json.RawMessage) (bool, error) { return true, nil }); err != nil || !ok {
		t.Fatalf("approve: %v", err)
	}
	conflict := errors.New("conflict")
	if _, _, err := ReconcileSync(cfg, false, func(data []byte) error {
		if !bytes.Contains(data, []byte("two")) {
			t.Fatal("preflight saw stale config")
		}
		return conflict
	}); !errors.Is(err, conflict) {
		t.Fatalf("expected preflight conflict, got %v", err)
	}
	if _, err := Reconcile(cfg, true); err != nil {
		t.Fatal(err)
	}
	if cfg.MCP == nil {
		t.Fatal("preview omitted approved server")
	}
	if got, err := os.ReadFile(config.ConfigPath()); err != nil || !bytes.Equal(initial, got) {
		t.Fatal("blocked sync or preview saved config")
	}
	cfg, err = config.LoadReadOnly()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Reconcile(cfg, false); err != nil {
		t.Fatal(err)
	}
	write("three")
	if ok, err := Change(cfg, "review", "mcp", "demo", func(json.RawMessage) (bool, error) { return false, nil }); ok || err != nil {
		t.Fatalf("decline: %v", err)
	}
	if _, err := Reconcile(cfg, false); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(config.ConfigPath()); err != nil || !bytes.Contains(got, []byte("two")) || bytes.Contains(got, []byte("three")) {
		t.Fatal("decline replaced approved revision")
	}
}
