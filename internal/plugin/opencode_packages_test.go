package plugin

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func openCodePackageService(t *testing.T, version *string) *Service {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	for _, key := range []string{"OPENCODE_CONFIG", "OPENCODE_CONFIG_DIR", "OPENCODE_CONFIG_CONTENT"} {
		t.Setenv(key, "")
	}
	return &Service{ConfigPath: filepath.Join(home, "config.yaml"), StateDir: filepath.Join(home, "state"), Run: func(_ context.Context, _ string, _ []string, bin string, args ...string) ([]byte, error) {
		if bin != "opencode" || len(args) != 1 || args[0] != "--version" {
			return nil, fmt.Errorf("unexpected command %s %v", bin, args)
		}
		return []byte(*version), nil
	}}
}

func TestOpenCodeDirectoryPackageLifecycle(t *testing.T) {
	version := "2.3.0"
	s := openCodePackageService(t, &version)
	source := t.TempDir()
	manifest := `{"name":"kata-native-agent-hooks","type":"module","exports":"./index.js","dependencies":{"@opencode/plugin":"^2.0.0"},"kata":{"api":"v2"}}`
	writePluginFile(t, source, "package.json", manifest)
	writePluginFile(t, source, "index.js", "export default {}")
	add := Request{Action: "add", Name: "native", Source: source, Targets: []string{"opencode"}, Entry: "index.js"}
	p, err := s.Preview(context.Background(), add)
	if err != nil || p.Blocked {
		t.Fatalf("%+v %v", p, err)
	}
	id := p.Changes[0].ID
	if filepath.Base(openCodeImportPath(id)) != "content" {
		t.Fatalf("not directory: %s", id)
	}
	applyPluginRequest(t, s, add)
	root := openCodeImportPath(id)
	if b, err := os.ReadFile(filepath.Join(root, "package.json")); err != nil || string(b) != manifest {
		t.Fatalf("manifest lost: %s %v", b, err)
	}
	for i := 0; i < 2; i++ {
		p, err = s.Preview(context.Background(), Request{Action: "sync"})
		if err != nil || p.Blocked || len(p.Changes) != 1 || p.Changes[0].Action != "noop" {
			t.Fatalf("not noop: %+v %v", p, err)
		}
		applyPluginRequest(t, s, Request{Action: "sync"})
	}
	writePluginFile(t, source, "index.js", "export default { changed: true }")
	applyPluginRequest(t, s, Request{Action: "update", Name: "native", Targets: []string{"opencode"}})
	if b, err := os.ReadFile(filepath.Join(root, "index.js")); err != nil || !strings.Contains(string(b), "changed") {
		t.Fatalf("not updated: %s %v", b, err)
	}
	// Removal unregisters the plugin but retains reviewed snapshots, as for v1.
	snapshotUnchanged := unchanged(t, filepath.Join(root, "package.json"), filepath.Join(root, "index.js"))
	applyPluginRequest(t, s, Request{Action: "remove", Name: "native"})
	h := s.host(context.Background(), "opencode")
	if h.Error != "" || len(h.Installed) != 0 {
		t.Fatalf("%+v", h)
	}
	snapshotUnchanged()
}

