//go:build !online

package integration

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

func doctorCheckNamed(t *testing.T, out doctorJSON, name string) doctorJSONCheck {
	t.Helper()
	for _, c := range out.Checks {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("doctor has no %q check: %+v", name, out.Checks)
	return doctorJSONCheck{}
}

func TestDoctor_JSON_UnconfiguredResourcesAreInfo(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")

	out := parseDoctorJSON(t, sb.RunCLI("doctor", "--json").Stdout)

	for _, name := range []string{"mcp", "hooks", "plugins"} {
		if c := doctorCheckNamed(t, out, name); c.Status != "info" {
			t.Errorf("%s: want info when nothing is configured, got %+v", name, c)
		}
	}
}

func TestDoctor_JSON_MCPMissingVariableIsError(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nmcp:\n  targets: [claude]\n  servers:\n    local:\n      command: sh\n      env:\n        API_KEY: {fromEnv: SKILLSHARE_DOCTOR_TOKEN}\n")

	out := parseDoctorJSON(t, sb.RunCLI("doctor", "--json").Stdout)

	c := doctorCheckNamed(t, out, "mcp")
	if c.Status != "error" || !strings.Contains(strings.Join(c.Details, "\n"), "local") {
		t.Fatalf("want an MCP error naming the server, got %+v", c)
	}
}

// A server removed from the config stays in the Agent's file, and still starts, until a sync.
func TestDoctor_MCPPendingRemovalIsWarning(t *testing.T) {
	const wiki = "    wiki:\n      url: https://example.com/wiki\n"
	for _, test := range []struct {
		name, servers, synced string
	}{
		{"one of two", wiki, "pass"},
		{"the last one", "", "info"},
	} {
		t.Run(test.name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nmcp:\n  targets: [claude]\n  servers:\n    docs:\n      url: https://example.com/mcp\n" + test.servers)
			sb.RunCLI("sync", "mcp", "-g").AssertSuccess(t)
			sb.RunCLI("mcp", "remove", "docs", "--no-tui", "-g").AssertSuccess(t)

			r := sb.RunCLI("doctor", "-g")
			r.AssertSuccess(t)
			r.AssertOutputContains(t, "docs → claude: not synced yet; the next sync removes it from this Agent")
			r.AssertOutputContains(t, "skillshare sync mcp")
			r.AssertOutputNotContains(t, "skillshare mcp check")

			out := parseDoctorJSON(t, sb.RunCLI("doctor", "--json", "-g").Stdout)
			c := doctorCheckNamed(t, out, "mcp")
			if c.Status != "warning" || strings.Join(c.Details, "\n") != "docs → claude: not synced yet; the next sync removes it from this Agent" {
				t.Errorf("want one MCP warning naming the removed server, got %+v", c)
			}

			sb.RunCLI("sync", "mcp", "-g").AssertSuccess(t)
			out = parseDoctorJSON(t, sb.RunCLI("doctor", "--json", "-g").Stdout)
			if c := doctorCheckNamed(t, out, "mcp"); c.Status != test.synced {
				t.Errorf("after the sync want %s, got %+v", test.synced, c)
			}
		})
	}
}

func TestDoctor_JSON_MCPRemovedServerEditedInAgentIsError(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nmcp:\n  targets: [claude]\n  servers:\n    docs:\n      url: https://example.com/mcp\n")
	sb.RunCLI("sync", "mcp", "-g").AssertSuccess(t)
	sb.RunCLI("mcp", "remove", "docs", "--no-tui", "-g").AssertSuccess(t)
	sb.WriteFile(filepath.Join(sb.Home, ".claude.json"), `{"mcpServers":{"docs":{"type":"http","url":"https://changed.example/mcp"}}}`)

	r := sb.RunCLI("doctor", "--json", "-g")

	r.AssertExitCode(t, 1)
	c := doctorCheckNamed(t, parseDoctorJSON(t, r.Stdout), "mcp")
	if c.Status != "error" || !strings.Contains(strings.Join(c.Details, "\n"), "docs → claude: Agent configuration changed") {
		t.Fatalf("want the conflict that blocks the removal as an error, got %+v", c)
	}
}

