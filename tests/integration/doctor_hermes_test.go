//go:build !online

package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/testutil"
)

// Hermes loads a project's skills only from a trusted Git root, so a sync that
// links them can still leave Hermes with nothing (#1962).
func TestDoctor_HermesProjectSkills(t *testing.T) {
	hermesCheck := func(t *testing.T, sb *testutil.Sandbox, root string) (doctorJSONCheck, bool) {
		t.Helper()
		for _, c := range parseDoctorJSON(t, sb.RunCLIInDir(root, "doctor", "-p", "--json").Stdout).Checks {
			if c.Name == "hermes_project_skills" {
				return c, true
			}
		}
		return doctorJSONCheck{}, false
	}
	// hermesConfig is "-" for no Hermes home folder at all.
	setup := func(t *testing.T, gitRoot bool, hermesConfig string) (*testutil.Sandbox, string) {
		t.Helper()
		sb := testutil.NewSandbox(t)
		t.Cleanup(sb.Cleanup)
		root := sb.SetupProjectDir("hermes")
		if gitRoot {
			if err := os.Mkdir(filepath.Join(root, ".git"), 0755); err != nil {
				t.Fatal(err)
			}
		}
		if hermesConfig == "none" {
			if err := os.MkdirAll(filepath.Join(sb.Home, ".hermes"), 0755); err != nil {
				t.Fatal(err)
			}
		} else if hermesConfig != "-" {
			home := filepath.Join(sb.Home, ".hermes")
			if err := os.MkdirAll(home, 0755); err != nil {
				t.Fatal(err)
			}
			config := strings.ReplaceAll(hermesConfig, "{root}", root)
			if err := os.WriteFile(filepath.Join(home, "config.yaml"), []byte(config), 0644); err != nil {
				t.Fatal(err)
			}
		}
		// Every case may name the project as ~/link, and none selects another profile.
		if err := os.Symlink(root, filepath.Join(sb.Home, "link")); err != nil {
			t.Fatal(err)
		}
		if hermesConfig != "-" {
			sb.WriteFile(filepath.Join(sb.Home, ".hermes", "active_profile"), "default\n")
		}
		return sb, root
	}
	const trusted = "skills:\n  trusted_project_dirs:\n    - {root}\n"

	warns := []struct {
		name, config, want string
		gitRoot            bool
	}{
		{"not trusted", "skills: {}\n", "hermes skills trust", true},
		{"another project trusted", "skills:\n  trusted_project_dirs:\n    - {root}-other\n", "hermes skills trust", true},
		{"another project trusted through ~", "skills:\n  trusted_project_dirs:\n    - ~/elsewhere\n", "hermes skills trust", true},
		{"another project trusted through $HOME", "skills:\n  trusted_project_dirs:\n    - $HOME/elsewhere\n", "hermes skills trust", true},
		{"discovery off", "skills:\n  project_discovery: false\n  trusted_project_dirs:\n    - {root}\n", "project_discovery", true},
		{"not a git root", trusted, ".git", false},
		{"no Hermes config yet", "none", "hermes skills trust", true},
		{"the default profile is active", "skills: {}\n", "hermes skills trust", true},
	}
	for _, tc := range warns {
		t.Run(tc.name, func(t *testing.T) {
			sb, root := setup(t, tc.gitRoot, tc.config)
			check, ok := hermesCheck(t, sb, root)
			if !ok || check.Status != "warning" {
				t.Fatalf("want a hermes_project_skills warning, got %+v (found %v)", check, ok)
			}
			if text := check.Message + strings.Join(check.Suggestions, " "); !strings.Contains(text, tc.want) {
				t.Errorf("warning should mention %q, got %q", tc.want, text)
			}
		})
	}

	silent := []struct{ name, config string }{
		{"trusted", trusted},
		{"Hermes not set up", "-"},
		{"trusted as one string", "skills:\n  trusted_project_dirs: {root}\n"},
		{"trusted through ~ and a link", "skills:\n  trusted_project_dirs:\n    - ~/link\n"},
		{"trusted through $HOME and a link", "skills:\n  trusted_project_dirs:\n    - ${HOME}/link\n"},
		{"discovery on", "skills:\n  project_discovery: true\n  trusted_project_dirs:\n    - {root}\n"},
		{"discovery set to 0, which Hermes reads as on", "skills:\n  project_discovery: 0\n  trusted_project_dirs:\n    - {root}\n"},
		{"unparsable Hermes config", "skills: [oops\n"},
		{"a relative trusted path", "skills:\n  trusted_project_dirs:\n    - other\n"},
	}
	for _, tc := range silent {
		t.Run(tc.name, func(t *testing.T) {
			sb, root := setup(t, true, tc.config)
			if check, ok := hermesCheck(t, sb, root); ok {
				t.Errorf("want no hermes_project_skills check, got %+v", check)
			}
		})
	}
}

// Hermes keeps an unset $NAME in a trusted path, so a folder may be named app$v2.
func TestDoctor_HermesProjectSkills_DollarInProjectPath(t *testing.T) {
	for _, name := range []string{"app$v2", "app${v2}"} {
		t.Run(name, func(t *testing.T) { hermesTrustedProjectNamed(t, name) })
	}
}