func TestOpenCodeDirectoryImportAndFlatRefusal(t *testing.T) {
	for _, tt := range []struct{ scope, id string }{{"global", ""}, {"project", "./plugins/demo"}, {"account", "../native/demo"}} {
		t.Run(tt.scope, func(t *testing.T) {
			version := "2.3.0"
			s := openCodePackageService(t, &version)
			target := "opencode"
			if tt.scope == "project" {
				s.ProjectRoot = t.TempDir()
			}
			if tt.scope == "account" {
				target = "opencode-work"
				s.Accounts = map[string]Account{target: {Agent: "opencode", Dir: t.TempDir()}}
			}
			file, err := s.openCodeConfigPath(target)
			if err != nil {
				t.Fatal(err)
			}
			source := t.TempDir()
			id := fileURL(source)
			if tt.id != "" {
				id = tt.id
				source = filepath.Clean(filepath.Join(filepath.Dir(file), filepath.FromSlash(id)))
			}
			writePluginFile(t, source, "package.json", `{"name":"demo","exports":"./index.js","dependencies":{"@opencode/plugin":"^2.0.0"}}`)
			writePluginFile(t, source, "index.js", "export default {}")
			writePluginFile(t, filepath.Dir(file), filepath.Base(file), `{"plugins":["`+id+`"]}`)
			matches, err := s.importMatchesRecipe(context.Background(), target, Installed{ID: id}, declaration{Source: source, Plugin: "demo"})
			if err != nil || !matches {
				t.Fatalf("directory identity: %v %v", matches, err)
			}
			applyPluginRequest(t, s, Request{Action: "import", Name: "native", From: target, Plugin: id})
			applyPluginRequest(t, s, Request{Action: "sync"})
			data, err := os.ReadFile(file)
			if err != nil || !strings.Contains(string(data), id) {
				t.Fatalf("registration spelling changed: %s %v", data, err)
			}
			p, err := s.Preview(context.Background(), Request{Action: "update", Name: "native", Targets: []string{target}})
			if err != nil || len(p.Changes) != 1 || p.Changes[0].Action != "skip" {
				t.Fatalf("local update must not install dependencies: %+v %v", p, err)
			}
			applyPluginRequest(t, s, Request{Action: "remove", Name: "native"})
			if _, err := os.Stat(filepath.Join(source, "index.js")); err != nil {
				t.Fatal("import removed original package", err)
			}
			flat := id + "/index.js"
			writePluginFile(t, filepath.Dir(file), filepath.Base(file), `{"plugins":["`+flat+`"]}`)
			p, err = s.Preview(context.Background(), Request{Action: "import", Name: "flat", From: target, Plugin: flat})
			if err != nil || !p.Blocked {
				t.Fatalf("flat import accepted: %+v %v", p, err)
			}
		})
	}
}

func TestOpenCodeVersionChangesInvalidatePreview(t *testing.T) {
	version := "1.18.31"
	s := openCodePackageService(t, &version)
	source := t.TempDir()
	writePluginFile(t, source, "package.json", `{"name":"demo","main":"index.js","dependencies":{"@opencode-ai/plugin":"1"}}`)
	writePluginFile(t, source, "index.js", "export const Demo = async () => ({})")
	add := Request{Action: "add", Source: source, Targets: []string{"opencode"}}
	p, err := s.Preview(context.Background(), add)
	if err != nil || p.Blocked {
		t.Fatalf("%+v %v", p, err)
	}
	if !strings.HasSuffix(p.Changes[0].ID, "/index.js") {
		t.Fatal(p.Changes[0].ID)
	}
	version = "2.3.0"
	if _, err := s.Apply(context.Background(), add, p.Revision); err == nil {
		t.Fatal("runtime change accepted")
	}
}

func TestOpenCodeDirectoryRejectsEscapingEntry(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "entry.js")
	writePluginFile(t, filepath.Dir(outside), filepath.Base(outside), "export default {}")
	writePluginFile(t, root, "package.json", `{"name":"demo","exports":"./index.js"}`)
	if err := os.Symlink(outside, filepath.Join(root, "index.js")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, ok := openCodeImportRoot(fileURL(root), ""); ok {
		t.Fatal("escaping directory import accepted")
	}
}

