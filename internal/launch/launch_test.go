package launch

import (
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/config"
)

// world is a home with one account of every Agent, and a PATH that holds only the given programs.
func world(t *testing.T, programs map[string]string) (home string, targets map[string]config.TargetConfig) {
	t.Helper()
	home = t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	bin := filepath.Join(home, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, script := range programs {
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin)
	// Without these the finders would also look at apps installed on this machine.
	t.Setenv("SKILLSHARE_CODEX_CLI", "codex")
	t.Setenv("SKILLSHARE_OPENCODE_CLI", "opencode")
	account := func(agent string, dir ...string) config.TargetConfig {
		return config.TargetConfig{Agent: agent, ConfigDir: filepath.Join(append([]string{home}, dir...)...)}
	}
	muse := account("muse", "mc", "muse")
	muse.DataDir = filepath.Join(home, "md", "muse")
	return home, map[string]config.TargetConfig{
		"claude": {}, "codex": {}, "opencode": {}, "pi": {}, "omp": {}, "muse": {}, "goose": {}, "cursor": {},
		"claude-work":   account("claude-code", ".claude-work"), // an alias of claude
		"codex-work":    account("codex", ".codex-work"),
		"opencode-work": account("opencode", ".oc-work"),
		"pi-work":       account("pi", ".pi-work"),
		"omp-work":      account("omp", ".omp", "profiles", "work", "agent"),
		"omp-other":     account("omp", ".omp-other"),
		"muse-work":     muse,
		"muse-plain":    account("muse", "mp", "muse"),
	}
}

func TestTargetEnvSelectsTheAccount(t *testing.T) {
	home, targets := world(t, nil)
	in := func(parts ...string) string { return filepath.Join(append([]string{home}, parts...)...) }
	tests := []struct {
		name  string
		set   map[string]string
		unset []string
	}{
		{"claude", nil, nil},
		{"claude-work", map[string]string{"CLAUDE_CONFIG_DIR": in(".claude-work")}, nil},
		{"codex-work", map[string]string{"CODEX_HOME": in(".codex-work")}, nil},
		{"opencode-work", map[string]string{"OPENCODE_CONFIG_DIR": in(".oc-work")}, nil},
		{"pi-work", map[string]string{"PI_CODING_AGENT_DIR": in(".pi-work"), "SENPI_CODING_AGENT_DIR": in(".pi-work"), "OMO_CODING_AGENT_DIR": in(".pi-work")}, nil},
		{"omp-work", map[string]string{"OMP_PROFILE": "work"}, []string{"PI_CONFIG_DIR"}},
		{"omp-other", map[string]string{"PI_CODING_AGENT_DIR": in(".omp-other")}, []string{"OMP_PROFILE", "PI_PROFILE"}},
		{"muse-work", map[string]string{"XDG_CONFIG_HOME": in("mc"), "XDG_DATA_HOME": in("md")}, []string{"SKILLSHARE_CONFIG"}},
		{"muse-plain", map[string]string{"XDG_CONFIG_HOME": in("mp")}, []string{"SKILLSHARE_CONFIG"}}, // no data_dir: XDG_DATA_HOME stays as inherited
	}
	for _, tt := range tests {
		got, err := TargetEnv(tt.name, targets[tt.name])
		if err != nil || !maps.Equal(got.Set, tt.set) || !slices.Equal(got.Unset, tt.unset) {
			t.Errorf("TargetEnv(%s) = %+v, %v; want set %v, unset %v", tt.name, got, err, tt.set, tt.unset)
		}
	}
}

func TestTargetEnvUnsetEnv(t *testing.T) {
	_, targets := world(t, nil)
	work := targets["claude-work"]
	work.UnsetEnv = []string{"ANTHROPIC_API_KEY", "CLAUDE_CONFIG_DIR", "ANTHROPIC_API_KEY"}
	got, err := TargetEnv("claude-work", work)
	// The account's own variable is set, whatever unset_env says.
	if err != nil || !slices.Equal(got.Unset, []string{"ANTHROPIC_API_KEY"}) || got.Set["CLAUDE_CONFIG_DIR"] == "" {
		t.Errorf("got %+v, %v", got, err)
	}
	for _, bad := range []string{"ANTHROPIC_API_KEY=", "A B", "", "1X"} {
		if _, err := TargetEnv("claude", config.TargetConfig{UnsetEnv: []string{bad}}); err == nil || !strings.Contains(err.Error(), "claude") {
			t.Errorf("unset_env %q: error = %v, want one that names the target", bad, err)
		}
	}
}

func TestNewClearsAnotherAccountsShell(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake programs are shell scripts")
	}
	home, targets := world(t, map[string]string{"claude": "", "omp": "", "muse": "", "pi": ""})
	link := filepath.Join(home, "link")
	if err := os.MkdirAll(filepath.Join(home, ".claude-work"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(home, ".claude-work"), link); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		about, target string
		environ       []string
		unset         []string
	}{
		{"clean shell", "claude", []string{"A=1"}, nil},
		{"the account's shell", "claude", []string{"CLAUDE_CONFIG_DIR=" + filepath.Join(home, ".claude-work")}, []string{"CLAUDE_CONFIG_DIR"}},
		{"the account's folder through a link", "claude", []string{"CLAUDE_CONFIG_DIR=" + link + "/"}, []string{"CLAUDE_CONFIG_DIR"}},
		{"a folder the user moved", "claude", []string{"CLAUDE_CONFIG_DIR=" + filepath.Join(home, "dotfiles")}, nil},
		{"another Agent's account shell", "claude", []string{"XDG_CONFIG_HOME=" + filepath.Join(home, "mc")}, []string{"XDG_CONFIG_HOME"}},
		{"plain omp in a profile account's shell", "omp", []string{"OMP_PROFILE=work"}, []string{"OMP_PROFILE"}},
		{"plain omp in a profile account's session", "omp", []string{"OMP_PROFILE=work", "PI_PROFILE=work", "PI_CODING_AGENT_DIR=" + filepath.Join(home, ".omp", "profiles", "work", "agent")}, []string{"OMP_PROFILE", "PI_CODING_AGENT_DIR", "PI_PROFILE"}},
		{"plain omp, legacy profile variable", "omp", []string{"PI_PROFILE=work"}, []string{"PI_PROFILE"}},
		{"plain omp, a profile that is no account", "omp", []string{"OMP_PROFILE=mine"}, nil},
		{"omp folder account", "omp-other", []string{"OMP_PROFILE=mine"}, []string{"OMP_PROFILE", "PI_PROFILE"}},
		{"omp profile account", "omp-work", nil, []string{"PI_CONFIG_DIR"}},
		{"plain pi in an omp account's shell", "pi", []string{"PI_CODING_AGENT_DIR=" + filepath.Join(home, ".omp-other")}, []string{"PI_CODING_AGENT_DIR"}},
	}
	for _, tt := range tests {
		plan, err := New(targets, tt.target, nil, tt.environ)
		if err != nil || !slices.Equal(plan.Env.Unset, tt.unset) {
			t.Errorf("%s: plan %+v, %v; want unset %v", tt.about, plan, err, tt.unset)
		}
	}
}

