package plugin

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"skillshare/internal/config"
)

func TestRexManifest(t *testing.T) {
	for _, tc := range []struct{ name, extra, key string }{
		{"valid", `config = "rex/config.lua"`, ""},
		{"scripts", "config = \"rex/config.lua\"\n[[scripts]]\nname = \"x\"", "plugins.problem.rexScripts"},
		{"build", "config = \"rex/config.lua\"\n[[build]]\nrun = [\"make\"]", "plugins.problem.rexScripts"},
		{"missing config", "", "plugins.problem.rexNoConfig"},
		{"escaping config", `config = "../outside.lua"`, "plugins.problem.rexConfigEscapes"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Dir(root), "outside.lua", "-- outside")
			writeFile(t, root, "rex-plugin.toml", "id = \"acme.test\"\nname = \"Test\"\nversion = \"1\"\n"+tc.extra+"\n")
			writeFile(t, root, "rex/config.lua", "-- config")
			c, err := inspect(root)
			if err != nil {
				t.Fatal(err)
			}
			if c.Name != "acme.test" || c.TargetInfo["rex"].ProblemKey != tc.key {
				t.Fatalf("candidate = %+v, rex = %+v", c, c.TargetInfo["rex"])
			}
		})
	}
}

func TestRexConfigPath(t *testing.T) {
	root := t.TempDir()
	t.Setenv("REX_CONFIG", "")
	t.Setenv("XDG_CONFIG_HOME", root)
	if runtime.GOOS == "windows" {
		t.Setenv("AppData", root)
	}
	if got := rexInitPath(); got != filepath.Join(root, "rex", "init.lua") {
		t.Fatal(got)
	}
	t.Setenv("REX_CONFIG", filepath.Join(root, "custom.lua"))
	if got := rexInitPath(); got != os.Getenv("REX_CONFIG") {
		t.Fatal(got)
	}
}

func rexFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writePluginFile(t, root, "rex-plugin.toml", "id = \"acme.test\"\nname = \"Test\"\nversion = \"1\"\nconfig = \"rex/config.lua\"\n")
	writePluginFile(t, root, "rex/config.lua", "-- test")
	return root
}

func TestRexLifecycle(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("REX_CONFIG", filepath.Join(home, "rex", "init.lua"))
	source := rexFixture(t)
	writePluginFile(t, home, "rex/init.lua", "-- user config\n")
	s := &Service{ConfigPath: filepath.Join(home, "config.yaml"), StateDir: filepath.Join(home, "state")}
	s.Run = func(_ context.Context, _ string, _ []string, _ string, args ...string) ([]byte, error) {
		if args[0] == "version" {
			return []byte(`{"rex_version":"1"}`), nil
		}
		return []byte(`{}`), nil
	}
	applyPluginRequest(t, s, Request{Action: "add", Source: source, Targets: []string{"rex"}})
	init := os.Getenv("REX_CONFIG")
	data, _ := os.ReadFile(init)
	if string(data) != rexLine+"-- user config\n" {
		t.Fatalf("init = %q", data)
	}
	root, _, _ := s.localRoot("rex")
	installed := filepath.Join(root, "acme.test", "rex", "config.lua")
	writePluginFile(t, source, "rex/config.lua", "-- changed")
	applyPluginRequest(t, s, Request{Action: "update", Name: "acme.test"})
	if data, err := os.ReadFile(installed); err != nil || string(data) != "-- changed" {
		t.Fatalf("updated bundle = %q, %v", data, err)
	}
	applyPluginRequest(t, s, Request{Action: "remove", Name: "acme.test"})
	data, _ = os.ReadFile(init)
	if string(data) != "-- user config\n" {
		t.Fatalf("restored = %q", data)
	}
	if _, err := os.Stat(filepath.Join(s.StateDir, "skillshare_rex.lua")); !os.IsNotExist(err) {
		t.Fatal("loader remains", err)
	}
}

