package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/utils"
)

// Each tool's own variable takes its folder's place, ahead of XDG_CONFIG_HOME, and moves
// only the paths the tool reads from there.
func TestTargets_FollowToolConfigDirs(t *testing.T) {
	home := t.TempDir()
	setHome(t, home)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	opencode, kilo, goose := t.TempDir(), t.TempDir(), t.TempDir()
	t.Setenv("OPENCODE_CONFIG_DIR", opencode)
	t.Setenv("KILO_CONFIG_DIR", kilo)
	t.Setenv("GOOSE_PATH_ROOT", goose)
	instructions := func(name string) string {
		it, _ := LookupInstructions(name, false)
		return it.Path
	}
	for _, tt := range []struct{ what, got, want string }{
		{"opencode skills", DefaultTargets()["opencode"].Path, filepath.Join(opencode, "skills")},
		{"opencode agents", DefaultAgentTargets()["opencode"].Path, filepath.Join(opencode, "agents")},
		{"opencode AGENTS.md", instructions("opencode"), filepath.Join(opencode, "AGENTS.md")},
		{"opencode home", AgentHomeOverride("opencode"), opencode},
		// Kilo reads skills from KILO_CONFIG_DIR in addition; only its AGENTS.md moves.
		{"kilocode skills", DefaultTargets()["kilocode"].Path, filepath.Join(home, ".kilo", "skills")},
		{"kilocode AGENTS.md", instructions("kilocode"), filepath.Join(kilo, "AGENTS.md")},
		// Goose's skills stay in ~/.agents/skills; its config folder moves under config/.
		{"goose skills", DefaultTargets()["goose"].Path, filepath.Join(home, ".agents", "skills")},
		{"goose hints", instructions("goose"), filepath.Join(goose, "config", ".goosehints")},
	} {
		if tt.got != tt.want {
			t.Errorf("%s = %q, want %q", tt.what, tt.got, tt.want)
		}
	}
	if scans := AlsoScansGlobal("goose"); !slices.Contains(scans, filepath.Join(goose, "config", "skills")) {
		t.Errorf("goose scans %v", scans)
	}
}

// The tools resolve a relative value against wherever they start, which skillshare cannot
// know, so it is ignored.
func TestTargets_RelativeToolConfigDirIgnored(t *testing.T) {
	setHome(t, t.TempDir())
	want := DefaultTargets()
	for _, rule := range toolConfigDirs {
		t.Setenv(rule.env, "relative")
	}
	if got := DefaultTargets(); !reflect.DeepEqual(got, want) {
		t.Errorf("targets moved: %v", got)
	}
}

// CRUSH_SKILLS_DIR replaces every global skills folder Crush reads, global_skills_paths too.
func TestTargets_CrushSkillsDir(t *testing.T) {
	home := t.TempDir()
	setHome(t, home)
	writeCrushConfig(t, filepath.Join(home, ".config", "crush", "crush.json"), `{"options": {"global_skills_paths": ["`+filepath.ToSlash(t.TempDir())+`"]}}`)
	// Crush reads a relative one from wherever it starts, never global_skills_paths.
	t.Setenv("CRUSH_SKILLS_DIR", "relative")
	if got := DefaultTargets()["crush"].Path; got != filepath.Join(home, ".config", "crush", "skills") {
		t.Errorf("relative CRUSH_SKILLS_DIR: crush skills = %q", got)
	}
	t.Setenv("CRUSH_SKILLS_DIR", "~/crush-skills")
	if got := DefaultTargets()["crush"].Path; got != filepath.Join(home, "crush-skills") {
		t.Errorf("crush skills = %q", got)
	}
	if scans := AlsoScansGlobal("crush"); len(scans) != 0 {
		t.Errorf("crush scans %v", scans)
	}
}

