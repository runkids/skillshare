package config

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestOMPGlobalSkillsPaths(t *testing.T) {
	cwd := t.TempDir()
	t.Chdir(cwd)
	// Repeated lookups must not cache an environment-selected default.
	first, second := t.TempDir(), t.TempDir()
	for _, tc := range []struct{ dir, want string }{
		{first, filepath.Join(first, "skills")},
		{second, filepath.Join(second, "skills")},
		{"relative/agent", normalizeTargetPath("~/.omp/agent/skills")},
		{"~/literal-agent", normalizeTargetPath("~/.omp/agent/skills")},
		{" agent", normalizeTargetPath("~/.omp/agent/skills")},
		{" \t" + first + " \n", filepath.Join(first, "skills")},
		{" \t ", normalizeTargetPath("~/.omp/agent/skills")},
		{"", normalizeTargetPath("~/.omp/agent/skills")},
	} {
		dir, want := tc.dir, tc.want
		t.Setenv("PI_CODING_AGENT_DIR", dir)
		target, ok := LookupGlobalTarget("omp")
		if !ok || target.Path != want {
			t.Fatalf("env %q: global = %+v, %t; want %s", dir, target, ok, want)
		}
		// OMP also reads the shared folder, which is not what the override moves.
		if got, shared := RuntimeScanPaths("omp", false), normalizeTargetPath("~/.agents/skills"); !reflect.DeepEqual(got, []string{shared, want}) {
			t.Fatalf("env %q: runtime scans = %v; want [%s %s]", dir, got, shared, want)
		}
	}
}

func TestOMPLoadSkillsPaths(t *testing.T) {
	dir := t.TempDir()
	for _, tc := range []struct {
		name, body, want string
		inferred, unset  bool
	}{
		{"default", "  omp: {}\n", filepath.Join(dir, "skills"), true, false},
		{"unset", "  omp: {}\n", normalizeTargetPath("~/.omp/agent/skills"), true, true},
		{"explicit override", fmt.Sprintf("  omp:\n    skills:\n      path: %q\n", filepath.Join(dir, "skills")), filepath.Join(dir, "skills"), false, false},
		{"nested", "  omp:\n    skills:\n      path: $ROOT/pinned\n", "$ROOT/pinned", false, false},
		{"legacy", "  omp:\n    path: $ROOT/legacy\n", "$ROOT/legacy", false, false},
		{"saved default", "  omp:\n    skills:\n      path: ~/.omp/agent/skills\n", normalizeTargetPath("~/.omp/agent/skills"), false, false},
		{"filters", "  omp:\n    skills:\n      include: [team__*]\n      exclude: [team__draft]\n      mode: copy\n", filepath.Join(dir, "skills"), true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			initial := dir
			if tc.unset {
				initial = ""
			}
			t.Setenv("PI_CODING_AGENT_DIR", initial)
			cfg, root, err := loadWithTargets(t, tc.body)
			if err != nil {
				t.Fatal(err)
			}
			target := cfg.Targets["omp"]
			skills := target.SkillsConfig()
			if want := strings.ReplaceAll(tc.want, "$ROOT", root); skills.Path != want {
				t.Fatalf("loaded path = %q; want %q", skills.Path, want)
			}
			if tc.name == "filters" && (skills.Mode != "copy" || !reflect.DeepEqual(skills.Include, []string{"team__*"}) || !reflect.DeepEqual(skills.Exclude, []string{"team__draft"})) {
				t.Fatalf("changed filter configuration: %+v", skills)
			}
			if tc.name == "filters" {
				target.EnsureSkills().Include = append(skills.Include, "shared")
				cfg.Targets["omp"] = target
				skills = target.SkillsConfig()
			}
			if err := cfg.Save(); err != nil {
				t.Fatal(err)
			}
			next := t.TempDir()
			t.Setenv("PI_CODING_AGENT_DIR", next)
			reloaded, err := Load()
			if err != nil {
				t.Fatal(err)
			}
			if tc.inferred {
				skills.Path = filepath.Join(next, "skills")
			}
			if target := reloaded.Targets["omp"]; !reflect.DeepEqual(target.SkillsConfig(), skills) {
				t.Fatalf("reloaded skills = %+v; want %+v", target.SkillsConfig(), skills)
			}
		})
	}
}