func TestRexRefusesOtherConfiguration(t *testing.T) {
	for _, owner := range []string{"first", "second"} {
		t.Run(owner+" owns loader", func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("REX_CONFIG", filepath.Join(home, "init.lua"))
			services := map[string]*Service{}
			for _, name := range []string{"first", "second"} {
				services[name] = &Service{ConfigPath: filepath.Join(home, name+".yaml"), StateDir: filepath.Join(home, "state")}
				services[name].Run = func(_ context.Context, _ string, _ []string, _ string, _ ...string) ([]byte, error) { return nil, nil }
			}
			other := "first"
			if owner == other {
				other = "second"
			}
			source := rexFixture(t)
			binding := Binding{ID: "acme.test"}
			if err := services[owner].applyRex(context.Background(), Change{Target: "rex", Action: "install"}, binding, source); err != nil {
				t.Fatal(err)
			}
			loader := filepath.Join(home, "state", "skillshare_rex.lua")
			before, err := os.ReadFile(loader)
			if err != nil {
				t.Fatal(err)
			}
			for _, action := range []string{"install", "update", "remove"} {
				err := services[other].applyRex(context.Background(), Change{Target: "rex", Action: action}, binding, source)
				if err == nil || !strings.Contains(err.Error(), "belongs to another Skillshare configuration") {
					t.Errorf("%s: error = %v", action, err)
				}
				after, readErr := os.ReadFile(loader)
				if readErr != nil || string(after) != string(before) {
					t.Fatalf("%s changed loader: %v", action, readErr)
				}
			}
			if err := services[owner].applyRex(context.Background(), Change{Target: "rex", Action: "remove"}, binding, source); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestRexLoaderQuotesNonASCIIBytes(t *testing.T) {
	entry := rexEntry{rexManifest: rexManifest{ID: "acme.test", Config: "config.lua"}, Dir: "/tmp/café"}
	loader := rexLoader([]rexEntry{entry}, false)
	if !strings.Contains(loader, `caf\195\169`) {
		t.Fatalf("loader lacks Lua decimal escapes: %s", loader)
	}
	if got := rexLuaQuote("a\n\x00\"\\9"); got != `"a\010\000\"\\9"` {
		t.Fatalf("quoted bytes = %s", got)
	}
}

func TestRexProbePropagatesErrors(t *testing.T) {
	entry := rexEntry{rexManifest: rexManifest{ID: "acme.test", Config: "config.lua"}, Dir: t.TempDir()}
	if probe := rexLoader([]rexEntry{entry}, true); !strings.Contains(probe, "if not ok then error(\"Rex plugin acme.test: \" .. tostring(err)) end") {
		t.Fatal(probe)
	}
	if loader := rexLoader([]rexEntry{entry}, false); !strings.Contains(loader, "if not ok then rex.log(") {
		t.Fatal(loader)
	}
}

func TestRexRefusesForeignLoaderAndPreservesSymlink(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	init := filepath.Join(home, "rex", "init.lua")
	t.Setenv("REX_CONFIG", init)
	writePluginFile(t, home, "actual.lua", "-- user\n")
	if err := os.MkdirAll(filepath.Dir(init), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(home, "actual.lua"), init); err != nil {
		t.Fatal(err)
	}
	s := &Service{ConfigPath: filepath.Join(home, "config.yaml"), StateDir: filepath.Join(home, "state")}
	s.Run = func(_ context.Context, _ string, _ []string, _ string, args ...string) ([]byte, error) {
		if args[0] == "version" {
			return []byte(`{"rex_version":"1"}`), nil
		}
		return nil, nil
	}
	source := rexFixture(t)
	loader := filepath.Join(s.StateDir, "skillshare_rex.lua")
	if err := os.MkdirAll(filepath.Dir(loader), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(loader, []byte("-- user loader"), 0644); err != nil {
		t.Fatal(err)
	}
	r := Request{Action: "add", Source: source, Targets: []string{"rex"}}
	p, err := s.Preview(context.Background(), r)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Apply(context.Background(), r, p.Revision); err == nil {
		t.Fatal("overwrote foreign loader")
	}
	if data, _ := os.ReadFile(loader); string(data) != "-- user loader" {
		t.Fatal("foreign loader changed")
	}
	if err := os.Remove(loader); err != nil {
		t.Fatal(err)
	}
	applyPluginRequest(t, s, r)
	if info, err := os.Lstat(init); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("symlink lost: %v", err)
	}
	applyPluginRequest(t, s, Request{Action: "remove", Name: "acme.test"})
	if data, _ := os.ReadFile(filepath.Join(home, "actual.lua")); string(data) != "-- user\n" {
		t.Fatalf("user config = %q", data)
	}
}

func TestRexLineIndexIgnoresComment(t *testing.T) {
	commented := "-- " + rexLine + "print('kept')\n"
	if rexLineIndex(commented) >= 0 {
		t.Fatal("matched a commented-out line")
	}
	if i := rexLineIndex(commented + rexLine); i != len(commented) {
		t.Fatalf("line index = %d", i)
	}
}

func TestRexConfigLinkMustStayInsidePlugin(t *testing.T) {
	root := rexFixture(t)
	path := filepath.Join(root, "rex", "config.lua")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "rex", "actual.lua"), []byte("-- config"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("actual.lua", path); err != nil {
		t.Fatal(err)
	}
	c, err := inspect(root)
	if err != nil || c.TargetInfo["rex"].Problem != "" {
		t.Fatalf("internal link: %+v %v", c, err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside.lua")
	if err := os.WriteFile(outside, []byte("-- outside"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, path); err != nil {
		t.Fatal(err)
	}
	c, err = inspect(root)
	if err != nil || c.TargetInfo["rex"].ProblemKey != "plugins.problem.rexConfigEscapes" {
		t.Fatalf("escaping link: %+v %v", c, err)
	}
}

func TestRexInvalidIDExplainsTheManifestProblem(t *testing.T) {
	root := t.TempDir()
	writePluginFile(t, root, "rex-plugin.toml", "id = \"invalid/id\"\nname = \"Test\"\nversion = \"1\"\nconfig = \"config.lua\"\n")
	writePluginFile(t, root, "config.lua", "-- config")
	_, err := inspect(root)
	if err == nil || !strings.Contains(err.Error(), "valid plugin name") {
		t.Fatalf("error = %v", err)
	}
}

func TestRexRemovalKeepsOtherPlugin(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	init := filepath.Join(home, "rex", "init.lua")
	t.Setenv("REX_CONFIG", init)
	s := &Service{ConfigPath: filepath.Join(home, "config.yaml"), StateDir: filepath.Join(home, "state")}
	s.Run = func(_ context.Context, _ string, _ []string, _ string, args ...string) ([]byte, error) {
		if args[0] == "version" {
			return []byte(`{"rex_version":"1"}`), nil
		}
		return nil, nil
	}
	first, second := rexFixture(t), rexFixture(t)
	writePluginFile(t, second, "rex-plugin.toml", "id = \"acme.other\"\nname = \"Other\"\nversion = \"2\"\nconfig = \"rex/config.lua\"\n")
	applyPluginRequest(t, s, Request{Action: "add", Source: first, Targets: []string{"rex"}})
	applyPluginRequest(t, s, Request{Action: "add", Source: second, Targets: []string{"rex"}})
	applyPluginRequest(t, s, Request{Action: "remove", Name: "acme.test"})
	data, err := os.ReadFile(filepath.Join(s.StateDir, "skillshare_rex.lua"))
	if err != nil || strings.Contains(string(data), "acme.test") || !strings.Contains(string(data), "acme.other") {
		t.Fatalf("remaining loader = %s, %v", data, err)
	}
	if data, err = os.ReadFile(init); err != nil || rexLineIndex(string(data)) < 0 {
		t.Fatalf("missing loader line: %q %v", data, err)
	}
	applyPluginRequest(t, s, Request{Action: "remove", Name: "acme.other"})
	if _, err = os.Stat(init); !os.IsNotExist(err) {
		t.Fatalf("init remains: %v", err)
	}
}

func TestRexImportIsUnsupported(t *testing.T) {
	s, _, _ := rexRecordTestService(t)
	applyPluginRequest(t, s, Request{Action: "add", Source: rexFixture(t), Targets: []string{"rex"}})
	_, err := s.Preview(context.Background(), Request{Action: "import", From: "rex", Plugin: "acme.test"})
	if err == nil || !strings.Contains(err.Error(), "importing existing or marketplace installations is not supported") {
		t.Fatalf("error = %v", err)
	}
}

func TestRexRestoresEmptyInit(t *testing.T) {
	for _, kind := range []string{"empty", "absent", "symlink"} {
		t.Run(kind, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			init := filepath.Join(home, "init.lua")
			t.Setenv("REX_CONFIG", init)
			target := init
			if kind == "symlink" {
				target = filepath.Join(home, "target.lua")
				if err := os.Symlink(target, init); err != nil {
					t.Fatal(err)
				}
			}
			if kind == "empty" {
				if err := os.WriteFile(target, nil, 0644); err != nil {
					t.Fatal(err)
				}
			}
			s := &Service{ConfigPath: filepath.Join(home, "config.yaml"), StateDir: filepath.Join(home, "state")}
			s.Run = func(_ context.Context, _ string, _ []string, _ string, args ...string) ([]byte, error) {
				if args[0] == "version" {
					return []byte(`{"rex_version":"1"}`), nil
				}
				return nil, nil
			}
			applyPluginRequest(t, s, Request{Action: "add", Source: rexFixture(t), Targets: []string{"rex"}})
			applyPluginRequest(t, s, Request{Action: "remove", Name: "acme.test"})
			data, err := os.ReadFile(target)
			if kind == "absent" {
				if !os.IsNotExist(err) {
					t.Fatalf("init exists: %v", err)
				}
				return
			}
			if kind == "empty" && (err != nil || len(data) != 0) {
				t.Fatalf("init = %q, %v", data, err)
			}
			if kind == "symlink" {
				info, err := os.Lstat(init)
				if err != nil || info.Mode()&os.ModeSymlink == 0 {
					t.Fatalf("link: %v", err)
				}
			}
		})
	}
}

func TestRexRefusesUnknownLoaderVersion(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("REX_CONFIG", filepath.Join(home, "init.lua"))
	s := &Service{ConfigPath: filepath.Join(home, "config.yaml"), StateDir: filepath.Join(home, "state")}
	loader := filepath.Join(s.StateDir, "skillshare_rex.lua")
	data := "-- Generated by Skillshare; format 999; do not edit.\n"
	if err := os.MkdirAll(filepath.Dir(loader), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(loader, []byte(data), 0644); err != nil {
		t.Fatal(err)
	}
	if err := s.applyRex(context.Background(), Change{Target: "rex", Action: "install"}, Binding{ID: "acme.test"}, rexFixture(t)); err == nil {
		t.Fatal("accepted an unknown loader version")
	}
	if got, err := os.ReadFile(loader); err != nil || string(got) != data {
		t.Fatalf("loader changed: %q, %v", got, err)
	}
}

func TestRexAmberDiscovery(t *testing.T) {
	root := t.TempDir()
	writePluginFile(t, root, "lua/bell.lua", "return { setup = function() end }")
	d, err := discoverRoot(root, "https://github.com/acme/bell.rex.git")
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Candidates) != 1 || d.Candidates[0].Name != "acme.bell" || d.Candidates[0].TargetInfo["rex"].Entry != "bell" {
		t.Fatalf("candidates: %+v", d.Candidates)
	}
}

func TestRexAmberLocalSourceName(t *testing.T) {
	root := filepath.Join(t.TempDir(), "bell.rex")
	writePluginFile(t, root, "lua/other.lua", "return {}")
	writePluginFile(t, root, "lua/bell.lua", "return { setup = function() end }")
	// Preserve the final dot to exercise native path cleaning on every platform.
	location := root + string(filepath.Separator) + "."
	m, err := rexAdopt(root, location, "")
	if err != nil || m.ID != "local.bell" || m.Main != "bell" {
		t.Fatalf("adopt = %+v, %v", m, err)
	}
}

func TestRexProbeOnlyIncludesIncomingPlugin(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	init := filepath.Join(home, "rex", "init.lua")
	t.Setenv("REX_CONFIG", init)
	writePluginFile(t, home, "rex/init.lua", "-- user config\n")
	s := &Service{ConfigPath: filepath.Join(home, "config.yaml"), StateDir: filepath.Join(home, "state")}
	checks := 0
	s.Run = func(_ context.Context, _ string, _ []string, _ string, args ...string) ([]byte, error) {
		if args[0] == "version" {
			return []byte(`{"rex_version":"1"}`), nil
		}
		checks++
		data, err := os.ReadFile(args[2])
		if err != nil {
			return nil, err
		}
		if strings.Contains(string(data), "-- user config") || !strings.Contains(string(data), "acme.test") {
			return nil, errors.New("probe must contain only the incoming plugin")
		}
		return nil, nil
	}
	applyPluginRequest(t, s, Request{Action: "add", Source: rexFixture(t), Targets: []string{"rex"}})
	if checks != 1 {
		t.Fatalf("checks = %d", checks)
	}
}

func TestRexAmberLifecycle(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("REX_CONFIG", filepath.Join(home, "rex", "init.lua"))
	source := filepath.Join(t.TempDir(), "bell.rex")
	writePluginFile(t, source, "lua/other.lua", "return {}")
	writePluginFile(t, source, "lua/bell.lua", "return { setup = function(options) end }")
	s := &Service{ConfigPath: filepath.Join(home, "config.yaml"), StateDir: filepath.Join(home, "state")}
	s.Run = func(_ context.Context, _ string, _ []string, _ string, args ...string) ([]byte, error) {
		if args[0] == "version" {
			return []byte(`{"rex_version":"1"}`), nil
		}
		return nil, nil
	}
	applyPluginRequest(t, s, Request{Action: "add", Source: source, Targets: []string{"rex"}})
	loader, err := os.ReadFile(filepath.Join(s.StateDir, "skillshare_rex.lua"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(loader), `require("bell").setup(rexd.plugin.options)`) {
		t.Fatal(string(loader))
	}
	writePluginFile(t, source, "lua/bell.lua", "return { setup = function(options) print('changed') end }")
	applyPluginRequest(t, s, Request{Action: "update", Name: "local.bell"})
	root, _, _ := s.localRoot("rex")
	data, err := os.ReadFile(filepath.Join(root, "local.bell", "lua", "bell.lua"))
	if err != nil || !strings.Contains(string(data), "changed") {
		t.Fatalf("update: %q %v", data, err)
	}
	applyPluginRequest(t, s, Request{Action: "remove", Name: "local.bell"})
	if _, err := os.Stat(filepath.Join(root, "local.bell")); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}

func TestRexProbeRejectsAndRestores(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	init := filepath.Join(home, "rex", "init.lua")
	t.Setenv("REX_CONFIG", init)
	writePluginFile(t, home, "rex/init.lua", "-- user config\n")
	s := &Service{ConfigPath: filepath.Join(home, "config.yaml"), StateDir: filepath.Join(home, "state")}
	reject := false
	incoming := "acme.other"
	s.Run = func(_ context.Context, _ string, _ []string, _ string, args ...string) ([]byte, error) {
		if args[0] == "version" {
			return []byte(`{"rex_version":"1"}`), nil
		}
		if reject {
			config, e := os.ReadFile(args[2])
			if e != nil {
				return nil, e
			}
			if strings.Contains(string(config), "-- user config") || !strings.Contains(string(config), incoming) || (incoming == "acme.other" && strings.Contains(string(config), "acme.test")) {
				t.Fatalf("wrong probe: %s", config)
			}
			return nil, errors.New("conflicting plugins")
		}
		return nil, nil
	}
	first := rexFixture(t)
	applyPluginRequest(t, s, Request{Action: "add", Source: first, Targets: []string{"rex"}})
	beforeInit, _ := os.ReadFile(init)
	beforeLoader, _ := os.ReadFile(filepath.Join(s.StateDir, "skillshare_rex.lua"))
	second := rexFixture(t)
	writePluginFile(t, second, "rex-plugin.toml", "id = \"acme.other\"\nname = \"Other\"\nversion = \"1\"\nconfig = \"rex/config.lua\"\n")
	reject = true
	req := Request{Action: "add", Source: second, Targets: []string{"rex"}}
	preview, err := s.Preview(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Apply(context.Background(), req, preview.Revision); err == nil {
		t.Fatal("expected rejection")
	}
	afterInit, _ := os.ReadFile(init)
	afterLoader, _ := os.ReadFile(filepath.Join(s.StateDir, "skillshare_rex.lua"))
	if string(afterInit) != string(beforeInit) || string(afterLoader) != string(beforeLoader) {
		t.Fatal("configuration changed after rejection")
	}
	root, _, _ := s.localRoot("rex")
	if _, err := os.Stat(filepath.Join(root, "acme.other")); !os.IsNotExist(err) {
		t.Fatal("rejected bundle remains", err)
	}
	writePluginFile(t, first, "rex/config.lua", "-- changed")
	incoming = "acme.test"
	req = Request{Action: "update", Name: incoming}
	preview, err = s.Preview(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Apply(context.Background(), req, preview.Revision); err == nil {
		t.Fatal("rejected update succeeded")
	}
	if data, err := os.ReadFile(filepath.Join(root, incoming, "rex", "config.lua")); err != nil || string(data) != "-- test" {
		t.Fatalf("bundle changed on rejection: %q, %v", data, err)
	}
}

func TestRexDiscoveryDoesNotShadowPi(t *testing.T) {
	root := t.TempDir()
	writePluginFile(t, root, "package.json", `{"name":"pi-example","pi":{"extensions":["index.ts"]}}`)
	writePluginFile(t, root, "lua/helper.lua", "return { setup = function() end }")
	d, err := discoverRoot(root, "https://github.com/acme/pi-example")
	if err != nil || len(d.Candidates) != 1 || d.Candidates[0].Name != "pi-example" {
		t.Fatalf("discovery: %+v %v", d, err)
	}
}

func rexRecordTestService(t *testing.T) (*Service, string, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	init := filepath.Join(home, "init.lua")
	t.Setenv("REX_CONFIG", init)
	s := &Service{ConfigPath: filepath.Join(home, "config.yaml"), StateDir: filepath.Join(home, "state")}
	s.Run = func(_ context.Context, _ string, _ []string, _ string, args ...string) ([]byte, error) {
		if args[0] == "version" {
			return []byte(`{"rex_version":"1"}`), nil
		}
		return []byte(`{}`), nil
	}
	root, _, err := s.localRoot("rex")
	if err != nil {
		t.Fatal(err)
	}
	return s, init, filepath.Join(root, ".skillshare.rex-init.json")
}

func rexRecordTestAddTwo(t *testing.T, s *Service) {
	t.Helper()
	first, second := rexFixture(t), rexFixture(t)
	writePluginFile(t, second, "rex-plugin.toml", "id = \"acme.other\"\nname = \"Other\"\nversion = \"1\"\nconfig = \"rex/config.lua\"\n")
	applyPluginRequest(t, s, Request{Action: "add", Source: first, Targets: []string{"rex"}})
	applyPluginRequest(t, s, Request{Action: "add", Source: second, Targets: []string{"rex"}})
}

func TestRexKeepsSyncedLoaderLine(t *testing.T) {
	s, init, record := rexRecordTestService(t)
	original := "-- user\n" + rexLine
	if err := os.WriteFile(init, []byte(original), 0644); err != nil {
		t.Fatal(err)
	}
	rexRecordTestAddTwo(t, s)
	applyPluginRequest(t, s, Request{Action: "remove", Name: "acme.test"})
	applyPluginRequest(t, s, Request{Action: "remove", Name: "acme.other"})
	if data, err := os.ReadFile(init); err != nil || string(data) != original {
		t.Errorf("init = %q, %v; want %q", data, err, original)
	}
	for _, path := range []string{filepath.Join(s.StateDir, "skillshare_rex.lua"), record} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("%s remains: %v", path, err)
		}
	}
}

func TestRexPendingInstallRetriesReconcile(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("requires Unix directory permissions and a non-root user")
	}
	s, init, record := rexRecordTestService(t)
	dir := filepath.Join(filepath.Dir(init), "readonly")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	actual := filepath.Join(dir, "init.lua")
	if err := os.WriteFile(actual, []byte("-- user\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(actual, init); err != nil {
		t.Fatal(err)
	}
	req := Request{Action: "add", Source: rexFixture(t), Targets: []string{"rex"}}
	p, err := s.Preview(context.Background(), req)
	if err != nil || p.Blocked {
		t.Fatalf("preview: %+v %v", p, err)
	}
	if err := os.Chmod(dir, 0555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0755) })
	if _, err := s.Apply(context.Background(), req, p.Revision); err == nil {
		t.Fatal("expected init write failure")
	}
	if err := os.Chmod(dir, 0755); err != nil {
		t.Fatal(err)
	}
	applyPluginRequest(t, s, Request{Action: "sync"})
	root, _, err := s.localRoot("rex")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{filepath.Join(root, "acme.test", "rex", "config.lua"), filepath.Join(s.StateDir, "skillshare_rex.lua"), record} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
	}
	data, err := os.ReadFile(actual)
	if err != nil || string(data) != rexLine+"-- user\n" {
		t.Fatalf("init = %q, %v", data, err)
	}
}

func TestRexPendingRemoveRetriesReconcile(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("requires Unix directory permissions and a non-root user")
	}
	s, init, record := rexRecordTestService(t)
	dir := filepath.Join(filepath.Dir(init), "readonly")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	actual := filepath.Join(dir, "init.lua")
	if err := os.WriteFile(actual, []byte("-- user\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(actual, init); err != nil {
		t.Fatal(err)
	}
	applyPluginRequest(t, s, Request{Action: "add", Source: rexFixture(t), Targets: []string{"rex"}})
	req := Request{Action: "remove", Name: "acme.test"}
	p, err := s.Preview(context.Background(), req)
	if err != nil || p.Blocked {
		t.Fatalf("preview: %+v %v", p, err)
	}
	if err := os.Chmod(dir, 0555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0755) })
	if _, err := s.Apply(context.Background(), req, p.Revision); err == nil {
		t.Fatal("expected init write failure")
	}
	if err := os.Chmod(dir, 0755); err != nil {
		t.Fatal(err)
	}
	applyPluginRequest(t, s, Request{Action: "sync"})
	data, err := os.ReadFile(actual)
	if err != nil || string(data) != "-- user\n" {
		t.Fatalf("init = %q, %v", data, err)
	}
	for _, path := range []string{filepath.Join(s.StateDir, "skillshare_rex.lua"), record} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("%s remains: %v", path, err)
		}
	}
}