// Crush's global_skills_paths, from the crush.json files it reads wherever it starts,
// replaces its default folders: skills go to its own folder when that is listed, else to
// the first one listed.
func TestTargets_CrushGlobalSkillsPaths(t *testing.T) {
	home := t.TempDir()
	setHome(t, home)
	// Crush's data folder, which CI runners may move and Windows keeps in LOCALAPPDATA.
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	own := filepath.Join(home, ".config", "crush", "skills")
	listed, other := t.TempDir(), t.TempDir()
	global, data := filepath.Join(home, ".config", "crush", "crush.json"), filepath.Join(home, ".local", "share", "crush", "crush.json")
	paths := func(dirs ...string) string {
		quoted, _ := json.Marshal(dirs)
		return `{"options": {"global_skills_paths": ` + string(quoted) + `}}`
	}
	for _, tt := range []struct {
		name, global, data, skills string
		scans                      []string
	}{
		{"first listed", paths(listed, other), "", listed, []string{other}},
		{"own folder listed, across files", paths(other), paths("~/.config/crush/skills"), own, []string{other}},
		{"shell variable", paths("$HOME/listed"), "", filepath.Join(home, "listed"), nil},
		{"empty list", paths(), "", own, nil},
		{"not JSON", "{options", "", own, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			writeCrushConfig(t, global, tt.global)
			writeCrushConfig(t, data, tt.data)
			if got := DefaultTargets()["crush"].Path; got != tt.skills {
				t.Errorf("crush skills = %q, want %q", got, tt.skills)
			}
			if tt.scans == nil {
				return
			}
			if got := AlsoScansGlobal("crush"); !reflect.DeepEqual(got, tt.scans) {
				t.Errorf("crush scans %v, want %v", got, tt.scans)
			}
		})
	}
}

// Crush runs its crushrc and plugin scripts; skillshare reads the folders their plain,
// unconditional option lines add, in Crush's layer order, without running them.
func TestTargets_CrushShellConfig(t *testing.T) {
	home := t.TempDir()
	setHome(t, home)
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	folder := filepath.Join(home, ".config", "crush")
	own := filepath.Join(folder, "skills")
	rc, plugin, hidden := filepath.Join(folder, "crushrc"), filepath.Join(folder, "plugins", "a__b", "p.sh"), filepath.Join(folder, "plugins", "a__b", ".p.sh")
	at := func(name string) string { return filepath.Join(home, name) }
	for _, tt := range []struct {
		name, json, rc, plugin, data string
		dirs                         []string
	}{
		{"layer order", `{"options":{"global_skills_paths":["~/json"]}}`, "option global-skill-path ~/rc", "option global-skill-path ~/plugin", `{"options":{"global_skills_paths":["~/data"]}}`, []string{at("json"), at("rc"), at("data"), at("plugin")}},
		{"quoted variable", "", `option global-skill-path "$HOME/rc"`, "", "", []string{at("rc")}},
		{"single-quoted tilde", "", "option global-skill-path '~/rc'", "", "", []string{at("rc")}},
		{"reset in the same file", "", "option global-skill-path ~/old\noption reset global-skill-path\noption global-skill-path ~/rc", "", "", []string{at("rc")}},
		{"reset leaves other files", `{"options":{"global_skills_paths":["~/json"]}}`, "option reset global-skill-path", "", "", []string{at("json")}},
		{"conditional", "", "if true; then option global-skill-path ~/rc; fi\ntrue && option global-skill-path ~/and", "", "", nil},
		{"command substitution", "", "option global-skill-path $(echo /rc)", "", "", nil},
		{"script variable", "", "HOME=/elsewhere\noption global-skill-path \"$HOME/rc\"", "", "", nil},
		{"not a script", "", "option global-skill-path (", "", "", nil},
		{"after a guard that may return", "", "command -v uv >/dev/null || return 0\noption global-skill-path ~/rc", "", "", nil},
		{"after exit", "", "option global-skill-path ~/rc\nexit 0\noption global-skill-path ~/after", "", "", []string{at("rc")}},
		{"reset that may run", "", "option global-skill-path ~/old\nif true; then option reset global-skill-path; fi\noption global-skill-path ~/rc", "", "", []string{at("rc")}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			writeCrushConfig(t, filepath.Join(folder, "crush.json"), tt.json)
			writeCrushConfig(t, filepath.Join(home, ".local", "share", "crush", "crush.json"), tt.data)
			writeCrushConfig(t, rc, tt.rc)
			writeCrushConfig(t, plugin, tt.plugin)
			writeCrushConfig(t, hidden, "option global-skill-path ~/hidden")
			want := own
			if len(tt.dirs) > 0 {
				want = tt.dirs[0]
			}
			if got := DefaultTargets()["crush"].Path; got != want {
				t.Errorf("crush skills = %q, want %q", got, want)
			}
			if len(tt.dirs) > 0 {
				if got := AlsoScansGlobal("crush"); len(got)+len(tt.dirs[1:]) > 0 && !reflect.DeepEqual(got, tt.dirs[1:]) {
					t.Errorf("crush scans %v, want %v", got, tt.dirs[1:])
				}
			}
		})
	}
}

