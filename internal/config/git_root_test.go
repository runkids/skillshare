package config

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestEffectiveGitRoot(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	base := BaseDir()

	cases := []struct {
		gitRoot string
		want    string
	}{
		{"", filepath.Join(base, "skills")},
		{"skills", filepath.Join(base, "skills")},
		{"agents", filepath.Join(base, "agents")},
		{"extras", filepath.Join(base, "extras")},
		{"root", base},
	}
	for _, c := range cases {
		cfg := &Config{GitRoot: c.gitRoot}
		if got := cfg.EffectiveGitRoot(); got != c.want {
			t.Errorf("GitRoot=%q: got %q, want %q", c.gitRoot, got, c.want)
		}
	}
}

func TestValidGitRoot(t *testing.T) {
	for _, s := range []string{"", "skills", "agents", "extras", "root"} {
		if !ValidGitRoot(s) {
			t.Errorf("ValidGitRoot(%q) = false, want true", s)
		}
	}
	for _, s := range []string{"foo", "Root", "all", "global"} {
		if ValidGitRoot(s) {
			t.Errorf("ValidGitRoot(%q) = true, want false", s)
		}
	}
}

func TestGitRootMismatch(t *testing.T) {
	base := t.TempDir()
	skills := filepath.Join(base, "skills")
	agents := filepath.Join(base, "agents")
	for _, d := range []string{skills, agents} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	cfg := &Config{
		GitRoot: "agents", // configured to operate on agents/
		Sources: GlobalSources{Skills: skills, Agents: agents},
	}

	// No repo anywhere → no mismatch.
	if _, _, m := cfg.GitRootMismatch(); m {
		t.Errorf("no repo present: expected no mismatch")
	}

	// Repo at skills/ but git_root=agents → mismatch pointing at skills.
	if err := os.MkdirAll(filepath.Join(skills, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	scope, dir, m := cfg.GitRootMismatch()
	if !m || scope != "skills" || dir != skills {
		t.Errorf("expected mismatch at skills, got scope=%q dir=%q mismatch=%v", scope, dir, m)
	}

	// Repo also at agents/ (the configured root) → no mismatch (configured wins).
	if err := os.MkdirAll(filepath.Join(agents, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, _, m := cfg.GitRootMismatch(); m {
		t.Errorf("configured root has a repo: expected no mismatch")
	}
}

func TestGitRootSources(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	out := t.TempDir()
	rules := filepath.Join(BaseDir(), "extras", "rules")
	for _, tc := range []struct {
		name     string
		cfg      Config
		want     map[string]bool
		warnings []string
	}{
		{"skills scope", Config{}, map[string]bool{".": true}, nil},
		{"kept extra", Config{GitRoot: "root", Source: filepath.Join(out, "skills"), Extras: []ExtraConfig{{Name: "rules", Source: rules}}}, map[string]bool{"skills": false, "agents": true, "extras": false, "extras/rules": true}, []string{"skills", "extras"}},
		{"project files", Config{GitRoot: "root", Projects: map[string]ManagedProject{
			filepath.Join(out, "missing"): {Name: "demo", Extras: []ExtraConfig{{Name: "a", File: "a.md", Source: out}, {Name: "b", File: "b.md"}}},
		}}, map[string]bool{"skills": true, "agents": true, "extras": true, "extras/projects/demo/a.md": false, "extras/projects/demo/b.md": true}, []string{"extras/projects/demo/a.md"}},
		{"missing projects", Config{GitRoot: "root", Projects: map[string]ManagedProject{
			filepath.Join(out, "one"): {Name: "one", Extras: []ExtraConfig{{Name: "a", Source: out}}},
			filepath.Join(out, "two"): {Name: "two", Extras: []ExtraConfig{{Name: "b", Source: out}}},
		}}, map[string]bool{"skills": true, "agents": true, "extras": true, "extras/projects/one": false, "extras/projects/two": false}, []string{"extras/projects/one", "extras/projects/two"}},
		{"moved parent", Config{GitRoot: "root", ExtrasSource: out, Extras: []ExtraConfig{{Name: "rules"}}}, map[string]bool{"skills": true, "agents": true, "extras": false}, []string{"extras"}},
		{"linked default", Config{GitRoot: "root", Extras: []ExtraConfig{{Name: "rules"}}}, map[string]bool{"skills": true, "agents": true, "extras": true, "extras/rules": false}, []string{"extras/rules"}},
		{"moved mcp", Config{GitRoot: "root", Sources: GlobalSources{MCP: filepath.Join(out, "mcp.yaml")}}, map[string]bool{"skills": true, "agents": true, "extras": true, "mcp.yaml": false}, nil},
		{"moved mcp with its own name", Config{GitRoot: "root", Sources: GlobalSources{MCP: filepath.Join(out, "team.yaml")}}, map[string]bool{"skills": true, "agents": true, "extras": true, "team.yaml": false, "mcp.yaml": false}, nil},
		{"linked mcp", Config{GitRoot: "root", Sources: GlobalSources{MCP: "./servers.yaml"}}, map[string]bool{"skills": true, "agents": true, "extras": true, "servers.yaml": false, "mcp.yaml": false}, nil},
		{"kept mcp", Config{GitRoot: "root", Sources: GlobalSources{MCP: "./mcp.yaml"}}, map[string]bool{"skills": true, "agents": true, "extras": true, "mcp.yaml": true}, nil},
		{"custom parent", Config{GitRoot: "extras", ExtrasSource: t.TempDir(), Extras: []ExtraConfig{{Name: "rules", Source: out}}}, map[string]bool{".": true, "rules": false}, []string{"extras/rules"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name == "linked default" {
				if err := os.MkdirAll(filepath.Dir(rules), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(out, rules); err != nil {
					t.Fatal(err)
				}
			}
			if tc.name == "linked mcp" {
				if err := os.WriteFile(filepath.Join(out, "mcp.yaml"), nil, 0644); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(filepath.Join(out, "mcp.yaml"), filepath.Join(BaseDir(), "servers.yaml")); err != nil {
					t.Fatal(err)
				}
			}
			got, unbacked := tc.cfg.GitRootSources()
			var names []string
			for _, source := range unbacked {
				names = append(names, source.Name)
				if strings.HasPrefix(source.Path, BaseDir()) {
					t.Errorf("%s is reported at a path inside the repository: %s", source.Name, source.Path)
				}
			}
			slices.Sort(names)
			if !maps.Equal(got, tc.want) || !slices.Equal(names, slices.Sorted(slices.Values(tc.warnings))) {
				t.Fatalf("got %v, %v", got, unbacked)
			}
		})
	}
}