func TestRexPendingUninstallRetriesReconcile(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("requires Unix directory permissions and a non-root user")
	}
	s, init, record := rexRecordTestService(t)
	dir := filepath.Join(filepath.Dir(init), "readonly")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	actual := filepath.Join(dir, "init.lua")
	if err := os.WriteFile(actual, []byte("-- user\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(actual, init); err != nil {
		t.Fatal(err)
	}
	applyPluginRequest(t, s, Request{Action: "add", Source: rexFixture(t), Targets: []string{"rex"}})
	applyPluginRequest(t, s, Request{Action: "disable", Name: "acme.test", Targets: []string{"rex"}})
	req := Request{Action: "sync"}
	p, err := s.Preview(context.Background(), req)
	if err != nil || p.Blocked {
		t.Fatalf("preview: %+v %v", p, err)
	}
	if err := os.Chmod(dir, 0555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0755) })
	if _, err := s.Apply(context.Background(), req, p.Revision); err == nil {
		t.Fatal("expected init write failure")
	}
	if err := os.Chmod(dir, 0755); err != nil {
		t.Fatal(err)
	}
	applyPluginRequest(t, s, req)
	data, err := os.ReadFile(actual)
	if err != nil || string(data) != "-- user\n" {
		t.Fatalf("init = %q, %v", data, err)
	}
	for _, path := range []string{filepath.Join(s.StateDir, "skillshare_rex.lua"), record} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("%s remains: %v", path, err)
		}
	}
}