// In a shell where OPENCODE_CONFIG_DIR points at an account's directory, the plain
// target keeps OpenCode's own folder: that shell belongs to the account.
func TestTargets_AccountShellLeavesPlainOpenCode(t *testing.T) {
	t.Run("the account's folder", func(t *testing.T) { testAccountShell(t, false) })
	t.Run("a link to it", func(t *testing.T) { testAccountShell(t, true) })
}

func testAccountShell(t *testing.T, link bool) {
	home := t.TempDir()
	setHome(t, home)
	work := t.TempDir()
	t.Setenv("OPENCODE_CONFIG_DIR", work)
	if link {
		shell := filepath.Join(t.TempDir(), "work")
		if err := os.Symlink(work, shell); err != nil {
			t.Skip(err)
		}
		t.Setenv("OPENCODE_CONFIG_DIR", shell)
	}
	cfg, _, err := loadWithTargets(t, "  opencode:\n    skills:\n      mode: copy\n  opencode-work:\n    agent: opencode\n    config_dir: "+work+"\n")
	if err != nil {
		t.Fatal(err)
	}
	own := filepath.Join(home, ".config", "opencode")
	plain := cfg.Targets["opencode"]
	it, _ := TargetInstructions("opencode", plain, false)
	account := cfg.Targets["opencode-work"]
	files, _ := TargetFileRoot("opencode", plain, false, "")
	for _, path := range TargetScanPaths("opencode", plain, false) {
		if utils.SameDir(filepath.Dir(path), work) {
			t.Errorf("plain OpenCode scans the account's %s", path)
		}
	}
	if !targetReadsSkills("opencode", plain, filepath.Join(own, "skills"), "") {
		t.Error("plain OpenCode does not read its own skills folder")
	}
	for _, tt := range []struct{ what, got, want string }{
		{"files", files, own},
		{"skills", plain.SkillsConfig().Path, filepath.Join(own, "skills")},
		{"agents", plain.AgentsConfig().Path, filepath.Join(own, "agents")},
		{"AGENTS.md", it.Path, filepath.Join(own, "AGENTS.md")},
		{"account skills", account.SkillsConfig().Path, filepath.Join(work, "skills")},
	} {
		if tt.got != tt.want {
			t.Errorf("%s = %q, want %q", tt.what, tt.got, tt.want)
		}
	}
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(ConfigPath()); strings.Contains(string(data), "path:") {
		t.Fatalf("saved config:\n%s", data)
	}
}

