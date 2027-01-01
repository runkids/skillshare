//go:build !online

package integration

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

// runSandbox has a Claude account, plain claude, and a fake claude that prints what it gets.
func runSandbox(t *testing.T) (*testutil.Sandbox, map[string]string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake Agent is a shell script")
	}
	sb := testutil.NewSandbox(t)
	t.Cleanup(sb.Cleanup)
	bin := filepath.Join(sb.Home, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\necho \"dir=[$CLAUDE_CONFIG_DIR] key=[$ANTHROPIC_API_KEY] pwd=[$PWD]\"\nfor a in \"$@\"; do echo \"arg=[$a]\"; done\nexit 7\n"
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	app := filepath.Join(sb.Home, "app")
	if err := os.MkdirAll(app, 0o755); err != nil {
		t.Fatal(err)
	}
	sb.WriteConfig(`source: ` + sb.SourcePath + `
targets:
  claude: {}
  claude-work:
    agent: claude
    config_dir: ` + filepath.Join(sb.Home, ".claude-work") + `
    unset_env: [ANTHROPIC_API_KEY]
  opencode-work:
    agent: opencode
    config_dir: ` + filepath.Join(sb.Home, ".oc-work") + `
  windsurf:
    path: ` + filepath.Join(sb.Home, "windsurf") + `
    unset_env: [SOME_KEY]
  typo:
    agent: claude
    config_dir: ` + filepath.Join(sb.Home, ".claude-typo") + `
    unset_env: ["A=B"]
projects:
  ` + app + `:
    targets: [claude]
    skills: {}
`)
	return sb, map[string]string{"PATH": bin + ":/usr/bin:/bin", "ANTHROPIC_API_KEY": "sk-secret", "CLAUDE_CONFIG_DIR": "", "SKILLSHARE_OPENCODE_CLI": "no-opencode"}
}