func TestRexSharedConfigTwoMachines(t *testing.T) {
	shared := t.TempDir()
	init := filepath.Join(shared, "init.lua")
	t.Setenv("REX_CONFIG", init)
	machines := []*Service{}
	for _, name := range []string{"a", "b"} {
		home := filepath.Join(t.TempDir(), name)
		t.Setenv("HOME", home)
		t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
		s := &Service{ConfigPath: filepath.Join(home, "config.yaml"), StateDir: config.StateDir()}
		s.Run = func(_ context.Context, _ string, _ []string, _ string, args ...string) ([]byte, error) {
			if args[0] == "version" {
				return []byte(`{"rex_version":"1"}`), nil
			}
			return []byte(`{}`), nil
		}
		source := t.TempDir()
		writePluginFile(t, source, "rex-plugin.toml", "id = \"acme."+name+"\"\nname = \"Test\"\nversion = \"1\"\nconfig = \"config.lua\"\n")
		writePluginFile(t, source, "config.lua", "-- "+name)
		applyPluginRequest(t, s, Request{Action: "add", Source: source, Targets: []string{"rex"}})
		machines = append(machines, s)
	}
	for i, s := range machines {
		data, err := os.ReadFile(filepath.Join(s.StateDir, "skillshare_rex.lua"))
		if err != nil {
			t.Fatal(err)
		}
		own, other := []string{"acme.a", "acme.b"}[i], []string{"acme.b", "acme.a"}[i]
		if !strings.Contains(string(data), own) || strings.Contains(string(data), other) {
			t.Fatalf("loader: %s", data)
		}
	}
	if data, err := os.ReadFile(init); err != nil || string(data) != rexLine {
		t.Fatalf("shared init = %q, %v", data, err)
	}
	applyPluginRequest(t, machines[1], Request{Action: "remove", Name: "acme.b"})
	if data, err := os.ReadFile(init); err != nil || string(data) != rexLine {
		t.Fatalf("machine B removed shared line: %q, %v", data, err)
	}
}