// Written default skills and agents paths, as the dashboard saves them, follow the tool's
// own variable, as they do XDG_CONFIG_HOME.
func TestTargets_ToolConfigDirMovesTheWrittenDefaultPaths(t *testing.T) {
	home := t.TempDir()
	setHome(t, home)
	dir := t.TempDir()
	t.Setenv("OPENCODE_CONFIG_DIR", dir)
	own := filepath.Join(home, ".config", "opencode")
	cfg, _, err := loadWithTargets(t, "  opencode:\n    skills:\n      path: "+filepath.Join(own, "skills")+"\n    agents:\n      path: "+filepath.Join(own, "agents")+"\n")
	if err != nil {
		t.Fatal(err)
	}
	target := cfg.Targets["opencode"]
	if got := target.SkillsConfig().Path; got != filepath.Join(dir, "skills") {
		t.Errorf("skills path %q", got)
	}
	if got := target.AgentsConfig().Path; got != filepath.Join(dir, "agents") {
		t.Errorf("agents path %q", got)
	}
}

func writeCrushConfig(t *testing.T, path, body string) {
	t.Helper()
	if body == "" {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
}

// init, target add and the dashboard write the default they see. One a variable moved is
// saved as the default, so it moves back when the variable goes; another path stays.
func TestTargets_SavedVariableDefaultsFollowTheVariable(t *testing.T) {
	home := t.TempDir()
	setHome(t, home)
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	dir, custom, listed := t.TempDir(), t.TempDir(), t.TempDir()
	t.Setenv("OPENCODE_CONFIG_DIR", dir)
	t.Setenv("CLAW_CONFIG_HOME", t.TempDir())
	crushJSON := filepath.Join(home, ".config", "crush", "crush.json")
	writeCrushConfig(t, crushJSON, `{"options":{"global_skills_paths":["`+filepath.ToSlash(listed)+`"]}}`)
	cfg, _, err := loadWithTargets(t, "  kimi:\n    skills:\n      path: "+custom+"\n")
	if err != nil {
		t.Fatal(err)
	}
	cfg.Targets["opencode"] = TargetConfig{Path: DefaultTargets()["opencode"].Path, Agents: &ResourceTargetConfig{Path: DefaultAgentTargets()["opencode"].Path}}
	cfg.Targets["crush"] = TargetConfig{Skills: &ResourceTargetConfig{Path: DefaultTargets()["crush"].Path, Mode: "copy"}}
	cfg.Targets["claw"] = DefaultTargets()["claw"]
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}

	t.Setenv("OPENCODE_CONFIG_DIR", "")
	t.Setenv("CLAW_CONFIG_HOME", "")
	writeCrushConfig(t, crushJSON, "")
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	opencode, crush, kimi, claw := cfg.Targets["opencode"], cfg.Targets["crush"], cfg.Targets["kimi"], cfg.Targets["claw"]
	agents := opencode.AgentsConfig().Path
	if agents == "" { // an omitted agents path is the built-in default
		agents = cfg.DefaultAgentTargets()["opencode"].Path
	}
	for _, c := range []struct{ name, got, want string }{
		{"opencode skills", opencode.SkillsConfig().Path, filepath.Join(home, ".config", "opencode", "skills")},
		{"opencode agents", agents, filepath.Join(home, ".config", "opencode", "agents")},
		{"crush skills", crush.SkillsConfig().Path, filepath.Join(home, ".config", "crush", "skills")},
		{"crush mode", crush.SkillsConfig().Mode, "copy"},
		{"custom", kimi.SkillsConfig().Path, custom},
		{"claw skills", claw.SkillsConfig().Path, filepath.Join(home, ".claw", "skills")},
	} {
		if c.got != c.want {
			t.Errorf("%s = %q, want %q", c.name, c.got, c.want)
		}
	}
}