func TestDoctor_JSON_MCPPendingRemovalInProjects(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	const servers = "  targets: [claude]\n  servers:\n    docs:\n      url: https://example.com/mcp\n"

	projectRoot := sb.SetupProjectDir("claude")
	sb.WriteFile(filepath.Join(projectRoot, ".skillshare", "config.yaml"), "targets:\n  - claude\nmcp:\n"+servers)
	sb.RunCLIInDir(projectRoot, "sync", "mcp", "-p").AssertSuccess(t)
	sb.RunCLIInDir(projectRoot, "mcp", "remove", "docs", "--no-tui", "-p").AssertSuccess(t)
	c := doctorCheckNamed(t, parseDoctorJSON(t, sb.RunCLIInDir(projectRoot, "doctor", "--json", "-p").Stdout), "mcp")
	if c.Status != "warning" || strings.Join(c.Details, "\n") != "docs → claude: not synced yet; the next sync removes it from this Agent" {
		t.Errorf("project mode: want a warning naming the removed server, got %+v", c)
	}

	// The same name stays in the global list, so the row has to name the project.
	root := filepath.Join(sb.Home, "work", "app")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	config := "source: " + sb.SourcePath + "\ntargets: {}\nmcp:\n" + servers + "  projects:\n    ~/work/app:\n      servers:"
	sb.WriteConfig(config + "\n        docs:\n          url: https://example.com/app-docs\n")
	sb.RunCLI("sync", "mcp", "-g").AssertSuccess(t)
	sb.WriteConfig(config + " {}\n")
	c = doctorCheckNamed(t, parseDoctorJSON(t, sb.RunCLI("doctor", "--json", "-g").Stdout), "mcp")
	if c.Status != "warning" || strings.Join(c.Details, "\n") != "docs (project ~/work/app) → claude: not synced yet; the next sync removes it from this Agent" {
		t.Errorf("mcp.projects: want a warning naming the server and its project, got %+v", c)
	}
}

func TestDoctor_JSON_HooksPendingSyncIsWarning(t *testing.T) {
	sb := newHooksSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	sb.RunCLI("hooks", "add", "bash-log", "--file", writeHooksEntry(t, sb), "-g").AssertSuccess(t)

	out := parseDoctorJSON(t, sb.RunCLI("doctor", "--json").Stdout)

	c := doctorCheckNamed(t, out, "hooks")
	if c.Status != "warning" || !strings.Contains(strings.Join(c.Details, "\n"), "bash-log") {
		t.Fatalf("want a hooks warning naming the unsynced entry, got %+v", c)
	}
}

func TestDoctor_JSON_GitHooksWithoutGitAreInactive(t *testing.T) {
	sb := newHooksSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	entry := filepath.Join(sb.Root, "git-entry.yaml")
	sb.WriteFile(entry, "bindings:\n  git:\n    commands:\n      check:\n        events: [pre-commit]\n        command: \"true\"\n")
	sb.RunCLI("hooks", "add", "git-check", "--file", entry, "-g").AssertSuccess(t)

	// An empty PATH makes Git unavailable to the doctor run only.
	out := parseDoctorJSON(t, sb.RunCLIEnv(map[string]string{"PATH": ""}, "doctor", "--json").Stdout)

	details := strings.Join(doctorCheckNamed(t, out, "hooks").Details, "\n")
	if !strings.Contains(details, "inactive: git not found") || strings.Contains(details, "not synced") {
		t.Fatalf("want Git reported as missing, not as an unsynced change, got %q", details)
	}
}