func assertRexRepair(t *testing.T, s *Service) {
	t.Helper()
	req := Request{Action: "sync"}
	p, err := s.Preview(context.Background(), req)
	if err != nil || len(p.Changes) != 1 || p.Changes[0].Action != "install" {
		t.Fatalf("preview = %+v, %v", p, err)
	}
	result, err := s.Apply(context.Background(), req, p.Revision)
	if err != nil || len(result.Results) != 1 || result.Results[0].Status != "installed" || result.Results[0].MessageKey != "plugins.outcome.rexReload" {
		t.Fatalf("repair = %+v, %v", result, err)
	}
}

func TestRexSyncRepairsWiring(t *testing.T) {
	for _, damage := range []string{"line", "loader missing", "loader stale"} {
		t.Run(damage, func(t *testing.T) {
			s, init, _ := rexRecordTestService(t)
			applyPluginRequest(t, s, Request{Action: "add", Source: rexFixture(t), Targets: []string{"rex"}})
			loader := filepath.Join(s.StateDir, "skillshare_rex.lua")
			original, err := os.ReadFile(loader)
			if err != nil {
				t.Fatal(err)
			}
			switch damage {
			case "line":
				err = os.WriteFile(init, []byte("-- dotfiles\n"), 0644)
			case "loader missing":
				err = os.Remove(loader)
			case "loader stale":
				err = os.WriteFile(loader, append(original, []byte("-- stale\n")...), 0644)
			}
			if err != nil {
				t.Fatal(err)
			}
			assertRexRepair(t, s)
			data, err := os.ReadFile(init)
			if err != nil || rexLineIndex(string(data)) < 0 {
				t.Fatalf("init = %q, %v", data, err)
			}
			data, err = os.ReadFile(loader)
			if err != nil || string(data) != string(original) {
				t.Fatalf("loader = %q, %v", data, err)
			}
		})
	}
}