// Hooks registers its own v2 packages in the array plugins reads.
func TestOpenCodeInventoryLeavesHookPackagesToHooks(t *testing.T) {
	version := "2.3.0"
	s := openCodePackageService(t, &version)
	file, err := s.openCodeConfigPath("opencode")
	if err != nil {
		t.Fatal(err)
	}
	hook := filepath.Join(filepath.Dir(file), "plugins", "skillshare-guard")
	writePluginFile(t, hook, "package.json", `{"name":"skillshare-guard","exports":"./index.ts"}`)
	writePluginFile(t, hook, "index.ts", "export default {}")
	writePluginFile(t, filepath.Dir(file), filepath.Base(file), `{"plugins":["`+fileURL(hook)+`","other"]}`)
	h := s.host(context.Background(), "opencode")
	if h.Error != "" || len(h.Installed) != 1 || h.Installed[0].ID != "other" {
		t.Fatalf("%+v", h)
	}
}

func TestOpenCodeV2BlocksSourceWithoutLoaderEntry(t *testing.T) {
	version := "2.3.0"
	s := openCodePackageService(t, &version)
	source := t.TempDir()
	writePluginFile(t, source, "package.json", `{"name":"demo","main":"plugins/demo.js","dependencies":{"@opencode-ai/plugin":"1"}}`)
	writePluginFile(t, source, "plugins/demo.js", "export const Demo = async () => ({})")
	p, err := s.Preview(context.Background(), Request{Action: "add", Name: "flat", Source: source, Targets: []string{"opencode"}})
	if err != nil || !p.Blocked || len(p.Changes) != 1 || p.Changes[0].Action != "blocked" {
		t.Fatalf("%+v %v", p, err)
	}
}

// OpenCode reports a configured package as not configured until it has loaded the folder's
// plugins (anomalyco/opencode#54654), so the update runs again once the load had time.
func TestOpenCodeImportedUpdateWaitsForOpenCodeToLoadItsPlugins(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	wait := openCodeLoadWait
	openCodeLoadWait = 0
	t.Cleanup(func() { openCodeLoadWait = wait })
	notLoaded := agentError{cause: errOpenCodeNotLoaded, key: "plugins.error.opencodeNotLoaded", message: "not loaded"}
	for _, tt := range []struct {
		name    string
		fails   int
		failure error
		updates int
		key     string
	}{
		{"loads in time", 2, notLoaded, 3, ""},
		{"never loads", 99, notLoaded, 1 + openCodeLoadRetries, "plugins.error.opencodeNotLoaded"},
		{"other failure", 99, agentError{key: "plugins.error.commandFailed", message: "failed"}, 1, "plugins.error.commandFailed"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			updates := 0
			s := &Service{Run: func(_ context.Context, _ string, _ []string, _ string, args ...string) ([]byte, error) {
				switch strings.Join(args, " ") {
				case "--version":
					return []byte("2.4.1"), nil
				case "plugin update demo-pkg":
					if updates++; updates <= tt.fails {
						return nil, tt.failure
					}
					return nil, nil
				}
				return nil, fmt.Errorf("unexpected command %v", args)
			}}
			err := s.applyOpenCode(context.Background(), Change{Action: "update", Target: "opencode"}, Binding{ID: "demo-pkg"})
			if key, _ := ErrorKey(err); key != tt.key || (err == nil) != (tt.key == "") || updates != tt.updates {
				t.Fatalf("err = %v (key %q), updates = %d; want key %q after %d updates", err, key, updates, tt.key, tt.updates)
			}
		})
	}
}