func TestDoctor_JSON_PluginMissingCLIIsWarning(t *testing.T) {
	for _, test := range []struct {
		name, binding, detail string
	}{
		{"source", "", "CLI is not installed"},
		{"legacy-import", "id: demo@team", "Import required on this machine"},
		{"second-machine-import", "imported: true", "Import required on this machine"},
	} {
		t.Run(test.name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			binding, schema := test.binding, ""
			if test.name == "second-machine-import" {
				schema = "  version: 2\n"
			}
			if test.name == "source" {
				source := filepath.Join(sb.Root, "plugin")
				sb.WriteFile(filepath.Join(source, ".codex-plugin", "plugin.json"), `{"name":"demo","version":"1.0.0"}`)
				binding = "source: " + source + "\n          plugin: demo"
				schema = "  version: 2\n"
			}
			sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  codex-x: {agent: codex, config_dir: ~/.codex-x, cli: no-such-codex-cli, skills: {enabled: false}}\nplugins:\n" + schema + "  packages:\n    demo:\n      bindings:\n        codex-x:\n          " + binding + "\n")
			before, _ := os.ReadFile(sb.ConfigPath)

			out := parseDoctorJSON(t, sb.RunCLI("doctor", "--json").Stdout)

			c := doctorCheckNamed(t, out, "plugins")
			details := strings.Join(c.Details, "\n")
			if c.Status != "warning" || !strings.Contains(details, "demo") || !strings.Contains(details, test.detail) {
				t.Fatalf("want a plugins warning naming the unavailable local package and %q, got %+v", test.detail, c)
			}
			after, _ := os.ReadFile(sb.ConfigPath)
			if string(before) != string(after) {
				t.Fatal("doctor changed shared plugin intent")
			}
		})
	}
}

// The dashboard streams doctor; the plugin check calls native CLIs, so it streams
// as pending and its result follows the faster checks after it, while the full
// result keeps it in place.
func TestDoctor_JSON_StreamDefersPluginCheck(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	source := filepath.Join(sb.Root, "plugin")
	sb.WriteFile(filepath.Join(source, ".codex-plugin", "plugin.json"), `{"name":"demo","version":"1.0.0"}`)
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets:\n  codex-x: {agent: codex, config_dir: ~/.codex-x, cli: no-such-codex-cli, skills: {enabled: false}}\nplugins:\n  version: 2\n  packages:\n    demo:\n      bindings:\n        codex-x:\n          source: " + source + "\n          plugin: demo\n")

	stdout := sb.RunCLIEnv(map[string]string{"_SKILLSHARE_DOCTOR_STREAM": "1"}, "doctor", "--json").Stdout

	var streamed []string
	rest := stdout
	for strings.HasPrefix(rest, `{"check":`) {
		line, after, _ := strings.Cut(rest, "\n")
		var l struct{ Check doctorJSONCheck }
		if err := json.Unmarshal([]byte(line), &l); err != nil {
			t.Fatalf("bad check line %q: %v", line, err)
		}
		// Git status also runs in the background and may land between any two rows.
		if l.Check.Name != "git_status" {
			streamed = append(streamed, l.Check.Name+":"+l.Check.Status)
		}
		rest = after
	}
	var final []string
	for _, c := range parseDoctorJSON(t, rest).Checks {
		final = append(final, c.Name)
	}
	got := strings.Join(streamed, ",")
	if !strings.Contains(got, "hooks:info,plugins:pending,") || !strings.Contains(got, "plugins:warning") {
		t.Fatalf("streamed %s, want a pending plugins row right after hooks, then its result", got)
	}
	if !strings.Contains(strings.Join(final, ","), "hooks,plugins,backup") {
		t.Fatalf("result checks %v, want plugins kept between hooks and backup", final)
	}
}

