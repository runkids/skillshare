package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"

	tea "github.com/charmbracelet/bubbletea"
	xansi "github.com/charmbracelet/x/ansi"
)

// keepPathsUnfolded stops shortenPath from folding the /tmp fixtures to ~,
// which it would where HOME is /tmp (as in the docker sandbox).
func keepPathsUnfolded(t *testing.T) {
	t.Helper()
	old := cachedHome
	cachedHome = "/nonexistent-home"
	t.Cleanup(func() { cachedHome = old })
}

func TestConfirmTargetLabel_SingleFileShowsFile(t *testing.T) {
	keepPathsUnfolded(t)
	entry := extrasListEntry{
		Name: "pi-prompt",
		File: "system.md",
		Targets: []extrasTargetInfo{
			{Path: "/tmp/pi/agent", As: "APPEND_SYSTEM.md"},
			{Path: "/tmp/notes"},
		},
	}
	tests := []struct {
		target string
		want   string
	}{
		{"", "all targets"},
		{"/tmp/pi/agent", "/tmp/pi/agent/APPEND_SYSTEM.md"},
		{"/tmp/notes", "/tmp/notes/system.md"},
	}
	for _, tt := range tests {
		m := extrasListTUIModel{confirmTarget: tt.target}
		want := tt.want
		if tt.target != "" {
			want = filepath.FromSlash(want)
		}
		if got := m.confirmTargetLabel(entry); got != want {
			t.Errorf("confirmTarget %q: got %q, want %q", tt.target, got, tt.want)
		}
	}
}

func TestConfirmTargetLabel_FolderShowsDirectory(t *testing.T) {
	keepPathsUnfolded(t)
	entry := extrasListEntry{Name: "rules", Targets: []extrasTargetInfo{{Path: "/tmp/rules"}}}
	m := extrasListTUIModel{confirmTarget: "/tmp/rules"}
	if got := m.confirmTargetLabel(entry); got != "/tmp/rules" {
		t.Errorf("got %q, want /tmp/rules", got)
	}
}

func TestExtrasRemoveAsksOnTheKeyLine(t *testing.T) {
	m := newExtrasListTUIModel(nil, "global", nil, nil, "", "", nil)
	m.loading = false
	m.termWidth = 120
	m.allItems = []extrasListEntry{{Name: "rules", Targets: []extrasTargetInfo{{Path: "/tmp/rules"}}}}
	m.applyExtrasFilter()

	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("d")})
	got := xansi.Strip(next.(extrasListTUIModel).renderBottom())
	if !strings.Contains(got, "Remove extra rules?") || !strings.Contains(got, "run sync to clean up") {
		t.Fatalf("d should ask on the key line and say what removal does, got %q", got)
	}
}

// Reloading the list after an action keeps the extras a project declares.
func TestExtrasListReload_KeepsProjectExtras(t *testing.T) {
	home := t.TempDir()
	root := filepath.Join(home, "work", "app")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(home, "config.yaml")
	yaml := "source: " + filepath.Join(home, "source") + "\nextras_source: " + filepath.Join(home, "extras") +
		"\ntargets: {}\nprojects:\n  " + root + ":\n    extras:\n      - name: instructions\n        file: AGENTS.md\n"
	if err := os.WriteFile(cfgPath, []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SKILLSHARE_CONFIG", cfgPath)
	m := newExtrasListTUIModel(nil, "global", &config.Config{}, nil, home, cfgPath, func(e config.ExtraConfig) string { return e.Source })

	m.reloadExtras()

	if len(m.allItems) != 1 || m.allItems[0].Name != "app@instructions" {
		t.Fatalf("items after reload = %+v, want app@instructions", m.allItems)
	}
}
