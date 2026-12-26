package config

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestTargets_DeepSeekHarnessAndGitLabDuo(t *testing.T) {
	for _, key := range []string{"CLAW_CONFIG_HOME", "CODEX_HOME", "CLAUDE_CONFIG_DIR", "DSH_HOME", "GLAB_CONFIG_DIR", "XDG_CONFIG_HOME", "APPDATA"} {
		t.Setenv(key, "")
	}
	for _, tt := range []struct {
		name, global, project     string
		globalScans, projectScans []string
	}{
		{"claw", "~/.claw/skills", ".claw/skills", []string{"~/.omc/skills", "~/.codex/skills", "~/.claude/skills", "~/.claude/skills/omc-learned"}, []string{".omc/skills", ".agents/skills", ".codex/skills", ".claude/skills"}},
		{"deepseek-harness", "~/.dsh/skills", ".dsh/skills", []string{"~/.agents/skills"}, []string{".agents/skills"}},
		{"gitlab-duo", "~/.gitlab/duo/skills", "skills", []string{"~/.agents/skills"}, nil},
		{"jcode", "~/.jcode/skills", ".jcode/skills", []string{"~/.agents/skills"}, []string{".agents/skills", ".claude/skills"}},
		{"muse", "~/.config/muse/skills", ".agents/skills", []string{"~/.agents/skills", "~/.claude/skills", "~/.codex/skills"}, []string{".claude/skills", ".codex/skills"}},
		{"workbuddy", "~/.workbuddy/skills", ".workbuddy/skills", nil, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			global, ok := LookupGlobalTarget(tt.name)
			if !ok || global.Path != normalizeTargetPath(tt.global) {
				t.Errorf("global target = %+v, %v; want %s", global, ok, normalizeTargetPath(tt.global))
			}
			project, ok := LookupProjectTarget(tt.name)
			if !ok || project.Path != filepath.FromSlash(tt.project) {
				t.Errorf("project target = %+v, %v; want %s", project, ok, tt.project)
			}
			if !slices.Contains(KnownTargetNames(), tt.name) {
				t.Errorf("missing known target %s", tt.name)
			}
			spec := alsoScansSpec(t, tt.name)
			if !slices.Equal(spec.Global, tt.globalScans) || !slices.Equal(spec.Project, tt.projectScans) {
				t.Errorf("also_scans = %+v, want %v / %v", spec, tt.globalScans, tt.projectScans)
			}
		})
	}
	if !ProjectTargetDotDirs()[".dsh"] {
		t.Error("missing .dsh discovery exclusion")
	}
}

func TestTargets_ClawConfigHomeOverride(t *testing.T) {
	base := t.TempDir()
	t.Setenv("CLAW_CONFIG_HOME", filepath.Join(base, "claw"))

	global, ok := LookupGlobalTarget("claw")
	if !ok || global.Path != filepath.Join(base, "claw", "skills") {
		t.Fatalf("global target = %+v, %v; want %s", global, ok, filepath.Join(base, "claw", "skills"))
	}
	if got := DefaultTargets()["claw"].Path; got != filepath.Join(base, "claw", "skills") {
		t.Errorf("default global target = %q, want %s", got, filepath.Join(base, "claw", "skills"))
	}
	project, ok := LookupProjectTarget("claw")
	if !ok || filepath.ToSlash(project.Path) != ".claw/skills" {
		t.Errorf("project target = %+v, %v; want .claw/skills", project, ok)
	}
}

func TestTargets_ClawRuntimeFallbacks(t *testing.T) {
	base := t.TempDir()
	clawHome := filepath.Join(base, "claw")
	codexHome := filepath.Join(base, "codex")
	claudeHome := filepath.Join(base, "claude")
	t.Setenv("CLAW_CONFIG_HOME", clawHome)
	t.Setenv("CODEX_HOME", codexHome)
	t.Setenv("CLAUDE_CONFIG_DIR", claudeHome)

	spec := alsoScansSpec(t, "claw")
	for _, want := range []string{
		"~/.claw/skills",
		filepath.Join(codexHome, "skills"),
		filepath.Join(claudeHome, "skills"),
		filepath.Join(claudeHome, "skills", "omc-learned"),
	} {
		if !slices.Contains(spec.Global, want) {
			t.Errorf("claw runtime scans = %v, missing %q", spec.Global, want)
		}
	}

	// Repeated loads must not accumulate environment-dependent paths.
	specAgain := alsoScansSpec(t, "claw")
	if len(specAgain.Global) != len(spec.Global) {
		t.Fatalf("repeated claw load changed scan count from %d to %d", len(spec.Global), len(specAgain.Global))
	}
}

