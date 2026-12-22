package plugin

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTernManifestValidation(t *testing.T) {
	cases := []struct {
		name, manifest       string
		valid                bool
		version, description string
	}{
		{"valid", "schema=1\nid='tern-kata'\nname='Kata'\nversion='2'\ndescription='Example'\nhost='main.luau'\n", true, "2", "Example"},
		{"empty fields", "schema=1\nid='tern-kata'\nname=''\nversion=''\n", true, "", ""},
		{"bad toml", "id = [", false, "", ""},
		{"uppercase key", "ID = 'demo'", false, "", ""},
		{"uppercase", "schema=1\nid='Upper'\nname='Kata'\nversion='1'\nhost='main.luau'\n", false, "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, root, "plugin.toml", tc.manifest)
			writeFile(t, root, "main.luau", "return {}\n")
			if !tc.valid {
				writeFile(t, root, ".claude-plugin/plugin.json", `{ "name": "tern-kata" }`)
			}
			c, err := inspect(root)
			info, found := c.TargetInfo["tern"]
			if err != nil || !found || info.Manifest == "" || (info.Problem == "") != tc.valid {
				t.Fatalf("candidate %+v err %v", c, err)
			}
			if !tc.valid {
				want := "plugin.toml requires an id matching"
				if tc.name == "bad toml" {
					want = "Invalid plugin.toml: toml:"
				}
				if info.ProblemKey != "" || !strings.Contains(info.Problem, want) {
					t.Fatalf("problem = %q, key = %q", info.Problem, info.ProblemKey)
				}
			}
			if tc.valid && c.Name != "tern-kata" {
				t.Fatalf("name = %q", c.Name)
			}
			if tc.valid && (c.Description != tc.description || info.Version != tc.version) {
				t.Fatalf("description = %q, version = %q", c.Description, info.Version)
			}
		})
	}
}

func TestTernManifestEscapingLink(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "demo")
	writeFile(t, root, "main.luau", "return {}")
	writeFile(t, parent, "plugin.toml", "id='demo'")
	if err := os.Symlink("../plugin.toml", filepath.Join(root, "plugin.toml")); err != nil {
		t.Skip(err)
	}
	_, _, info, found := inspectTern(root)
	if !found || !strings.Contains(info.Problem, "link escapes plugin source") {
		t.Fatalf("manifest: %+v", info)
	}
}

func TestTernManifestAbsent(t *testing.T) {
	_, _, _, found := inspectTern(t.TempDir())
	if found {
		t.Fatal("absent manifest discovered")
	}
}

// Tern 0.9.18 list --json without a daemon returned:
// {"plugins":[{"id":"tern-kata","name":"Kata","version":"0.17.0","description":"Example","icon":"puzzle","css":"","blocks":[],"lenses":[],"host":true,"window":false,"status":"ready"}],"problems":[],"jit":false,"canvas":true}
// Installing id "tern" returned: plugin id "tern" is reserved for native blocks.
func TestTernInventory(t *testing.T) {
	for _, data := range []string{"{", `{}`} {
		if rows, err := parseCommandInventory("tern", []byte(data)); err == nil || len(rows) != 0 {
			t.Fatalf("%s: rows=%+v error=%v", data, rows, err)
		}
	}
	data := `{"plugins":[{"id":"INVALID"},{"id":"tern-kata","name":"Kata","status":"ready"}]}`
	rows, err := parseCommandInventory("tern", []byte(data))
	if err != nil || len(rows) != 1 || rows[0].Name != "tern-kata" {
		t.Fatalf("%+v %v", rows, err)
	}
}

func TestTernExistingInstallationRequiresImport(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	source := t.TempDir()
	writeFile(t, source, "plugin.toml", "schema=1\nid='tern-kata'\nname='Kata'\nversion='1'\nhost='main.luau'\n")
	writeFile(t, source, "main.luau", "return {}")
	s := &Service{ConfigPath: filepath.Join(home, "config.yaml"), StateDir: filepath.Join(home, "state")}
	s.Run = func(_ context.Context, _ string, _ []string, _ string, args ...string) ([]byte, error) {
		if strings.Join(args, " ") == "plugin list --json" {
			return []byte(`{"plugins":[{"id":"tern-kata","name":"Kata","version":"0.17.0","description":"","icon":"puzzle","css":"","blocks":[],"lenses":[],"host":true,"window":false,"status":"ready"}],"problems":[],"jit":false,"canvas":true}`), nil
		}
		return []byte("help"), nil
	}
	p, err := s.Preview(context.Background(), Request{Action: "add", Source: source, Targets: []string{"tern"}})
	if err != nil || !p.Blocked {
		t.Fatalf("add: %+v %v", p, err)
	}
	applyPluginRequest(t, s, Request{Action: "import", From: "tern", Plugin: "tern-kata"})
	d, err := s.load()
	if err != nil || d.packages["tern-kata"].Bindings["tern"].ID != "tern-kata" || d.packages["tern-kata"].Bindings["tern"].Version != "0.17.0" {
		t.Fatalf("import: %+v %v", d, err)
	}
}

func TestTernDiscovery(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, ".claude-plugin/marketplace.json", `{"name":"market","plugins":[{"name":"demo","source":"./demo"}]}`)
	writeFile(t, root, "demo/.claude-plugin/plugin.json", `{"name":"demo"}`)
	writeFile(t, root, "demo/plugin.toml", "id='demo'")
	d, err := discoverRoot(root, root)
	if err != nil || len(d.Candidates) != 1 || d.Candidates[0].TargetInfo["tern"].Manifest != "plugin.toml" {
		t.Fatalf("nested discovery: %+v %v", d, err)
	}
	dir := t.TempDir()
	writeFile(t, dir, "plugin.toml", "id='tern'")
	_, err = discoverRoot(dir, dir)
	key, args := ErrorKey(err)
	if err == nil || key != "" || !strings.Contains(err.Error(), "other than tern") {
		t.Fatalf("reserved id: %v (%s, %v)", err, key, args)
	}
}

func TestTernStoreIdentity(t *testing.T) {
	s := &Service{}
	t.Setenv("TERN_CONFIG_DIR", t.TempDir())
	first := s.storeIdentity("tern")
	t.Setenv("TERN_CONFIG_DIR", t.TempDir())
	if first == s.storeIdentity("tern") {
		t.Fatal("different Tern stores share receipts")
	}
}
