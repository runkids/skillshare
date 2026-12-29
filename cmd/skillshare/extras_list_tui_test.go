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

// d on an extra a project declares asks like any other and says the files go
// out of the project folder.
func TestExtrasRemove_ProjectExtraAsksAboutTheFolder(t *testing.T) {
	m := newExtrasListTUIModel(nil, "global", nil, nil, "", "", nil)
	m.loading = false
	m.termWidth = 80
	m.allItems = []extrasListEntry{{Name: "app@instructions", Project: "app", File: "AGENTS.md", Targets: []extrasTargetInfo{{Path: "/tmp/app"}}}}
	m.applyExtrasFilter()

	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("d")})
	got := xansi.Strip(next.(extrasListTUIModel).renderBottom())

	if !strings.Contains(got, "Remove extra app@instructions?") || !strings.Contains(got, "out of the project folder") {
		t.Fatalf("d on a project extra = %q, want the project-folder wording", got)
	}
}

// Removing a project extra from the list takes its delivered file out too.
func TestExtrasDoRemove_ProjectExtraClearsItsFiles(t *testing.T) {
	home := t.TempDir()
	root := filepath.Join(home, "work", "app")
	extras := filepath.Join(home, "extras")
	source := filepath.Join(extras, "projects", "app", "AGENTS.md")
	for _, dir := range []string{root, filepath.Dir(source), filepath.Join(home, "source")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(source, []byte("# App"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "AGENTS.md")
	if err := os.Symlink(source, link); err != nil {
		t.Skipf("links unavailable: %v", err)
	}
	cfgPath := filepath.Join(home, "config.yaml")
	yaml := "source: " + filepath.Join(home, "source") + "\nextras_source: " + extras +
		"\ntargets: {}\nprojects:\n  " + root + ":\n    extras:\n      - name: instructions\n        file: AGENTS.md\n"
	if err := os.WriteFile(cfgPath, []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SKILLSHARE_CONFIG", cfgPath)
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	m := newExtrasListTUIModel(nil, "global", &config.Config{}, nil, home, cfgPath, nil)

	if _, err := m.doRemove("app@instructions"); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Lstat(link); !os.IsNotExist(err) {
		t.Fatalf("link still in the project (err %v)", err)
	}
	if data, _ := os.ReadFile(cfgPath); strings.Contains(string(data), "instructions") {
		t.Fatalf("extra still declared:\n%s", data)
	}
}

// Setting a mode from the list saves a project extra's target in its project,
// found by the absolute path the list shows.
func TestExtrasListTUI_CollectFlattenAmbiguous(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	writeTestFile(t, src, "a/guide.md", "one")
	writeTestFile(t, src, "writing/guide.md", "original")
	writeTestFile(t, dst, "guide.md", "revision")
	m := extrasListTUIModel{
		projCfg:    &config.ProjectConfig{Extras: []config.ExtraConfig{{Name: "docs", Targets: []config.ExtraTargetConfig{{Path: dst, Mode: "copy", Flatten: true}}}}},
		sourceFunc: func(config.ExtraConfig) string { return src },
	}
	if _, err := m.doCollect("docs", dst); err == nil || !strings.HasPrefix(err.Error(), "skipped guide.md: name conflicts with source") {
		t.Fatalf("expected ambiguous guide.md error, got %v", err)
	}

	writeTestFile(t, dst, "new.md", "new")
	missing := filepath.Join(t.TempDir(), "missing")
	extra := &m.projCfg.Extras[0]
	extra.Targets = append(extra.Targets, config.ExtraTargetConfig{Path: missing, Mode: "copy"})
	_, err := m.doCollect("docs", "")
	for _, want := range []string{"collected 1 file(s)", "skipped guide.md", "from " + dst, "from " + missing} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("expected collect error containing %q, got %v", want, err)
		}
	}
}

func TestExtrasDoSetMode_ProjectExtra(t *testing.T) {
	home := t.TempDir()
	root := filepath.Join(home, "work", "app")
	for _, dir := range []string{root, filepath.Join(home, "source")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	cfgPath := filepath.Join(home, "config.yaml")
	yaml := "source: " + filepath.Join(home, "source") + "\nextras_source: " + filepath.Join(home, "extras") +
		"\ntargets: {}\nprojects:\n  " + root + ":\n    extras:\n      - name: instructions\n        file: AGENTS.md\n"
	if err := os.WriteFile(cfgPath, []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SKILLSHARE_CONFIG", cfgPath)
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	m := newExtrasListTUIModel(nil, "global", &config.Config{}, nil, home, cfgPath, nil)

	if _, err := m.doSetMode("app@instructions", root, "copy"); err != nil {
		t.Fatal(err)
	}

	if data, _ := os.ReadFile(cfgPath); !strings.Contains(string(data), "mode: copy") {
		t.Fatalf("mode not saved:\n%s", data)
	}
}

func TestExtrasDoSync_BackupWarning(t *testing.T) {
	for _, scenario := range []string{"success", "later failure"} {
		t.Run(scenario, func(t *testing.T) {
			src, dir := t.TempDir(), t.TempDir()
			t.Setenv("XDG_STATE_HOME", t.TempDir())
			extra := config.ExtraConfig{Name: "rules", File: "AGENTS.md", Targets: []config.ExtraTargetConfig{{Path: dir, Mode: "append"}}}
			if err := os.WriteFile(filepath.Join(src, extra.File), []byte("rule"), 0644); err != nil {
				t.Fatal(err)
			}
			m := extrasListTUIModel{cfg: &config.Config{Extras: []config.ExtraConfig{extra}}, sourceFunc: func(config.ExtraConfig) string { return src }}
			if _, err := m.doSync(extra.Name, ""); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, extra.File)
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			edited := []byte(strings.Replace(string(data), "\nrule\n", "\nedit\n", 1))
			if err := os.WriteFile(path, edited, 0644); err != nil {
				t.Fatal(err)
			}
			extra.Targets[0].Mode = "import"
			if _, err := m.doSync(extra.Name, ""); err == nil || !strings.Contains(err.Error(), "edited by hand") {
				t.Fatalf("switch to import should protect the edit: %v", err)
			}
			if got, err := os.ReadFile(path); err != nil || string(got) != string(edited) {
				t.Fatalf("refused import changed the file: %q, %v", got, err)
			}
			// Whole-file replacement still backs up the edited block and reports it.
			extra.Targets[0].Mode = "copy"
			var failingDir string
			if scenario == "later failure" {
				failingDir = t.TempDir()
				if err := os.Mkdir(filepath.Join(failingDir, extra.File), 0755); err != nil {
					t.Fatal(err)
				}
				m.cfg.Extras[0].Targets = append(extra.Targets, config.ExtraTargetConfig{Path: failingDir, Mode: "import"})
			}
			msg, err := m.doSync(extra.Name, "")
			if scenario == "later failure" {
				if err == nil || !strings.Contains(err.Error(), "backed up "+path) || !strings.Contains(err.Error(), failingDir) || strings.Contains(err.Error(), "✓ Synced") {
					t.Fatalf("sync message = %q, err = %v", msg, err)
				}
				return
			}
			if err != nil || !strings.Contains(msg, "backed up "+path) {
				t.Fatalf("sync message = %q, err = %v", msg, err)
			}
		})
	}
}
