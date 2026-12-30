package install

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// fakeCLI puts a script named demo on PATH and returns its folder.
func fakeCLI(t *testing.T, script string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake CLI is a shell script")
	}
	bin := t.TempDir()
	writeFakeCLI(t, bin, script)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return bin
}

func writeFakeCLI(t *testing.T, bin, script string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(bin, "demo"), []byte("#!/bin/sh\nset -e\n"+script), 0755); err != nil {
		t.Fatal(err)
	}
}

func writesSkill(names ...string) string {
	script := ""
	for _, name := range names {
		script += "mkdir -p \"$HOME/.claude/skills/" + name + "\"\nprintf -- '---\\nname: " + name + "\\ndescription: demo\\n---\\nv1\\n' > \"$HOME/.claude/skills/" + name + "/SKILL.md\"\n"
	}
	return script
}

func commandSource(t *testing.T, command, member string) *Source {
	t.Helper()
	source, err := ParseSource(CommandSource(command, member))
	if err != nil {
		t.Fatal(err)
	}
	return source
}

func TestCommandSourceRoundTrip(t *testing.T) {
	source := commandSource(t, `demo add "a b" x@y`, "my skill")
	command, ok := SourceCommand(source.Raw)
	if !ok || command != `demo add "a b" x@y` || source.Subdir != "my skill" || source.Type != SourceTypeCommand || source.IsGit() {
		t.Fatalf("parsed %+v, command %q", source, command)
	}
	if got := DeclaredSource(source.Raw); got != source.Raw {
		t.Errorf("project config would record %q", got)
	}
	for _, raw := range []string{"demo skills install", "command:", "command:a | b", "command:demo#skill=..%2Fx"} {
		if s, err := ParseSource(raw); err == nil && s.Type == SourceTypeCommand {
			t.Errorf("%q was taken for a command", raw)
		}
	}
}

func TestCommandNeedsApproval(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "ran")
	fakeCLI(t, "touch "+marker+"\n"+writesSkill("demo-skill"))
	source := commandSource(t, "demo install", "")
	state := t.TempDir()

	asked := ""
	for name, runner := range map[string]*CommandRunner{
		"nil":      nil,
		"no state": {},
		"no ask":   {StateDir: state},
		"declined": {StateDir: state, Ask: func(c string) (bool, error) { asked = c; return false, nil }},
	} {
		if _, err := DiscoverCommand(source, runner, nil); !errors.Is(err, ErrCommandNotApproved) {
			t.Errorf("%s: error %v, want not approved", name, err)
		}
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("an unapproved command ran")
	}
	if asked != "demo install" {
		t.Errorf("asked about %q", asked)
	}

	yes := &CommandRunner{StateDir: state, Ask: func(string) (bool, error) { return true, nil }}
	defer yes.Close()
	discovery, err := DiscoverCommand(source, yes, nil)
	if err != nil {
		t.Fatal(err)
	}
	CleanupDiscovery(discovery)
	later := &CommandRunner{StateDir: state}
	defer later.Close()
	if discovery, err = DiscoverCommand(source, later, nil); err != nil {
		t.Fatalf("approval was not remembered: %v", err)
	}
	CleanupDiscovery(discovery)
}

func TestCommandRunsOnceInItsOwnHome(t *testing.T) {
	count := filepath.Join(t.TempDir(), "count")
	t.Setenv("DEMO_TOKEN", "secret")
	fakeCLI(t, "echo x >> "+count+"\n[ -z \"$DEMO_TOKEN\" ]\n[ \"$HOME\" != \""+os.Getenv("HOME")+"\" ]\n"+writesSkill("one", "two")+
		"mkdir -p \"$HOME/.agents/skills\"\ncp -r \"$HOME/.claude/skills/one\" \"$HOME/.agents/skills/one\"\necho shared >> \"$HOME/.agents/skills/one/SKILL.md\"\n")
	runner := &CommandRunner{StateDir: t.TempDir()}
	if err := runner.Approve("demo install"); err != nil {
		t.Fatal(err)
	}
	src := t.TempDir()
	for _, name := range []string{"one", "two"} {
		if _, err := Install(commandSource(t, "demo install", name), filepath.Join(src, name), InstallOptions{SourceDir: src, Commands: runner}); err != nil {
			t.Fatal(err)
		}
	}
	runner.Close()
	if data, _ := os.ReadFile(count); strings.Count(string(data), "x") != 1 {
		t.Errorf("the command ran %d times", strings.Count(string(data), "x"))
	}
	if data, _ := os.ReadFile(filepath.Join(src, "one", "SKILL.md")); !strings.Contains(string(data), "shared") {
		t.Error("the shared .agents copy was not preferred")
	}
	entry := LoadMetadataOrNew(src).GetByPath("two")
	if entry == nil || entry.Source != CommandSource("demo install", "two") || !entry.IsCommand() || entry.ContentHash == "" {
		t.Fatalf("recorded %+v", entry)
	}
}

func TestCommandUpdate(t *testing.T) {
	bin := fakeCLI(t, writesSkill("demo-skill"))
	state, src := t.TempDir(), t.TempDir()
	dest := filepath.Join(src, "demo-skill")
	install := func(opts InstallOptions) (*InstallResult, error) {
		runner := &CommandRunner{StateDir: state}
		defer runner.Close()
		if err := runner.Approve("demo install"); err != nil {
			t.Fatal(err)
		}
		opts.SourceDir, opts.Commands = src, runner
		return Install(commandSource(t, "demo install", "demo-skill"), dest, opts)
	}
	if _, err := install(InstallOptions{}); err != nil {
		t.Fatal(err)
	}
	update := InstallOptions{Update: true, Force: true}
	if res, err := install(update); err != nil || res.Action != "up-to-date" {
		t.Fatalf("unchanged: %+v, %v", res, err)
	}
	writeFakeCLI(t, bin, writesSkill("demo-skill")+"echo v2 >> \"$HOME/.claude/skills/demo-skill/SKILL.md\"\n")
	if res, err := install(update); err != nil || res.Action != "installed" {
		t.Fatalf("changed: %+v, %v", res, err)
	}
	before, _ := os.ReadFile(filepath.Join(dest, "SKILL.md"))
	if !strings.Contains(string(before), "v2") {
		t.Fatal("the new version was not installed")
	}

	for name, script := range map[string]string{
		"fails":            "echo 'unknown command' >&2\nexit 3\n",
		"writes nothing":   "exit 0\n",
		"drops the skill":  writesSkill("another"),
		"link leaves home": "mkdir -p \"$HOME/.claude/skills/demo-skill\"\necho x > \"$HOME/.claude/skills/demo-skill/SKILL.md\"\nln -s /etc/passwd \"$HOME/.claude/skills/demo-skill/leak\"\n",
	} {
		writeFakeCLI(t, bin, script)
		_, err := install(update)
		if err == nil {
			t.Errorf("%s: no error", name)
		}
		var failed *CommandError
		if name == "fails" && (!errors.As(err, &failed) || failed.Output != "unknown command") {
			t.Errorf("%s: error %v does not carry the CLI's message", name, err)
		}
		if after, _ := os.ReadFile(filepath.Join(dest, "SKILL.md")); string(after) != string(before) {
			t.Errorf("%s: the installed copy changed", name)
		}
	}
}