func writeDoctorExtra(t *testing.T, sb *testutil.Sandbox, targetYAML string) (source, target string) {
	t.Helper()
	source = filepath.Join(filepath.Dir(sb.SourcePath), "extras", "rules")
	target = filepath.Join(sb.Home, ".claude", "rules")
	for _, dir := range []string{source, target} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(source, "coding.md"), []byte("# Coding"), 0644); err != nil {
		t.Fatal(err)
	}
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\nextras:\n  - name: rules\n    targets:\n      - path: " + target + "\n" + targetYAML)
	return source, target
}

func TestDoctor_JSON_ExtrasNotSyncedIsWarning(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	writeDoctorExtra(t, sb, "")

	out := parseDoctorJSON(t, sb.RunCLI("doctor", "--json").Stdout)

	c := doctorCheckNamed(t, out, "extras")
	if c.Status != "warning" || !strings.Contains(strings.Join(c.Details, "\n"), "out of sync") {
		t.Fatalf("want an extras drift warning, got %+v", c)
	}
}

func TestDoctor_JSON_ExtrasSyncedPasses(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	writeDoctorExtra(t, sb, "")
	sb.RunCLI("sync", "extras").AssertSuccess(t)

	out := parseDoctorJSON(t, sb.RunCLI("doctor", "--json").Stdout)

	if c := doctorCheckNamed(t, out, "extras"); c.Status != "pass" {
		t.Fatalf("want synced extras to pass, got %+v", c)
	}
}

func TestDoctor_JSON_ExtrasBrokenSymlinkIsError(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	source, target := writeDoctorExtra(t, sb, "")
	sb.RunCLI("sync", "extras").AssertSuccess(t)
	if err := os.Symlink(filepath.Join(source, "deleted.md"), filepath.Join(target, "deleted.md")); err != nil {
		t.Fatal(err)
	}

	out := parseDoctorJSON(t, sb.RunCLI("doctor", "--json").Stdout)

	c := doctorCheckNamed(t, out, "extras")
	if c.Status != "error" || !strings.Contains(strings.Join(c.Details, "\n"), "deleted.md") {
		t.Fatalf("want an extras error naming the broken link, got %+v", c)
	}
}

func TestDoctor_JSON_ExtrasInvalidModeIsError(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	writeDoctorExtra(t, sb, "        mode: mirror\n")

	out := parseDoctorJSON(t, sb.RunCLI("doctor", "--json").Stdout)

	c := doctorCheckNamed(t, out, "extras")
	if c.Status != "error" || !strings.Contains(strings.Join(c.Details, "\n"), "mirror") {
		t.Fatalf("want an extras error naming the invalid mode, got %+v", c)
	}
}

func TestDoctor_JSON_ProjectModeChecksMCP(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	projectRoot := sb.SetupProjectDir("claude")
	sb.WriteFile(filepath.Join(projectRoot, ".skillshare", "config.yaml"), "targets:\n  - claude\nmcp:\n  targets: [claude]\n  servers:\n    local:\n      command: no-such-mcp-binary\n")

	out := parseDoctorJSON(t, sb.RunCLIInDir(projectRoot, "doctor", "--json").Stdout)

	c := doctorCheckNamed(t, out, "mcp")
	if c.Status != "error" || !strings.Contains(strings.Join(c.Details, "\n"), "local") {
		t.Fatalf("want a project MCP error naming the server, got %+v", c)
	}
}

func TestDoctor_HooksNotConfiguredRunsNoGit(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the logging git stand-in is a shell script")
	}
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	bin := filepath.Join(sb.Home, "logbin")
	calls := filepath.Join(sb.Home, "git-calls.log")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git not installed")
	}
	script := "#!/bin/sh\necho \"$*\" >> " + calls + "\nexec " + realGit + " \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	sb.RunCLIEnv(map[string]string{"PATH": bin + string(os.PathListSeparator) + os.Getenv("PATH")}, "doctor", "--json")

	logged, _ := os.ReadFile(calls)
	if strings.Contains(string(logged), "hook") {
		t.Fatalf("doctor read Git hook settings with no hooks configured:\n%s", logged)
	}
}