func TestNewCommand(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake programs are shell scripts")
	}
	_, targets := world(t, map[string]string{"claude": "", "goose": "", "omo": "", "opencode": `echo "opencode v2.7.0"`, "oc1": "echo 1.19.6", "oc9": "echo 9.0.0"})
	omo := targets["pi-work"]
	omo.CLI = "omo"
	targets["omo"] = omo
	for _, cli := range []string{"oc1", "oc9"} {
		old := targets["opencode-work"]
		old.CLI = cli
		targets[cli] = old
	}
	tests := []struct {
		target string
		args   []string
		want   []string
	}{
		{"claude-work", []string{"-p", "--", "--dry-run", "a b", ""}, []string{"claude", "-p", "--", "--dry-run", "a b", ""}},
		{"claude-code", nil, []string{"claude"}}, // an alias of a configured target
		{"goose", []string{"-r"}, []string{"goose", "session", "-r"}},
		{"omo", nil, []string{"omo"}},
		{"opencode", []string{"x"}, []string{"opencode", "x"}},
		{"opencode-work", []string{"x"}, []string{"opencode", "--standalone", "x"}},
		{"opencode-work", []string{"--server", "http://h"}, []string{"opencode", "--server", "http://h"}},
		{"opencode-work", []string{"-c", "--server=http://h"}, []string{"opencode", "-c", "--server=http://h"}},
		{"opencode-work", []string{"acp"}, []string{"opencode", "acp"}},
		{"opencode-work", []string{"--log-level", "debug", "serve"}, []string{"opencode", "--log-level", "debug", "serve"}},
		{"opencode-work", []string{"mcp", "add", "x", "--", "true"}, []string{"opencode", "mcp", "add", "x", "--", "true"}},
		{"opencode-work", []string{"mcp", "list"}, []string{"opencode", "--standalone", "mcp", "list"}},
		{"opencode-work", []string{"plugin", "remove", "x"}, []string{"opencode", "plugin", "remove", "x"}},
		{"opencode-work", []string{"debug", "paths"}, []string{"opencode", "debug", "paths"}},
		{"opencode-work", []string{"mcp"}, []string{"opencode", "mcp"}},
		{"opencode-work", []string{"plugin", "--help"}, []string{"opencode", "plugin", "--help"}},
		{"opencode-work", []string{"--print-logs", "true", "serve"}, []string{"opencode", "--print-logs", "true", "serve"}},
		{"opencode-work", []string{"--print-logs", "serve"}, []string{"opencode", "--print-logs", "serve"}},
		{"opencode-work", []string{"--server", "h", "debug", "heap-dump"}, []string{"opencode", "--server", "h", "debug", "heap-dump"}},
		{"opencode-work", []string{"run", "--", "--server"}, []string{"opencode", "--standalone", "run", "--", "--server"}},
		{"opencode-work", []string{"--server", "h", "machine", "list"}, []string{"opencode", "--server", "h", "machine", "list"}},
		{"opencode", []string{"service", "stop"}, []string{"opencode", "service", "stop"}},
		{"oc1", []string{"service"}, []string{"oc1", "service"}},
		{"oc1", []string{"x"}, []string{"oc1", "x"}},
	}
	for _, tt := range tests {
		plan, err := New(targets, tt.target, tt.args, nil)
		if err != nil || !slices.Equal(plan.Args, tt.want) {
			t.Errorf("New(%s) = %+v, %v; want %q", tt.target, plan, err, tt.want)
		}
	}
	targets["windsurf"] = config.TargetConfig{}
	missing := targets["claude-work"]
	missing.CLI = "no-such-cli"
	targets["missing"] = missing
	for _, name := range []string{"nope", "app@claude", "windsurf", "codex", "missing", "oc9"} {
		if plan, err := New(targets, name, nil, nil); err == nil {
			t.Errorf("New(%s) = %+v, want an error", name, plan)
		}
	}
}

