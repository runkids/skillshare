package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func windowsOnly(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "windows" {
		t.Skip("\\ is a path separator only on Windows")
	}
}

func saveGlobalConfig(t *testing.T, old string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	t.Setenv("SKILLSHARE_CONFIG", path)
	t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
	if err := os.WriteFile(path, []byte(old), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// Linux and macOS refuse a ~\ key, and the whole config with it.
func TestSave_RespellsBackslashProjectKeys(t *testing.T) {
	windowsOnly(t)
	saved := saveGlobalConfig(t, `projects:
  # work app
  ~\code\app: &app
    targets: [claude]
    skills: {}
  # other app
  ~\code\other: *app
  C:\code\third:
    targets: [claude]
    skills: {}
`)
	for _, want := range []string{"# work app\n  ~/code/app: &app\n", "# other app\n  ~/code/other: *app\n", `C:\code\third:`} {
		if !strings.Contains(saved, want) {
			t.Errorf("missing %q in:\n%s", want, saved)
		}
	}
}

func TestSave_RespellsBackslashMCPProjectKeys(t *testing.T) {
	windowsOnly(t)
	saved := saveGlobalConfig(t, `mcp:
  servers:
    docs: &docs
      command: docs-server
  projects:
    # work app
    ~\code\app: # keep me
      servers:
        docs: *docs
    ~\code\other:
      targets: [claude]
`)
	for _, want := range []string{"# work app\n", "~/code/app:", "# keep me\n", "docs: *docs\n", "~/code/other:\n"} {
		if strings.Count(saved, want) != 1 {
			t.Errorf("want %q once in:\n%s", want, saved)
		}
	}
	if strings.Contains(saved, `\`) {
		t.Errorf("a \\ is left in:\n%s", saved)
	}
}

// A section that does not parse is kept as written.
func TestSave_KeepsBackslashKeysOfInvalidMCPSection(t *testing.T) {
	windowsOnly(t)
	saved := saveGlobalConfig(t, "mcp:\n  projects:\n    ~\\app: {}\n  nonsense: true\n")
	if !strings.Contains(saved, `~\app:`) {
		t.Fatalf("an invalid section was changed:\n%s", saved)
	}
}

func TestLoad_ReportsProjectDeclaredWithBothSeparators(t *testing.T) {
	windowsOnly(t)
	path := filepath.Join(t.TempDir(), "config.yaml")
	old := "projects:\n  ~\\app:\n    name: one\n  ~/app:\n    name: two\n"
	if err := os.WriteFile(path, []byte(old), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadReadOnlyPath(path); err == nil || !strings.Contains(err.Error(), "declare the same root") {
		t.Fatalf("err = %v, want a duplicate root", err)
	}
}

// An edit must not see the respelled projects as removed and added again.
func TestPrepareProjectLayers_BackslashKeysAloneChangeNothing(t *testing.T) {
	windowsOnly(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	t.Setenv("SKILLSHARE_CONFIG", path)
	t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
	if err := os.WriteFile(path, []byte("projects:\n  ~\\app:\n    targets: [claude]\n    skills: {}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadReadOnlyPath(path)
	if err != nil {
		t.Fatal(err)
	}
	c, err := PrepareProjectLayers(path, cfg, func(*ProjectLayers) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	if c.Changed() {
		t.Fatalf("an edit without changes would write:\n%s", c.Bytes)
	}
}

func TestProjectConfigSave_UsesSlashesInRelativePaths(t *testing.T) {
	windowsOnly(t)
	root := t.TempDir()
	cfg := &ProjectConfig{
		Sources: ProjectSources{MCP: `shared\mcp.yaml`, Skills: `docs\skills`, Agents: `docs\agents`, Extras: `docs\extras`},
		Targets: []ProjectTargetEntry{{
			Name:         "custom",
			Skills:       &ResourceTargetConfig{Path: `.custom\skills`, Exclude: []string{`\#draft`}},
			Agents:       &ResourceTargetConfig{Path: `.custom\agents`, Extension: `.\scripts\to-toml`},
			Instructions: &TargetInstructionsConfig{Path: `docs\AGENTS.md`},
			Files:        []string{`.custom\mcp.json`},
		}},
		Extras: []ExtraConfig{{Name: "rules", Source: `docs\rules`, Targets: []ExtraTargetConfig{
			{Path: `.cursor\rules`, Extension: `.\scripts\to-mdc`}, {Path: `~\.claude\rules`}, {Path: `D:\shared\rules`},
		}}},
	}
	if err := cfg.Save(root); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(ProjectConfigPath(root))
	if err != nil {
		t.Fatal(err)
	}
	var left []string
	var walk func(n *yaml.Node)
	walk = func(n *yaml.Node) {
		if strings.Contains(n.Value, `\`) {
			left = append(left, n.Value)
		}
		for _, c := range n.Content {
			walk(c)
		}
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	walk(&doc)
	// A filter is a pattern, where \ escapes; an absolute path is this machine's.
	if got := strings.Join(left, " "); got != `\#draft D:\shared\rules` {
		t.Fatalf("values that kept \\: %s\n%s", got, data)
	}
}

func TestLoad_RespellsBackslashKeysOfLocalRegistry(t *testing.T) {
	windowsOnly(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	t.Setenv("SKILLSHARE_CONFIG", path)
	t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
	local, err := LocalProjectsPath(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(local), 0755); err != nil {
		t.Fatal(err)
	}
	registry := "version: 1\nprojects:\n  ~\\app:\n    name: mine\n    targets: [claude]\nexcluded:\n  - ~\\hidden\n"
	if err := os.WriteFile(local, []byte(registry), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("projects:\n  ~/app:\n    name: shared\n  ~\\hidden:\n    name: hidden\n"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadReadOnlyPath(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Projects) != 1 || cfg.Projects["~/app"].Name != "mine" {
		t.Fatalf("projects = %+v, want only the local ~/app", cfg.Projects)
	}
}