func TestOMPAccountSkillsPathsWithOverride(t *testing.T) {
	accountDir := t.TempDir()
	for _, agent := range []string{"omp", "oh-my-pi"} {
		for _, override := range []string{"", t.TempDir(), accountDir} {
			t.Run(agent+"/"+filepath.Base(override), func(t *testing.T) {
				t.Setenv("PI_CODING_AGENT_DIR", override)
				for _, explicit := range []bool{false, true} {
					body := fmt.Sprintf("  omp: {}\n  omp-work:\n    agent: %s\n    config_dir: %q\n", agent, accountDir)
					if explicit {
						body += "    skills:\n      path: $ROOT/pinned-account\n"
					}
					cfg, root, err := loadWithTargets(t, body)
					if err != nil {
						t.Fatal(err)
					}
					plain := normalizeTargetPath("~/.omp/agent/skills")
					if override != "" && override != accountDir {
						plain = filepath.Join(override, "skills")
					}
					plainTarget := cfg.Targets["omp"]
					if got := plainTarget.SkillsConfig().Path; got != plain {
						t.Fatalf("default skills = %q; want %q", got, plain)
					}
					target := cfg.Targets["omp-work"]
					want := filepath.Join(accountDir, "skills")
					if explicit {
						want = filepath.Join(root, "pinned-account")
					}
					if got := target.SkillsConfig().Path; filepath.Clean(got) != want {
						t.Fatalf("account skills = %q; want %q", got, want)
					}
					if !explicit {
						// The shared folder is the user's, not the account's; an alias reads
						// it as the Agent's own name does.
						wantScans := []string{normalizeTargetPath("~/.agents/skills"), want}
						if got := TargetScanPaths("omp-work", target, false); !reflect.DeepEqual(got, wantScans) {
							t.Fatalf("account scans = %v; want %v", got, wantScans)
						}
						if got, plain := TargetScanPaths("omp-work", target, true), TargetScanPaths("omp-work", TargetConfig{Agent: "omp", ConfigDir: target.ConfigDir, Skills: target.Skills}, true); !reflect.DeepEqual(got, plain) {
							t.Fatalf("project scans = %v; want %v, as for omp", got, plain)
						}
					}
					instructions, ok := TargetInstructions("omp-work", target, false)
					if !ok || instructions.Path != filepath.Join(accountDir, "AGENTS.md") {
						t.Fatalf("account instructions = %+v, %t", instructions, ok)
					}
					fileRoot, ok := TargetFileRoot("omp-work", target, false, "")
					if !ok || filepath.Clean(fileRoot) != filepath.Clean(accountDir) {
						t.Fatalf("account file root = %q, %t", fileRoot, ok)
					}
				}
				if got, want := AgentConfigDir(agent), normalizeTargetPath("~/.omp/agent"); got != want {
					t.Fatalf("canonical config dir = %q; want %q", got, want)
				}
			})
		}
	}
}

// Account identity follows symlinks, just as MCP and hooks do.
func TestOMPAccountShellSymlink(t *testing.T) {
	account := t.TempDir()
	link := filepath.Join(t.TempDir(), "account")
	if err := os.Symlink(account, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	t.Setenv("PI_CODING_AGENT_DIR", link)
	cfg, _, err := loadWithTargets(t, fmt.Sprintf("  omp: {}\n  omp-work:\n    agent: omp\n    config_dir: %q\n    skills:\n      include: [work]\n", account))
	if err != nil {
		t.Fatal(err)
	}
	want := normalizeTargetPath("~/.omp/agent/skills")
	plainTarget := cfg.Targets["omp"]
	if got := plainTarget.SkillsConfig().Path; got != want {
		t.Fatalf("default skills = %q; want %q", got, want)
	}
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}
	next := t.TempDir()
	t.Setenv("PI_CODING_AGENT_DIR", next)
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	plainTarget = cfg.Targets["omp"]
	if got := plainTarget.SkillsConfig().Path; got != filepath.Join(next, "skills") {
		t.Fatalf("reloaded default skills = %q", got)
	}
	accountTarget := cfg.Targets["omp-work"]
	if got := accountTarget.SkillsConfig(); got.Path != filepath.Join(account, "skills") || !reflect.DeepEqual(got.Include, []string{"work"}) {
		t.Fatalf("reloaded account = %+v", got)
	}
}

// Pi and OMP read their skills, AGENTS.md and single files from the folder the variable names.
func TestPiAndOMPFollowTheirSharedVariable(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PI_CODING_AGENT_DIR", dir)
	cfg, _, err := loadWithTargets(t, "  omp: {}\n  pi: {}\n")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"omp", "pi"} {
		target := cfg.Targets[name]
		instructions, _ := TargetInstructions(name, target, false)
		root, _ := TargetFileRoot(name, target, false, "")
		for _, tt := range []struct{ what, got, want string }{
			{"skills", target.SkillsConfig().Path, filepath.Join(dir, "skills")},
			{"AGENTS.md", instructions.Path, filepath.Join(dir, "AGENTS.md")},
			{"files", root, dir},
			{"home", target.AgentHome(name), dir},
		} {
			if tt.got != tt.want {
				t.Errorf("%s %s = %q, want %q", name, tt.what, tt.got, tt.want)
			}
		}
	}
}