func TestTargetConfigHome(t *testing.T) {
	base := t.TempDir()
	for _, tt := range []struct {
		name, goos, dsh, glab, xdg, appdata, want string
	}{
		{"gitlab-duo", "linux", "", "", "", "", ""},
		{"gitlab-duo", "linux", "", base + "/glab", base + "/xdg", base + "/appdata", base + "/glab"},
		{"gitlab-duo", "darwin", "", "", base + "/xdg", "", filepath.Join(base, "xdg", "gitlab", "duo")},
		{"gitlab-duo", "windows", "", "", "", base + "/appdata", filepath.Join(base, "appdata", "GitLab", "duo")},
		{"gitlab-duo", "windows", "", base + "/glab", base + "/xdg", base + "/appdata", base + "/glab"},
		{"gitlab-duo", "windows", "", "", base + "/xdg", base + "/appdata", filepath.Join(base, "xdg", "gitlab", "duo")},
		{"deepseek-harness", "linux", " \t ", "", "", "", ""},
		{"deepseek-harness", "windows", base + "/dsh", "", "", "", filepath.Join(base, "dsh")},
		{"claude", "linux", base, base, base, base, ""},
	} {
		t.Run(tt.name+"/"+tt.goos+"/"+tt.want, func(t *testing.T) {
			t.Setenv("DSH_HOME", tt.dsh)
			t.Setenv("GLAB_CONFIG_DIR", tt.glab)
			t.Setenv("XDG_CONFIG_HOME", tt.xdg)
			t.Setenv("APPDATA", tt.appdata)
			if got := targetConfigHome(tt.name, tt.goos); got != tt.want {
				t.Errorf("config home = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTargets_ConfigHomeOverrides(t *testing.T) {
	for _, tt := range []struct {
		name, env, root string
	}{
		{"deepseek-harness", "DSH_HOME", "dsh"},
		{"gitlab-duo", "GLAB_CONFIG_DIR", "duo"},
		{"gitlab-duo", "XDG_CONFIG_HOME", "xdg/gitlab/duo"},
	} {
		t.Run(tt.env, func(t *testing.T) {
			for _, key := range []string{"DSH_HOME", "GLAB_CONFIG_DIR", "XDG_CONFIG_HOME"} {
				t.Setenv(key, "")
			}
			base := t.TempDir()
			value := filepath.Join(base, tt.root)
			if tt.env == "XDG_CONFIG_HOME" {
				value = filepath.Join(base, "xdg")
			}
			t.Setenv(tt.env, value)
			want := filepath.Join(base, tt.root, "skills")
			if got := DefaultTargets()[tt.name].Path; got != want {
				t.Errorf("global path = %q, want %q", got, want)
			}
			if got := RuntimeScanPaths(tt.name, false); !slices.Contains(got, want) {
				t.Errorf("runtime scans = %v, missing %s", got, want)
			}
			cfg, root, err := loadWithTargets(t, "  "+tt.name+":\n    skills:\n      path: $ROOT/pinned/skills\n")
			if err != nil {
				t.Fatal(err)
			}
			target := cfg.Targets[tt.name]
			if got := filepath.Clean(target.SkillsConfig().Path); got != filepath.Join(root, "pinned", "skills") {
				t.Errorf("explicit path = %q, want pinned path", got)
			}

			// A pathless entry keeps following the override after a save.
			cfg, _, err = loadWithTargets(t, "  "+tt.name+": {}\n")
			if err != nil {
				t.Fatal(err)
			}
			if err := cfg.Save(); err != nil {
				t.Fatal(err)
			}
			t.Setenv(tt.env, filepath.Join(base, "moved"))
			if cfg, err = Load(); err != nil {
				t.Fatal(err)
			}
			target = cfg.Targets[tt.name]
			if got := target.SkillsConfig().Path; got != DefaultTargets()[tt.name].Path {
				t.Errorf("path after save = %q, want %q", got, DefaultTargets()[tt.name].Path)
			}
		})
	}
}