// A path already in config.yaml stays as written, even where a variable moved the default
// to it, including after an edit of that target.
func TestTargets_SavedPinnedPathStays(t *testing.T) {
	home := t.TempDir()
	setHome(t, home)
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	dir, listed := t.TempDir(), t.TempDir()
	t.Setenv("OPENCODE_CONFIG_DIR", dir)
	writeCrushConfig(t, filepath.Join(home, ".config", "crush", "crush.json"), `{"options":{"global_skills_paths":["`+filepath.ToSlash(listed)+`"]}}`)
	pinned := []string{filepath.Join(dir, "skills"), filepath.Join(dir, "agents"), listed}
	cfg, _, err := loadWithTargets(t, "  opencode:\n    skills:\n      path: "+pinned[0]+"\n    agents:\n      path: "+pinned[1]+"\n  crush:\n    skills:\n      path: "+pinned[2]+"\n")
	if err != nil {
		t.Fatal(err)
	}
	target := cfg.Targets["crush"]
	target.EnsureSkills().Mode = "copy"
	cfg.Targets["crush"] = target
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(ConfigPath())
	for _, path := range pinned {
		if !strings.Contains(string(data), "path: "+path+"\n") {
			t.Errorf("%s was dropped:\n%s", path, data)
		}
	}
}

// A tool that keeps everything in one home folder moves all of it with its variable. Codex's
// skills are in the shared ~/.agents/skills, which stays.
func TestTargets_FollowAgentHomes(t *testing.T) {
	home := t.TempDir()
	setHome(t, home)
	for _, tt := range []struct {
		name, env, skills, agents, instructions, rules string
	}{
		{"claude", "CLAUDE_CONFIG_DIR", "skills", "agents", "CLAUDE.md", "rules"},
		{"codex", "CODEX_HOME", "", "", "AGENTS.md", ""},
		{"copilot", "COPILOT_HOME", "skills", "agents", "copilot-instructions.md", ""},
		{"grok", "GROK_HOME", "skills", "", "AGENTS.md", "rules"},
		{"hermes", "HERMES_HOME", "skills", "", "", ""},
		{"kimi-code", "KIMI_CODE_HOME", "skills", "", "AGENTS.md", ""},
		{"continue", "CONTINUE_GLOBAL_DIR", "skills", "", "", ""},
		{"letta", "LETTA_CONFIG_DIR", "skills", "", "", ""},
		{"vibe", "VIBE_HOME", "skills", "", "AGENTS.md", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv(tt.env, dir)
			in := func(rel string) string {
				if rel == "" {
					return ""
				}
				return filepath.Join(dir, rel)
			}
			skills := in(tt.skills)
			if skills == "" {
				skills = filepath.Join(home, ".agents", "skills")
			}
			it, _ := LookupInstructions(tt.name, false)
			spec, _ := globalSpec(tt.name)
			for _, c := range []struct{ what, got, want string }{
				{"skills", DefaultTargets()[tt.name].Path, skills},
				{"agents", DefaultAgentTargets()[tt.name].Path, in(tt.agents)},
				{"instructions", it.Path, in(tt.instructions)},
				{"rules", normalizeTargetPath(spec.followingConfigEnv("linux", true).Instructions.Rules.Global), in(tt.rules)},
			} {
				if c.got != c.want {
					t.Errorf("%s = %q, want %q", c.what, c.got, c.want)
				}
			}
		})
	}
	t.Setenv("CODEX_HOME", filepath.Join(home, "codex"))
	if scans := AlsoScansGlobal("codex"); !slices.Contains(scans, filepath.Join(home, "codex", "skills")) {
		t.Errorf("codex scans %v", scans)
	}
}