func TestRun_ReplacesItselfWithTheAccountsAgent(t *testing.T) {
	sb, env := runSandbox(t)
	before, _ := os.ReadFile(sb.ConfigPath)
	legacy := filepath.Join(sb.Home, ".config", "skillshare", "backups", "old")
	if err := os.MkdirAll(legacy, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, dir := range map[string]string{"XDG_CONFIG_HOME": ".config", "XDG_DATA_HOME": "data", "XDG_STATE_HOME": "state"} {
		env[name] = filepath.Join(sb.Home, dir)
	}
	result := sb.RunCLIEnv(env, "run", "claude-work", "-p", "two words", "--dry-run", "--", "--json", "-g")
	result.AssertExitCode(t, 7) // the Agent's own exit code
	cwd, _ := os.Getwd()
	want := "dir=[" + filepath.Join(sb.Home, ".claude-work") + "] key=[] pwd=[" + cwd + "]\narg=[-p]\narg=[two words]\narg=[--dry-run]\narg=[--]\narg=[--json]\narg=[-g]\n"
	if result.Stdout != want || result.Stderr != "" {
		t.Errorf("stdout %q, stderr %q; want only the Agent's %q", result.Stdout, result.Stderr, want)
	}
	if after, _ := os.ReadFile(sb.ConfigPath); string(after) != string(before) {
		t.Errorf("run rewrote the config:\n%s", after)
	}
	if _, err := os.Stat(legacy); err != nil {
		t.Errorf("run moved Skillshare's own folders: %v", err)
	}
}

// A process that only waited for the Agent would not get its Ctrl+C and job control right.
func TestRun_KeepsTheProcess(t *testing.T) {
	sb, env := runSandbox(t)
	if err := os.WriteFile(filepath.Join(sb.Home, "bin", "claude"), []byte("#!/bin/sh\necho $$\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	cmd := exec.Command(sb.BinaryPath, "run", "claude")
	cmd.Env = append(os.Environ(), "HOME="+sb.Home, "SKILLSHARE_CONFIG="+sb.ConfigPath, "PATH="+env["PATH"])
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(out.String()); got != strconv.Itoa(cmd.Process.Pid) {
		t.Errorf("the Agent is process %s, want %d", got, cmd.Process.Pid)
	}
}

func TestRun_PlainTargetUsesTheDefaultFolder(t *testing.T) {
	sb, env := runSandbox(t)
	result := sb.RunCLIEnv(env, "run", "claude")
	result.AssertExitCode(t, 7)
	result.AssertOutputContains(t, "dir=[] key=[sk-secret]")
}

func TestRun_DryRunNamesVariablesWithoutValues(t *testing.T) {
	sb, env := runSandbox(t)
	result := sb.RunCLIEnv(env, "run", "--dry-run", "claude-work", "-p", "two words")
	result.AssertSuccess(t)
	for _, want := range []string{filepath.Join(sb.Home, "bin", "claude"), "-p 'two words'", "CLAUDE_CONFIG_DIR", "ANTHROPIC_API_KEY"} {
		result.AssertOutputContains(t, want)
	}
	for _, value := range []string{"sk-secret", ".claude-work"} {
		result.AssertOutputNotContains(t, value)
	}
}

func TestRun_ListsTargetsThatCanStart(t *testing.T) {
	sb, env := runSandbox(t)
	result := sb.RunCLIEnv(env, "run", "--json")
	result.AssertSuccess(t)
	var got, want any
	if err := json.Unmarshal([]byte(result.Stdout), &got); err != nil {
		t.Fatalf("%v in %q", err, result.Stdout)
	}
	if err := json.Unmarshal([]byte(`{"targets":[{"name":"claude","agent":"claude"},{"name":"claude-work","agent":"claude"}]}`), &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	plain := sb.RunCLIEnv(env, "run")
	plain.AssertSuccess(t)
	plain.AssertOutputContains(t, "claude-work")
	plain.AssertOutputNotContains(t, "windsurf")
}

// Muse finds its account through XDG_CONFIG_HOME, which also decides where Skillshare and other
// tools keep their files. A sync in the Agent must stop, not write them beside the account.
func TestRun_SyncInAMuseAccountStops(t *testing.T) {
	sb, env := runSandbox(t)
	xdg, work := filepath.Join(sb.Home, ".config"), filepath.Join(sb.Home, "work")
	config := filepath.Join(xdg, "skillshare", "config.yaml")
	if err := os.MkdirAll(filepath.Dir(config), 0o755); err != nil {
		t.Fatal(err)
	}
	account := "source: " + sb.SourcePath + "\ntargets:\n  opencode: {}\n  muse-work:\n    agent: muse\n    config_dir: " + filepath.Join(work, "muse") + "\n"
	if err := os.WriteFile(config, []byte(account), 0o644); err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\necho \"xdg=[$XDG_CONFIG_HOME]\"\nexec " + sb.BinaryPath + " sync -g\n"
	if err := os.WriteFile(filepath.Join(sb.Home, "bin", "muse"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	env["SKILLSHARE_CONFIG"], env["XDG_CONFIG_HOME"] = config, xdg
	result := sb.RunCLIEnv(env, "run", "muse-work")
	result.AssertFailure(t)
	result.AssertOutputContains(t, "xdg=["+work+"]")
	result.AssertOutputContains(t, "config not found")
	if _, err := os.Stat(filepath.Join(work, "opencode")); err == nil {
		t.Error("sync wrote another tool's folder beside the account")
	}
}

func TestRun_JSONErrorsAreJSON(t *testing.T) {
	sb, env := runSandbox(t)
	for _, args := range [][]string{{"run", "--json", "--bogus"}, {"run", "--bogus", "--json"}, {"run", "--json", "claude"}} {
		result := sb.RunCLIEnv(env, args...)
		result.AssertFailure(t)
		var out struct{ Error string }
		if err := json.Unmarshal([]byte(result.Stdout), &out); err != nil || out.Error == "" {
			t.Errorf("%v: stdout %q is not a JSON error", args, result.Stdout)
		}
	}
}

func TestRun_UsageErrors(t *testing.T) {
	sb, env := runSandbox(t)
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"run", "--dry-run"}, "needs a target"},
		{[]string{"run", "--json", "claude"}, "--json"},
		{[]string{"run", "-p", "claude"}, `unknown option "-p"`},
		{[]string{"run", "nope"}, "not found"},
		{[]string{"run", "windsurf"}, "cannot be started"},
		{[]string{"run", "app@claude"}, "belongs to a project folder"},
	} {
		result := sb.RunCLIEnv(env, tt.args...)
		result.AssertFailure(t)
		if !strings.Contains(result.Output(), tt.want) {
			t.Errorf("%v: %q does not mention %q", tt.args, result.Output(), tt.want)
		}
	}
}

func TestTargetListJSON_AccountLaunchFields(t *testing.T) {
	sb, env := runSandbox(t)
	result := sb.RunCLIEnv(env, "target", "list", "--json", "-g")
	result.AssertSuccess(t)
	var out struct{ Targets []map[string]any }
	if err := json.Unmarshal([]byte(result.Stdout), &out); err != nil {
		t.Fatal(err)
	}
	byName := map[string]map[string]any{}
	for _, target := range out.Targets {
		name, _ := target["name"].(string)
		byName[name] = map[string]any{}
		for _, key := range []string{"agent", "configDir", "env", "unsetEnv"} {
			if value, ok := target[key]; ok {
				byName[name][key] = value
			}
		}
		if warning, _ := target["warning"].(string); strings.Contains(warning, "unset_env") != (name == "typo") {
			t.Errorf("%s has warning %q", name, warning)
		}
	}
	dir := func(name string) string { return filepath.Join(sb.Home, name) }
	for name, want := range map[string]map[string]any{
		"claude":      {},
		"claude-work": {"agent": "claude", "configDir": dir(".claude-work"), "env": map[string]any{"CLAUDE_CONFIG_DIR": dir(".claude-work")}, "unsetEnv": []any{"ANTHROPIC_API_KEY"}},
		// OpenCode 2 needs more than the variable, so the list does not offer it.
		"opencode-work": {"agent": "opencode", "configDir": dir(".oc-work")},
		"windsurf":      {"unsetEnv": []any{"SOME_KEY"}},
		"typo":          {"agent": "claude", "configDir": dir(".claude-typo")},
	} {
		if !reflect.DeepEqual(byName[name], want) {
			t.Errorf("%s = %v, want %v", name, byName[name], want)
		}
	}
}