// A saved Pi default follows the variable, as other tools' do; a path elsewhere stays.
func TestPiSavedSkillsPath(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PI_CODING_AGENT_DIR", dir)
	for saved, want := range map[string]string{
		"~/.pi/agent/skills": filepath.Join(dir, "skills"),
		"~/mine/skills":      normalizeTargetPath("~/mine/skills"),
	} {
		cfg, _, err := loadWithTargets(t, "  pi:\n    skills:\n      path: "+saved+"\n")
		if err != nil {
			t.Fatal(err)
		}
		target := cfg.Targets["pi"]
		if got := target.SkillsConfig().Path; got != want {
			t.Errorf("saved %s: skills = %q, want %q", saved, got, want)
		}
	}
}

// The variable is Pi's and OMP's, so in the shell of an account of either both plain
// targets keep their own folders.
func TestPiAndOMPStayOutOfEachOthersAccounts(t *testing.T) {
	for _, agent := range []string{"omp", "pi"} {
		t.Run(agent, func(t *testing.T) {
			account := t.TempDir()
			t.Setenv("PI_CODING_AGENT_DIR", account)
			cfg, _, err := loadWithTargets(t, fmt.Sprintf("  omp: {}\n  pi: {}\n  work:\n    agent: %s\n    config_dir: %q\n", agent, account))
			if err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"omp", "pi"} {
				target, own := cfg.Targets[name], normalizeTargetPath("~/."+name+"/agent")
				if got := target.SkillsConfig().Path; got != filepath.Join(own, "skills") {
					t.Errorf("%s skills = %q, want them in %s", name, got, own)
				}
				if it, _ := TargetInstructions(name, target, false); it.Path != filepath.Join(own, "AGENTS.md") {
					t.Errorf("%s AGENTS.md = %q, want it in %s", name, it.Path, own)
				}
			}
		})
	}
}

// With one AGENTS.md for both, an import OMP reads is refused only when Pi is used too.
func TestValidateExtras_ImportIntoTheFileOfPiAndOMP(t *testing.T) {
	for targets, refused := range map[string]bool{
		"  omp: {}\n":           false,
		"  claude: {}\n":        false,
		"  pi: {}\n":            true,
		"  omp: {}\n  pi: {}\n": true,
	} {
		dir := t.TempDir()
		t.Setenv("PI_CODING_AGENT_DIR", dir)
		cfg, _, err := loadWithTargets(t, targets)
		if err != nil {
			t.Fatal(err)
		}
		cfg.Extras = []ExtraConfig{{Name: "team", File: "AGENTS.md", Targets: []ExtraTargetConfig{{Path: dir, Mode: "import"}}}}
		if err := cfg.ValidateExtras("team"); (err != nil) != refused {
			t.Errorf("targets %q: ValidateExtras = %v, want refused %v", targets, err, refused)
		}
	}
}

// In a project every tool reads the same AGENTS.md whatever is configured, so OMP reading
// imports does not make one safe there.
func TestValidateExtras_ProjectImportNextToOMP(t *testing.T) {
	cfg := &ProjectConfig{
		Targets: []ProjectTargetEntry{{Name: "omp"}},
		Extras:  []ExtraConfig{{Name: "team", File: "AGENTS.md", Targets: []ExtraTargetConfig{{Path: "./", Mode: "import"}}}},
	}
	if err := cfg.ValidateExtras(t.TempDir()); err == nil {
		t.Error("an import in the project's AGENTS.md was accepted")
	}
}

// The variable set to Pi's own folder is the case where Pi's two paths are one: an import
// saved while only OMP was on must not stop every sync once Pi is added.
func TestValidateExtras_AddingPiKeepsOMPsSavedImport(t *testing.T) {
	home := t.TempDir()
	setHome(t, home)
	dir := filepath.Join(home, ".pi", "agent")
	t.Setenv("PI_CODING_AGENT_DIR", dir)
	cfg, _, err := loadWithTargets(t, "  omp: {}\n  pi: {}\nextras:\n  - name: team\n    file: AGENTS.md\n    targets:\n      - path: "+dir+"\n        mode: import\n")
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.ValidateExtras(); err != nil {
		t.Errorf("a saved import stops sync: %v", err)
	}
}
