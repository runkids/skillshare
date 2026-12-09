package config

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// A target's own ~/.config folder moves under XDG_CONFIG_HOME only on the platforms
// where its tool does so; a shared folder moves only for a tool that reads it there.
func TestXDGMove(t *testing.T) {
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	const fixed = "(unchanged)"
	for _, tt := range []struct{ name, goos, path, want string }{
		{"opencode", "windows", "~/.config/opencode/skills", filepath.Join(xdg, "opencode", "skills")},
		{"crush", "linux", "~/.config/agents/skills", filepath.Join(xdg, "agents", "skills")},
		{"goose", "darwin", "~/.config/goose", filepath.Join(xdg, "goose")},
		{"goose", "linux", "~/.config/agents/skills", fixed},
		{"zed", "linux", "~/.config/zed/AGENTS.md", filepath.Join(xdg, "zed", "AGENTS.md")},
		{"opencode", "linux", "~/.config/opencodex/skills", fixed},
		{"opencode", "linux", "~/.agents/skills", fixed},
	} {
		t.Run(tt.name+"/"+tt.goos+"/"+tt.path, func(t *testing.T) {
			move := xdgMove(tt.name, tt.goos)
			if move == nil {
				t.Fatal("nothing moves")
			}
			want := tt.want
			if want == fixed {
				want = tt.path
			}
			if got := move(tt.path); got != want {
				t.Errorf("moved to %q, want %q", got, want)
			}
		})
	}
	for _, tt := range []struct{ name, goos string }{{"goose", "windows"}, {"zed", "darwin"}, {"amp", "linux"}, {"kimchi", "linux"}} {
		if xdgMove(tt.name, tt.goos) != nil {
			t.Errorf("%s on %s moves with XDG_CONFIG_HOME", tt.name, tt.goos)
		}
	}
	t.Setenv("XDG_CONFIG_HOME", "relative/config")
	if xdgMove("opencode", "linux") != nil {
		t.Error("a relative XDG_CONFIG_HOME moved paths")
	}
}

// Skills, agents, instruction files and scanned folders all follow XDG_CONFIG_HOME.
func TestTargets_FollowXDGConfigHome(t *testing.T) {
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	for got, want := range map[string]string{
		DefaultTargets()["opencode"].Path:      filepath.Join(xdg, "opencode", "skills"),
		DefaultAgentTargets()["opencode"].Path: filepath.Join(xdg, "opencode", "agents"),
		DefaultAgentTargets()["muse"].Path:     filepath.Join(xdg, "muse", "agents"),
	} {
		if got != want {
			t.Errorf("path = %q, want %q", got, want)
		}
	}
	if it, _ := LookupInstructions("kilocode", false); it.Path != filepath.Join(xdg, "kilo", "AGENTS.md") {
		t.Errorf("kilocode AGENTS.md = %q", it.Path)
	}
	if scans := AlsoScansGlobal("crush"); !slices.Contains(scans, filepath.Join(xdg, "agents", "skills")) {
		t.Errorf("crush scans %v", scans)
	}
}

// XDG_CONFIG_HOME set to its default moves none of these targets.
func TestTargets_XDGAtItsDefaultChangesNothing(t *testing.T) {
	home := t.TempDir()
	setHome(t, home)
	skills, agents := DefaultTargets(), DefaultAgentTargets()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	movedSkills, movedAgents := DefaultTargets(), DefaultAgentTargets()
	for name := range xdgConfigFolders {
		if !reflect.DeepEqual(movedSkills[name], skills[name]) || !reflect.DeepEqual(movedAgents[name], agents[name]) {
			t.Errorf("%s paths changed", name)
		}
	}
}

// A path filled in from XDG_CONFIG_HOME follows it, so saving must not write it out.
func TestTargets_XDGPathNotSaved(t *testing.T) {
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	cfg, _, err := loadWithTargets(t, "  opencode:\n    skills:\n      mode: copy\n")
	if err != nil {
		t.Fatal(err)
	}
	target := cfg.Targets["opencode"]
	if got := target.SkillsConfig().Path; got != filepath.Join(xdg, "opencode", "skills") {
		t.Fatalf("loaded path %q", got)
	}
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(ConfigPath()); strings.Contains(string(data), "path:") {
		t.Fatalf("saved config:\n%s", data)
	}
}

// An account keeps its own directory: XDG_CONFIG_HOME moves only the plain target.
func TestTargets_XDGLeavesAccountsInTheirDirectory(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	cfg, root, err := loadWithTargets(t, "  opencode-work:\n    agent: opencode\n    config_dir: $ROOT/oc-work\n")
	if err != nil {
		t.Fatal(err)
	}
	target := cfg.Targets["opencode-work"]
	if got := target.SkillsConfig().Path; got != filepath.Join(root, "oc-work", "skills") {
		t.Errorf("skills path %q", got)
	}
	if got := target.AgentsConfig().Path; got != filepath.Join(root, "oc-work", "agents") {
		t.Errorf("agents path %q", got)
	}
}

// The dashboard previews an account's folders against the directory OpenCode really uses.
func TestAgentHomeOverride_FollowsXDG(t *testing.T) {
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	if got := AgentHomeOverride("opencode"); got != filepath.Join(xdg, "opencode") {
		t.Errorf("AgentHomeOverride = %q", got)
	}
}

// init wrote OpenCode's default skills path out; once XDG_CONFIG_HOME moves OpenCode, that
// path follows it, and is no longer saved.
func TestTargets_XDGMovesTheWrittenDefaultPath(t *testing.T) {
	home := t.TempDir()
	setHome(t, home)
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	cfg, _, err := loadWithTargets(t, "  opencode:\n    skills:\n      path: "+filepath.Join(home, ".config", "opencode", "skills")+"\n")
	if err != nil {
		t.Fatal(err)
	}
	target := cfg.Targets["opencode"]
	if got := target.SkillsConfig().Path; got != filepath.Join(xdg, "opencode", "skills") {
		t.Fatalf("loaded path %q", got)
	}
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(ConfigPath()); strings.Contains(string(data), "opencode/skills") {
		t.Fatalf("saved config:\n%s", data)
	}
}

// A path the user chose stays, wherever XDG_CONFIG_HOME points.
func TestTargets_XDGKeepsAChosenPath(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	cfg, root, err := loadWithTargets(t, "  opencode:\n    skills:\n      path: $ROOT/oc-skills\n")
	if err != nil {
		t.Fatal(err)
	}
	target := cfg.Targets["opencode"]
	// Kept as written, so on Windows its separators are the config's own.
	if got := target.SkillsConfig().Path; filepath.Clean(got) != filepath.Join(root, "oc-skills") {
		t.Errorf("loaded path %q", got)
	}
}