func TestRexSyncKeepsNormalizedCRLFLine(t *testing.T) {
	s, init, _ := rexRecordTestService(t)
	applyPluginRequest(t, s, Request{Action: "add", Source: rexFixture(t), Targets: []string{"rex"}})
	want := strings.TrimSuffix(rexLine, "\n") + "\r\n-- user\r\n"
	if err := os.WriteFile(init, []byte(want), 0644); err != nil {
		t.Fatal(err)
	}
	applyPluginRequest(t, s, Request{Action: "sync"})
	if data, err := os.ReadFile(init); err != nil || string(data) != want {
		t.Fatalf("synced init = %q, %v; want %q", data, err, want)
	}
	applyPluginRequest(t, s, Request{Action: "remove", Name: "acme.test"})
	if data, err := os.ReadFile(init); err != nil || string(data) != "-- user\r\n" {
		t.Fatalf("restored init = %q, %v", data, err)
	}
}

func TestRexCRLFInitSyncAndRemoval(t *testing.T) {
	s, init, _ := rexRecordTestService(t)
	original := "#!/usr/bin/env rex\r\n-- user\r\n"
	if err := os.WriteFile(init, []byte(original), 0644); err != nil {
		t.Fatal(err)
	}
	applyPluginRequest(t, s, Request{Action: "add", Source: rexFixture(t), Targets: []string{"rex"}})
	want := "#!/usr/bin/env rex\r\n" + strings.TrimSuffix(rexLine, "\n") + "\r\n-- user\r\n"
	if data, err := os.ReadFile(init); err != nil || string(data) != want {
		t.Fatalf("installed init = %q, %v; want %q", data, err, want)
	}
	applyPluginRequest(t, s, Request{Action: "sync"})
	if data, err := os.ReadFile(init); err != nil || string(data) != want {
		t.Fatalf("synced init = %q, %v; want %q", data, err, want)
	}
	applyPluginRequest(t, s, Request{Action: "remove", Name: "acme.test"})
	if data, err := os.ReadFile(init); err != nil || string(data) != original {
		t.Fatalf("restored init = %q, %v; want %q", data, err, original)
	}
}

func TestRexRepairFailureDoesNotStopOtherTargets(t *testing.T) {
	s, _, _ := rexRecordTestService(t)
	applyPluginRequest(t, s, Request{Action: "add", Source: rexFixture(t), Targets: []string{"rex"}})
	other := t.TempDir()
	writePluginFile(t, other, ".cursor-plugin/plugin.json", `{"name":"z-other","version":"1"}`)
	writePluginFile(t, other, "skills/demo/SKILL.md", "hello")
	applyPluginRequest(t, s, Request{Action: "add", Source: other, Targets: []string{"cursor"}})
	loader := filepath.Join(s.StateDir, "skillshare_rex.lua")
	if err := os.Remove(loader); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(loader, 0755); err != nil {
		t.Fatal(err)
	}
	req := Request{Action: "sync"}
	p, err := s.Preview(context.Background(), req)
	if err != nil || p.Blocked || p.Changes[0].Action != "install" {
		t.Fatalf("preview: %+v %v", p, err)
	}
	result, err := s.applyPlan(context.Background(), req, p)
	if err == nil || result == nil || len(result.Results) != 2 || result.Results[0].Target != "rex" || result.Results[0].Status != "failed" || result.Results[1].Target != "cursor" || result.Results[1].Status != "unchanged" {
		t.Fatalf("results = %+v, error = %v", result, err)
	}
}

func TestRexSharedInitRestoredAfterOtherMachineRemoves(t *testing.T) {
	shared := t.TempDir()
	init := filepath.Join(shared, "init.lua")
	t.Setenv("REX_CONFIG", init)
	machines := make([]*Service, 2)
	for i, name := range []string{"a", "b"} {
		home := filepath.Join(t.TempDir(), name)
		s := &Service{ConfigPath: filepath.Join(home, "config.yaml"), StateDir: filepath.Join(home, "state")}
		s.Run = func(_ context.Context, _ string, _ []string, _ string, args ...string) ([]byte, error) {
			if args[0] == "version" {
				return []byte(`{"rex_version":"1"}`), nil
			}
			return []byte(`{}`), nil
		}
		source := rexFixture(t)
		applyPluginRequest(t, s, Request{Action: "add", Source: source, Targets: []string{"rex"}})
		machines[i] = s
	}
	applyPluginRequest(t, machines[0], Request{Action: "remove", Name: "acme.test"})
	applyPluginRequest(t, machines[1], Request{Action: "sync"})
	data, err := os.ReadFile(init)
	if err != nil || rexLineIndex(string(data)) < 0 {
		t.Fatalf("shared init = %q, %v", data, err)
	}
	data, err = os.ReadFile(filepath.Join(machines[1].StateDir, "skillshare_rex.lua"))
	if err != nil || !strings.Contains(string(data), "acme.test") {
		t.Fatalf("B loader = %q, %v", data, err)
	}
	root, _, err := machines[1].localRoot("rex")
	if err != nil {
		t.Fatal(err)
	}
	rec, _, err := rexReadRecord(root)
	if err != nil || !rec.InsertedLine {
		t.Fatalf("B record = %+v, %v", rec, err)
	}
}