func TestListHoldsInstalledTargets(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake programs are shell scripts")
	}
	_, targets := world(t, map[string]string{"claude": "", "goose": ""})
	want := []Entry{{"claude", "claude"}, {"claude-work", "claude"}, {"goose", "goose"}}
	if got := List(targets); !slices.Equal(got, want) {
		t.Errorf("List = %v, want %v", got, want)
	}
}

func TestApply(t *testing.T) {
	env := Env{Set: map[string]string{"B": "new"}, Unset: []string{"C"}}
	got := env.Apply([]string{"A=1", "B=old", "C=x", "CC=y"})
	if want := []string{"A=1", "CC=y", "B=new"}; !slices.Equal(got, want) {
		t.Errorf("Apply = %q, want %q", got, want)
	}
}

// OpenCode 2's shared server keeps the folder it was started with, so an account must not
// start or stop it.
func TestNewRefusesOpenCodesSharedServer(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake programs are shell scripts")
	}
	_, targets := world(t, map[string]string{"opencode": "echo opencode v2.7.0"})
	for _, args := range [][]string{{"service", "restart"}, {"--print-logs", "pair"}, {"machine", "list"}, {"--print-logs", "off", "service"}, {"debug", "heap-dump"}, {"acp", "--login"}, {"acp", "--print-logs", "--login=true"}} {
		if plan, err := New(targets, "opencode-work", args, nil); err == nil || !strings.Contains(err.Error(), "opencode-work") {
			t.Errorf("%v: got %+v, %v; want an error that names the target", args, plan, err)
		}
	}
}