// OpenCode's shared background server keeps the folder it was started with, so an account's
// update goes to a server of its own, and that server is gone afterwards.
func TestOpenCodeAccountUpdateUsesItsOwnServer(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake opencode is a shell script")
	}
	t.Setenv("HOME", t.TempDir())
	t.Setenv("OPENCODE_PASSWORD", "the user's own")
	wait := openCodeLoadWait
	openCodeLoadWait = 0
	t.Cleanup(func() { openCodeLoadWait = wait })
	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	writePluginFile(t, dir, "opencode", `#!/bin/sh
say() { echo "$* $OPENCODE_CONFIG_DIR" >> "`+log+`"; }
[ "$1" = --version ] && { echo "opencode v2.7.0"; exit 0; }
if [ "$1" = serve ]; then
	say "$@"
	echo "{\"url\":\"http://127.0.0.1:1/$OPENCODE_SERVER_PASSWORD\"}"
	cat > /dev/null
	say stopped
	exit 0
fi
[ "$4" = "http://127.0.0.1:1/$OPENCODE_PASSWORD" ] || { say "wrong server $4"; exit 1; }
say "$1 $2 $3 $5"
[ "$(grep -c "^plugin update" "`+log+`")" -gt 1 ] || { echo "Plugin is not configured: $5" >&2; exit 1; }
`)
	bin := filepath.Join(dir, "opencode")
	if err := os.Chmod(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	s := &Service{Accounts: map[string]Account{"opencode-work": {Agent: "opencode", Dir: "/work", CLI: bin}}}
	if err := s.applyOpenCode(context.Background(), Change{Action: "update", Target: "opencode-work"}, Binding{ID: "demo-pkg"}); err != nil {
		t.Error(err)
	}
	got, _ := os.ReadFile(log)
	want := "serve --stdio --port 0 /work\nplugin update --server demo-pkg /work\nplugin update --server demo-pkg /work\nstopped /work\n"
	if string(got) != want {
		t.Errorf("opencode ran:\n%s\nwant:\n%s", got, want)
	}
}

// A cli that is a script leaves the real server holding its output when it is killed.
func TestOpenCodeAccountUpdateCancelledWhileTheServerStarts(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake opencode is a shell script")
	}
	dir := t.TempDir()
	writePluginFile(t, dir, "opencode", "#!/bin/sh\nsleep 20\necho\n")
	bin := filepath.Join(dir, "opencode")
	if err := os.Chmod(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, _, err := startOpenCodeServer(ctx, dir, nil, bin)
	if key, _ := ErrorKey(err); key != "plugins.error.timeout" || time.Since(start) > 10*time.Second {
		t.Errorf("err = %v (key %q) after %s, want plugins.error.timeout soon", err, key, time.Since(start))
	}
}

// Stopped while waiting for OpenCode, the update still names why it did not finish.
func TestOpenCodeImportedUpdateCancelledWhileWaitingKeepsItsReason(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	ctx, cancel := context.WithCancel(context.Background())
	s := &Service{Run: func(_ context.Context, _ string, _ []string, _ string, args ...string) ([]byte, error) {
		if args[0] == "--version" {
			return []byte("2.4.1"), nil
		}
		cancel()
		return nil, agentError{cause: errOpenCodeNotLoaded, key: "plugins.error.opencodeNotLoaded", message: "not loaded"}
	}}
	err := s.applyOpenCode(ctx, Change{Action: "update", Target: "opencode"}, Binding{ID: "demo-pkg"})
	if key, _ := ErrorKey(err); key != "plugins.error.opencodeNotLoaded" {
		t.Fatalf("err = %v (key %q), want plugins.error.opencodeNotLoaded", err, key)
	}
}

func TestOpenCodeJSONCCommentsBeforeTopLevelKeys(t *testing.T) {
	for _, tt := range []struct {
		name      string
		content   string
		wantCount int
	}{
		{
			name: "line comments before multiple top-level keys",
			content: `{
  // a
  "update": "notify",
  // b
  "x": 1
}`,
			wantCount: 0,
		},
		{
			name: "block comments before multiple top-level keys",
			content: `{
  /* a */
  "update": "notify",
  /* b */
  "plugins": ["demo-pkg"]
}`,
			wantCount: 1,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			version := "2.4.2"
			s := openCodePackageService(t, &version)
			file := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "opencode", "opencode.jsonc")
			writePluginFile(t, filepath.Dir(file), filepath.Base(file), tt.content)
			h := s.host(context.Background(), "opencode")
			if h.Error != "" || len(h.Installed) != tt.wantCount {
				t.Fatalf("unexpected host state: %+v", h)
			}
		})
	}
}
