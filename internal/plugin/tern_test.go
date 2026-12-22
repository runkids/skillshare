package plugin

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func TestTernManifestValidation(t *testing.T) {
	cases := []struct {
		name, manifest string
		valid          bool
	}{
		{"valid", "schema=1\nid='tern-kata'\nname='Kata'\nversion='1'\nhost='main.luau'\n", true},
		{"empty fields", "schema=1\nid='tern-kata'\nname=''\nversion=''\n", true},
		{"bad toml", "id = [", false},
		{"uppercase", "schema=1\nid='Upper'\nname='Kata'\nversion='1'\nhost='main.luau'\n", false},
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
		})
	}
}

func TestTernManifestMetadata(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "plugin.toml", "id='tern-kata'\nversion='2'\ndescription='Example'\n")
	id, description, info, found := inspectTern(root)
	if !found || id != "tern-kata" || description != "Example" || info.Version != "2" || info.Problem != "" {
		t.Fatalf("%q %q %+v %v", id, description, info, found)
	}
}

func TestTernManifestAbsent(t *testing.T) {
	_, _, _, found := inspectTern(t.TempDir())
	if found {
		t.Fatal("absent manifest discovered")
	}
}

func TestTernInventoryInvalid(t *testing.T) {
	for _, tc := range []struct {
		data      string
		wantError bool
	}{
		{"{", true}, {`{}`, true}, {`{"plugins":[{"id":"INVALID"}]}`, false},
	} {
		rows, err := parseCommandInventory("tern", []byte(tc.data))
		if (err != nil) != tc.wantError || len(rows) != 0 {
			t.Fatalf("%s: rows=%+v error=%v", tc.data, rows, err)
		}
	}
}

// Tern 0.9.18 list --json without a daemon returned:
// {"plugins":[{"id":"tern-kata","name":"Kata","version":"0.17.0","description":"Example","icon":"puzzle","css":"","blocks":[],"lenses":[],"host":true,"window":false,"status":"ready"}],"problems":[],"jit":false,"canvas":true}
// Installing id "tern" returned: plugin id "tern" is reserved for native blocks.
func TestTernInventoryIdentity(t *testing.T) {
	rows, err := parseCommandInventory("tern", []byte(`{"plugins":[{"id":"tern-kata","name":"Kata","status":"ready"}]}`))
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
	for _, manifest := range []string{"id = [", "id='Upper'", "id='tern'"} {
		dir := t.TempDir()
		writeFile(t, dir, "plugin.toml", manifest)
		if _, err := discoverRoot(dir, dir); err == nil || !strings.Contains(err.Error(), "plugin.toml") {
			t.Fatalf("%s: %v", manifest, err)
		}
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