func TestRexInstallAfterShebangWithoutNewline(t *testing.T) {
	s, init, _ := rexRecordTestService(t)
	if err := os.WriteFile(init, []byte("#!/usr/bin/env rex"), 0644); err != nil {
		t.Fatal(err)
	}
	applyPluginRequest(t, s, Request{Action: "add", Source: rexFixture(t), Targets: []string{"rex"}})
	data, err := os.ReadFile(init)
	if err != nil || string(data) != "#!/usr/bin/env rex\n"+rexLine {
		t.Fatalf("init = %q, %v", data, err)
	}
}

func TestRexRecordVersions(t *testing.T) {
	s, _, record := rexRecordTestService(t)
	applyPluginRequest(t, s, Request{Action: "add", Source: rexFixture(t), Targets: []string{"rex"}})
	data, err := os.ReadFile(record)
	if err != nil || !strings.Contains(string(data), `"version":1`) {
		t.Errorf("record = %q, %v", data, err)
	}
	root, _, err := s.localRoot("rex")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		data string
		bad  bool
	}{{`{"inserted_line":true}`, true}, {`{"version":1}`, false}, {`{"version":2}`, true}, {`{"version":0}`, true}} {
		if err := os.WriteFile(record, []byte(tc.data), 0644); err != nil {
			t.Fatal(err)
		}
		_, _, err := rexReadRecord(root)
		if tc.bad && (err == nil || !strings.Contains(err.Error(), record)) || !tc.bad && err != nil {
			t.Errorf("record %s: %v", tc.data, err)
		}
	}
}

func TestRexLineTerminatesBeforeParenthesis(t *testing.T) {
	got, err := rexInsertLine("(function() end)()\n")
	if err != nil || !strings.Contains(got, "); -- skillshare:rex\n(") {
		t.Fatalf("init = %q, %v", got, err)
	}
}

func TestRexPackageName(t *testing.T) {
	for _, catalog := range []bool{false, true} {
		root := rexFixture(t)
		if catalog {
			writePluginFile(t, root, ".claude-plugin/marketplace.json", `{"name":"market","plugins":[{"name":"foo","source":"./"}]}`)
		} else {
			writePluginFile(t, root, ".claude-plugin/plugin.json", `{"name":"foo"}`)
		}
		d, err := discoverRoot(root, root)
		if err != nil || len(d.Candidates) != 1 || d.Candidates[0].Name != "foo" || d.Candidates[0].TargetInfo["rex"].Problem != "" {
			t.Errorf("catalog %t: %+v, %v", catalog, d, err)
			continue
		}
		s, _, _ := rexRecordTestService(t)
		applyPluginRequest(t, s, Request{Action: "add", Source: root, Targets: []string{"rex"}})
		dir, _, _ := s.localRoot("rex")
		entry, err := rexReadEntry(filepath.Join(dir, "foo"), root, "")
		if err != nil || entry.ID != "acme.test" {
			t.Fatalf("entry = %+v, %v", entry, err)
		}
	}
}

func TestRexAdoptionRequiresSetup(t *testing.T) {
	for _, file := range []string{"lua/foo.lua", "rex/lua/foo/init.lua", "init.lua"} {
		root := t.TempDir()
		writePluginFile(t, root, file, "return {}")
		if _, err := discoverRoot(root, "owner/foo"); err == nil {
			t.Errorf("adopted %s without setup", file)
		}
	}
}

func TestRexTreeLink(t *testing.T) {
	root := t.TempDir()
	writePluginFile(t, root, "lua/foo.lua", "return {setup=function() end}")
	for _, suffix := range []string{"main", "main/subdir"} {
		m, err := rexAdopt(root, "https://github.com/owner/foo.rex/tree/"+suffix, "")
		if err != nil || m.ID != "owner.foo" {
			t.Errorf("adopt = %+v, %v", m, err)
		}
	}
}

func TestRexRootInit(t *testing.T) {
	root := t.TempDir()
	writePluginFile(t, root, "init.lua", "return {setup=function() end}")
	e, err := rexReadEntry(root, "owner/foo", "")
	if err != nil {
		t.Fatal(err)
	}
	want := "dofile(" + rexLuaQuote(filepath.ToSlash(filepath.Join(root, "init.lua"))) + ").setup(rexd.plugin.options)"
	if loader := rexLoader([]rexEntry{e}, true); !strings.Contains(loader, want) {
		t.Fatal(loader)
	}
}

func TestRexAPIRevision(t *testing.T) {
	for _, action := range []string{"install", "update"} {
		s, _, _ := rexRecordTestService(t)
		root := rexFixture(t)
		writePluginFile(t, root, "rex-plugin.toml", "id = \"acme.test\"\nconfig = \"rex/config.lua\"\nrex_api = 65\n")
		s.Run = func(_ context.Context, _ string, _ []string, _ string, args ...string) ([]byte, error) {
			if args[0] != "version" {
				t.Errorf("unexpected probe: %v", args)
			}
			return []byte(`{"api_revision":64}`), nil
		}
		err := s.applyRex(context.Background(), Change{Target: "rex", Action: action}, Binding{ID: "acme.test"}, root)
		if err == nil || !strings.Contains(err.Error(), "65") || !strings.Contains(err.Error(), "64") || !strings.Contains(strings.ToLower(err.Error()), "update rex") {
			t.Errorf("%s: %v", action, err)
		}
	}
}

func TestRexCompatibleAPI(t *testing.T) {
	for _, version := range []string{`{"api_revision":64}`, `{"api_revision":65}`, `{"rex_version":"1"}`} {
		s, _, _ := rexRecordTestService(t)
		probed := false
		s.Run = func(_ context.Context, _ string, _ []string, _ string, args ...string) ([]byte, error) {
			if args[0] == "version" {
				return []byte(version), nil
			}
			probed = args[0] == "config" && args[1] == "check"
			return []byte(`{}`), nil
		}
		entry := rexEntry{rexManifest: rexManifest{ID: "acme.test", Config: "config.lua", API: 64}, Dir: t.TempDir()}
		if err := s.rexProbe(context.Background(), "rex", entry); err != nil || !probed {
			t.Errorf("version %s: probed = %t, error = %v", version, probed, err)
		}
	}
}