func hermesTrustedProjectNamed(t *testing.T, name string) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := filepath.Join(sb.Root, name)
	sb.WriteFile(filepath.Join(root, ".skillshare", "config.yaml"), "targets:\n  - hermes\n")
	sb.WriteFile(filepath.Join(root, ".skillshare", "skills", "review", "SKILL.md"), "---\nname: review\ndescription: d\n---\n")
	sb.WriteFile(filepath.Join(root, ".git", "HEAD"), "ref: refs/heads/main\n")
	sb.WriteFile(filepath.Join(sb.Home, ".hermes", "config.yaml"), "skills:\n  trusted_project_dirs:\n    - "+root+"\n")

	for _, c := range parseDoctorJSON(t, sb.RunCLIInDir(root, "doctor", "-p", "--json").Stdout).Checks {
		if c.Name == "hermes_project_skills" {
			t.Errorf("want no hermes_project_skills check, got %+v", c)
		}
	}
}

// In symlink mode .hermes/skills is itself a link to the source.
func TestDoctor_HermesProjectSkills_SymlinkMode(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("hermes")
	sb.WriteProjectConfig(root, "targets:\n  - name: hermes\n    skills:\n      mode: symlink\n")
	sb.CreateProjectSkill(root, "review", map[string]string{"SKILL.md": "---\nname: review\ndescription: d\n---\n"})
	if err := os.Mkdir(filepath.Join(root, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	sb.WriteFile(filepath.Join(sb.Home, ".hermes", "config.yaml"), "skills: {}\n")
	sb.RunCLIInDir(root, "sync", "-p").AssertSuccess(t)

	for _, c := range parseDoctorJSON(t, sb.RunCLIInDir(root, "doctor", "-p", "--json").Stdout).Checks {
		if c.Name == "hermes_project_skills" {
			return
		}
	}
	t.Error("want a hermes_project_skills warning for an untrusted project")
}

// States where skillshare cannot tell what Hermes reads say nothing.
func TestDoctor_HermesProjectSkills_SilentWhenUnknown(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T, sb *testutil.Sandbox, root string) // may move the project
	}{
		{"a Hermes profile is active", func(t *testing.T, sb *testutil.Sandbox, root string) {
			sb.WriteFile(filepath.Join(sb.Home, ".hermes", "active_profile"), "work\n")
		}},
		{"skills are off for the target", func(t *testing.T, sb *testutil.Sandbox, root string) {
			sb.WriteProjectConfig(root, "targets:\n  - name: hermes\n    skills:\n      enabled: false\n")
		}},
		{"the target has its own path", func(t *testing.T, sb *testutil.Sandbox, root string) {
			sb.WriteProjectConfig(root, "targets:\n  - name: hermes\n    skills:\n      path: custom/skills\n")
		}},
		{"no Hermes home folder", func(t *testing.T, sb *testutil.Sandbox, root string) {
			if err := os.RemoveAll(filepath.Join(sb.Home, ".hermes")); err != nil {
				t.Fatal(err)
			}
		}},
		{"the Hermes config cannot be read", func(t *testing.T, sb *testutil.Sandbox, root string) {
			if os.Getuid() == 0 {
				t.Skip("root reads every file")
			}
			if err := os.Chmod(filepath.Join(sb.Home, ".hermes", "config.yaml"), 0); err != nil {
				t.Fatal(err)
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			root := sb.SetupProjectDir("hermes")
			if err := os.Mkdir(filepath.Join(root, ".git"), 0755); err != nil {
				t.Fatal(err)
			}
			sb.WriteFile(filepath.Join(sb.Home, ".hermes", "config.yaml"), "skills: {}\n")
			tc.setup(t, sb, root)
			for _, c := range parseDoctorJSON(t, sb.RunCLIInDir(root, "doctor", "-p", "--json").Stdout).Checks {
				if c.Name == "hermes_project_skills" {
					t.Errorf("want no hermes_project_skills check, got %+v", c)
				}
			}
		})
	}
}

// Hermes never takes the home folder as a project root.
func TestDoctor_HermesProjectSkills_SilentInHomeFolder(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteFile(filepath.Join(sb.Home, ".skillshare", "config.yaml"), "targets:\n  - hermes\n")
	sb.WriteFile(filepath.Join(sb.Home, ".skillshare", "skills", "review", "SKILL.md"), "---\nname: review\ndescription: d\n---\n")
	sb.WriteFile(filepath.Join(sb.Home, ".git", "HEAD"), "ref: refs/heads/main\n")
	sb.WriteFile(filepath.Join(sb.Home, ".hermes", "config.yaml"), "skills: {}\n")
	for _, c := range parseDoctorJSON(t, sb.RunCLIInDir(sb.Home, "doctor", "-p", "--json").Stdout).Checks {
		if c.Name == "hermes_project_skills" {
			t.Errorf("want no hermes_project_skills check, got %+v", c)
		}
	}
}

// Hermes also reads a project's .agents/skills, the universal folder.
func TestDoctor_HermesReadsProjectUniversalFolder(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	root := sb.SetupProjectDir("hermes", "universal")
	sb.CreateProjectSkill(root, "review", map[string]string{"SKILL.md": "---\nname: review\ndescription: d\n---\n"})
	sb.RunCLIInDir(root, "sync", "-p").AssertSuccess(t)

	for _, c := range parseDoctorJSON(t, sb.RunCLIInDir(root, "doctor", "-p", "--json").Stdout).Checks {
		if c.Name == "cross_target_discovery" {
			if c.Status != "warning" || !strings.Contains(c.Message+strings.Join(c.Details, " "), "hermes") {
				t.Errorf("want a warning naming hermes, got %+v", c)
			}
			return
		}
	}
	t.Fatal("no cross_target_discovery check")
}