// In the shell of a Claude or Codex account the plain target keeps its own folders, and the
// account reads its own.
func TestTargets_AccountShellLeavesPlainClaudeAndCodex(t *testing.T) {
	home := t.TempDir()
	setHome(t, home)
	claude, codex := t.TempDir(), t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", claude)
	t.Setenv("CODEX_HOME", codex)
	cfg, _, err := loadWithTargets(t, "  claude: {}\n  codex: {}\n  claude-work:\n    agent: claude\n    config_dir: "+claude+"\n  codex-work:\n    agent: codex\n    config_dir: "+codex+"\n")
	if err != nil {
		t.Fatal(err)
	}
	plain := cfg.Targets["claude"]
	it, _ := TargetInstructions("claude", plain, false)
	codexFile, _ := TargetInstructions("codex", cfg.Targets["codex"], false)
	account, work := cfg.Targets["claude-work"], cfg.Targets["codex-work"]
	for _, c := range []struct{ what, got, want string }{
		{"claude skills", plain.SkillsConfig().Path, filepath.Join(home, ".claude", "skills")},
		{"claude agents", plain.AgentsConfig().Path, filepath.Join(home, ".claude", "agents")},
		{"CLAUDE.md", it.Path, filepath.Join(home, ".claude", "CLAUDE.md")},
		{"claude home", plain.AgentHome("claude"), filepath.Join(home, ".claude")},
		{"account skills", account.SkillsConfig().Path, filepath.Join(claude, "skills")},
		{"codex AGENTS.md", codexFile.Path, filepath.Join(home, ".codex", "AGENTS.md")},
		{"codex home", cfg.Targets["codex"].AgentHome("codex"), filepath.Join(home, ".codex")},
		{"codex account skills", work.SkillsConfig().Path, filepath.Join(codex, "skills")},
	} {
		if c.got != c.want {
			t.Errorf("%s = %q, want %q", c.what, c.got, c.want)
		}
	}
	if scans := TargetScanPaths("codex", cfg.Targets["codex"], false); slices.Contains(scans, filepath.Join(codex, "skills")) {
		t.Errorf("plain codex scans the account's folder: %v", scans)
	}
}

// An account reads its own folder, whatever folder the shell's variable names.
func TestTargetScanPaths_AccountIgnoresTheVariable(t *testing.T) {
	home := t.TempDir()
	setHome(t, home)
	t.Setenv("CODEX_HOME", t.TempDir())
	work := filepath.Join(home, ".codex-work")
	scans := TargetScanPaths("codex-work", TargetConfig{Agent: "codex", ConfigDir: work}, false)
	want := []string{filepath.Join(work, "skills"), filepath.Join(home, ".agents", "skills")}
	slices.Sort(scans)
	slices.Sort(want)
	if !reflect.DeepEqual(scans, want) {
		t.Errorf("scans %v, want %v", scans, want)
	}
}

// Codex and OpenCode do not read @import lines. Whether an import extra that is already
// saved blocks sync must not depend on the variable; one that is added is refused in both
// the tool's own folder and the variable's.
func TestValidateExtras_ImportAndTheToolFolderVariable(t *testing.T) {
	for tool, env := range map[string]string{"codex": "CODEX_HOME", "opencode": "OPENCODE_CONFIG_DIR"} {
		for _, tc := range []struct {
			name           string
			moved, set     bool
			focus          []string
			refused, saved bool
			was            string // the saved mode, when import is new
		}{
			{name: "saved, own folder", saved: true, refused: true},
			{name: "saved, own folder, variable set", set: true, saved: true},
			{name: "saved, variable's folder", set: true, moved: true, saved: true},
			{name: "saved, variable's folder, extra changed", set: true, moved: true, saved: true, focus: []string{"team"}},
			{name: "added, variable's folder", set: true, moved: true, focus: []string{"team"}, refused: true},
			{name: "added, own folder, variable set", set: true, focus: []string{"team"}, refused: true},
			{name: "added, other folder", moved: true, focus: []string{"team"}},
			{name: "saved as copy, changed to import", set: true, moved: true, saved: true, was: "copy", focus: []string{"team"}, refused: true},
			{name: "another extra changed, not saved here", set: true, moved: true, focus: []string{"other"}},
			{name: "config edited as text", set: true, moved: true},
		} {
			t.Run(tool+", "+tc.name, func(t *testing.T) {
				home := t.TempDir()
				setHome(t, home)
				t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "xdg"))
				dir, moved := filepath.Join(home, ".codex"), filepath.Join(home, "moved")
				if tool == "opencode" {
					dir = filepath.Join(home, "xdg", "opencode")
				}
				if tc.moved {
					dir = moved
				}
				if tc.set {
					t.Setenv(env, moved)
				}
				mode := "import"
				if tc.was != "" {
					mode = tc.was
				}
				extra := "extras:\n  - name: team\n    file: AGENTS.md\n    targets:\n      - path: " + dir + "\n        mode: " + mode + "\n"
				if !tc.saved {
					extra = ""
				}
				path := filepath.Join(home, "config.yaml")
				if err := os.WriteFile(path, []byte("source: "+filepath.Join(home, "skills")+"\ntargets: {}\n"+extra), 0o644); err != nil {
					t.Fatal(err)
				}
				cfg, err := LoadReadOnlyPath(path)
				if err != nil {
					t.Fatal(err)
				}
				if !tc.saved || tc.was != "" {
					cfg.Extras = []ExtraConfig{{Name: "team", File: "AGENTS.md", Targets: []ExtraTargetConfig{{Path: dir, Mode: "import"}}}}
				}
				if err := cfg.ValidateExtras(tc.focus...); (err != nil) != tc.refused {
					t.Errorf("ValidateExtras(%v) = %v, want refused %v", tc.focus, err, tc.refused)
				}
			})
		}
	}
}