func TestRexInitMarker(t *testing.T) {
	root := t.TempDir()
	writePluginFile(t, root, ".skillshare-rex-init.json", "{}")
	if _, exists, err := rexReadRecord(root); exists || err != nil {
		t.Fatalf("read ownership marker as init record: %v, %v", exists, err)
	}
}

func TestRexSelectedSetup(t *testing.T) {
	for _, tc := range []struct {
		file, body string
		want       bool
	}{
		{"init.lua", "-- setup = function() end", false},
		{"lua/bell.lua", "return {} -- M.setup()", false},
		{"lua/bell.lua", "return {}", false},
		{"lua/bell.lua", "function M.setup() end", true},
		{"lua/bell.lua", "M.setup = function() end", true},
		{"lua/bell.lua", "local function setup() end", true},
		{"lua/bell/init.lua", "return require('bell.impl')", true},
		{"bell.lua", "return {setup=function() end}", true},
	} {
		t.Run(tc.file, func(t *testing.T) {
			root := t.TempDir()
			writePluginFile(t, root, tc.file, tc.body)
			if strings.HasPrefix(tc.file, "lua/") {
				writePluginFile(t, root, "lua/other.lua", "function M.setup() end")
			}
			if tc.file == "lua/bell/init.lua" {
				writePluginFile(t, root, "lua/bell/impl.lua", "function M.setup() end")
			}
			m, err := rexAdopt(root, "owner/bell", "")
			if (err == nil) != tc.want {
				t.Fatalf("%q: %+v, %v", tc.body, m, err)
			}
			if tc.file == "bell.lua" {
				if m.Main != "bell" || m.LuaDir != root {
					t.Fatal(m)
				}
				writePluginFile(t, root, "other.lua", "return {}")
				if _, err := rexAdopt(root, "owner/bell", ""); err == nil {
					t.Fatal("adopted ambiguous files")
				}
			}
		})
	}
}

func TestRexHerdrDiscovery(t *testing.T) {
	root := t.TempDir()
	writePluginFile(t, root, "mods/acme.test/main.js", "// mod")
	writePluginFile(t, root, "mods/other/main.js", "// mod")
	writePluginFile(t, root, "c.lua", "return {setup=function() end}")
	const valid = "id = \"acme.test\"\nname = \"T\"\nversion = \"1\"\nconfig = \"c.lua\"\n"
	const refused = valid + "[[build]]\nrun = [\"make\"]\n"
	for _, manifest := range []string{valid, "invalid", refused} {
		writePluginFile(t, root, "rex-plugin.toml", manifest)
		d, err := discoverRoot(root, "owner/multi")
		if err != nil {
			t.Error(err)
			continue
		}
		if len(d.Candidates) != 2 {
			t.Errorf("candidates: %+v", d.Candidates)
		}
		for _, name := range []string{"acme.test", "other"} {
			c, err := updateCandidate(d, name, "herdr-app")
			if err != nil || c.pathFor("herdr-app") != "mods/"+name {
				t.Errorf("%s: %+v %v", name, c, err)
			}
		}
		c, err := updateCandidate(d, "acme.test", "rex")
		if (err == nil) != (manifest == valid) || manifest == valid && c.pathFor("rex") != "." {
			t.Errorf("rex: %+v %v", c, err)
		}
		if manifest == refused {
			info := c.TargetInfo["rex"]
			if info.ProblemKey != "plugins.problem.rexScripts" || info.Problem == "" {
				t.Errorf("missing Rex refusal: %+v", info)
			}
			s, _, _ := rexRecordTestService(t)
			home := t.TempDir()
			t.Setenv("HERDR_APP_HOME", home)
			applyPluginRequest(t, s, Request{Action: "add", Plugin: "acme.test", Source: root, Targets: []string{"herdr-app"}})
			if got, err := os.ReadFile(filepath.Join(home, "mods/acme.test/main.js")); err != nil || string(got) != "// mod" {
				t.Errorf("installed mod = %q, %v", got, err)
			}
		}
	}
}

func TestRexGitHubRootInitVersion(t *testing.T) {
	repo := t.TempDir()
	writePluginFile(t, repo, "init.lua", "return {setup=function() end}")
	for _, a := range [][]string{{"init", "-q"}, {"add", "."}, {"-c", "user.email=a@b", "-c", "user.name=a", "commit", "-qm", "x"}} {
		c := exec.Command("git", a...)
		c.Dir = repo
		if o, err := c.CombinedOutput(); err != nil {
			t.Fatal(string(o))
		}
	}
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "url.file://"+repo+".insteadOf")
	t.Setenv("GIT_CONFIG_VALUE_0", "https://github.com/acme/top.git")
	d, err := DiscoverOptions(context.Background(), "https://github.com/acme/top.git", "", "")
	if err != nil {
		t.Fatal(err)
	}
	got := d.Candidates[0].TargetInfo["rex"].Version
	if len(d.Commit) < 7 || got != d.Commit[:7] {
		t.Fatalf("discovered version = %q, commit %q", got, d.Commit)
	}
}

func TestRexHerdrSameNameLifecycle(t *testing.T) {
	s, _, record := rexRecordTestService(t)
	home := t.TempDir()
	t.Setenv("HERDR_APP_HOME", home)
	root := t.TempDir()
	writePluginFile(t, root, "rex-plugin.toml", "id = \"acme.test\"\nname = \"T\"\nversion = \"1\"\nconfig = \"c.lua\"\n")
	writePluginFile(t, root, "c.lua", "-- first")
	writePluginFile(t, root, "mods/acme.test/main.js", "// first")
	applyPluginRequest(t, s, Request{Action: "add", Source: root, Targets: []string{"rex", "herdr-app"}})
	writePluginFile(t, root, "c.lua", "-- second")
	writePluginFile(t, root, "mods/acme.test/main.js", "// second")
	applyPluginRequest(t, s, Request{Action: "update", Name: "acme.test"})
	for path, want := range map[string]string{
		filepath.Join(home, "mods/acme.test/main.js"):             "// second",
		filepath.Join(filepath.Dir(record), "acme.test", "c.lua"): "-- second",
	} {
		if got, err := os.ReadFile(path); err != nil || string(got) != want {
			t.Errorf("%s: %q, %v", path, got, err)
		}
	}
}