// An instruction file the user set, and an account's, do not follow the variable.
func TestValidateExtras_ImportIntoCustomAndAccountFiles(t *testing.T) {
	home := t.TempDir()
	setHome(t, home)
	t.Setenv("CODEX_HOME", filepath.Join(home, "moved"))
	custom, work := filepath.Join(home, "custom"), filepath.Join(home, ".codex-work")
	for dir, targets := range map[string]map[string]TargetConfig{
		custom: {"codex": {Instructions: &TargetInstructionsConfig{Path: filepath.Join(custom, "AGENTS.md")}}},
		work:   {"codex-work": {Agent: "codex", ConfigDir: work}},
	} {
		cfg := &Config{Source: filepath.Join(home, "skills"), Targets: targets, Extras: []ExtraConfig{
			{Name: "team", File: "AGENTS.md", Targets: []ExtraTargetConfig{{Path: dir, Mode: "import"}}},
		}}
		if err := cfg.ValidateExtras(); err == nil {
			t.Errorf("import into %s was accepted", dir)
		}
	}
}

// A project's file is the one in the project, whatever the variable says.
func TestProjectValidateExtras_ImportIgnoresTheVariable(t *testing.T) {
	setHome(t, t.TempDir())
	t.Setenv("COPILOT_HOME", t.TempDir())
	cfg := &ProjectConfig{Extras: []ExtraConfig{
		{Name: "team", File: "copilot-instructions.md", Targets: []ExtraTargetConfig{{Path: ".github", Mode: "import"}}},
	}}
	if err := cfg.ValidateExtras(t.TempDir()); err == nil {
		t.Error("import into the project's copilot-instructions.md was accepted")
	}
}

// A default path that skillshare wrote out stays with the plain target in an account's shell.
func TestTargets_AccountShellLeavesWrittenDefaultPaths(t *testing.T) {
	home, work := t.TempDir(), t.TempDir()
	setHome(t, home)
	t.Setenv("CLAUDE_CONFIG_DIR", work)
	cfg, _, err := loadWithTargets(t, "  claude:\n    skills:\n      path: ~/.claude/skills\n    agents:\n      path: ~/.claude/agents\n  claude-work:\n    agent: claude\n    config_dir: "+work+"\n")
	if err != nil {
		t.Fatal(err)
	}
	plain := cfg.Targets["claude"]
	if got, want := plain.SkillsConfig().Path, filepath.Join(home, ".claude", "skills"); got != want {
		t.Errorf("skills = %q, want %q", got, want)
	}
	if got, want := plain.AgentsConfig().Path, filepath.Join(home, ".claude", "agents"); got != want {
		t.Errorf("agents = %q, want %q", got, want)
	}
}
