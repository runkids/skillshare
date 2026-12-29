package config

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/install"
)

// Teammates get an installed skill from config.yaml or from its committed
// files. What config.yaml and .gitignore already say stays as it is.
func TestReconcileProjectInstall_SharesSkillWithTeammates(t *testing.T) {
	const remote = "github.com/team/skills/x"
	local := filepath.Join(t.TempDir(), "x")
	for name, tt := range map[string]struct {
		configIsLocal bool
		declared      string // source config.yaml lists before the install
		entry         install.MetadataEntry
		checkout      bool // the installed folder has its own .git
		committed     bool // Git tracks the skill's files
		wantDeclared  string
		wantIgnored   bool
		wantCommit    bool
		wantWarning   string
	}{
		"remote":                        {entry: install.MetadataEntry{Source: remote, Type: "github"}, wantDeclared: remote, wantIgnored: true},
		"folder of this machine":        {entry: install.MetadataEntry{Source: local, Type: "local"}, wantCommit: true},
		"home folder":                   {entry: install.MetadataEntry{Source: "~/x", Type: "local"}, wantDeclared: "~/x", wantIgnored: true},
		"folder in the project":         {entry: install.MetadataEntry{Source: "./vendor/x", Type: "local"}, wantDeclared: "./vendor/x", wantIgnored: true},
		"folder that is a Git checkout": {entry: install.MetadataEntry{Source: local, Type: "local"}, checkout: true, wantDeclared: local, wantIgnored: true, wantWarning: "its own .git"},
		"remote replaced by a folder":   {declared: remote, entry: install.MetadataEntry{Source: local, Type: "local"}, wantDeclared: local, wantIgnored: true, wantWarning: "path of this machine"},
		"committed, then from a remote": {committed: true, entry: install.MetadataEntry{Source: remote, Type: "github"}, wantCommit: true},
		"local config, remote":          {configIsLocal: true, entry: install.MetadataEntry{Source: remote, Type: "github"}, wantDeclared: remote, wantCommit: true},
		"local config, folder":          {configIsLocal: true, entry: install.MetadataEntry{Source: local, Type: "local"}, wantCommit: true},
		"local config, earlier install": {configIsLocal: true, declared: remote, entry: install.MetadataEntry{Source: remote, Type: "github"}, wantDeclared: remote, wantIgnored: true, wantWarning: "remove the rule at"},
		"local config, tracked repo":    {configIsLocal: true, entry: install.MetadataEntry{Source: remote, Type: "github", Tracked: true}, checkout: true, wantDeclared: remote, wantIgnored: true, wantWarning: "without --track"},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			dir := filepath.Join(root, ".skillshare")
			sourcePath := filepath.Join(dir, "skills")
			name := "x"
			if tt.entry.Tracked {
				name = "_x"
			}
			skill := filepath.Join(sourcePath, name)
			if err := os.MkdirAll(skill, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(skill, "SKILL.md"), []byte("---\nname: x\n---\n"), 0644); err != nil {
				t.Fatal(err)
			}
			git := func(args ...string) {
				if out, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput(); err != nil {
					t.Fatalf("git %v: %v\n%s", args, err, out)
				}
			}
			git("init", "-q")
			if tt.committed {
				git("add", "-A")
			}
			if tt.checkout {
				if err := os.Mkdir(filepath.Join(skill, ".git"), 0755); err != nil {
					t.Fatal(err)
				}
			}
			cfg := &ProjectConfig{Targets: []ProjectTargetEntry{{Name: "claude"}}}
			before := install.NewMetadataStore()
			var ignored []string
			if tt.configIsLocal {
				ignored = append(ignored, "/config.yaml")
			}
			if tt.declared != "" { // as an earlier install left it
				ignored = append(ignored, "skills/x/")
				cfg.Skills = []SkillEntry{{Name: "x", Source: tt.declared}}
				before.Set("x", &install.MetadataEntry{Source: tt.declared})
			}
			if err := install.UpdateGitIgnoreFiles(dir, ignored); err != nil {
				t.Fatal(err)
			}
			store := install.NewMetadataStore()
			store.Set(name, &tt.entry)

			if err := ReconcileProjectInstall(root, cfg, before, store, sourcePath, name); err != nil {
				t.Fatal(err)
			}
			commit, warnings := SharingNotes(root, cfg, store, sourcePath, []string{name})

			declared := ""
			if len(cfg.Skills) > 0 {
				declared = cfg.Skills[0].Source
			}
			if declared != tt.wantDeclared {
				t.Errorf("config.yaml declares %q, want %q", declared, tt.wantDeclared)
			}
			gitignore, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
			if err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			if got := strings.Contains(string(gitignore), "skills/"+name+"/"); got != tt.wantIgnored {
				t.Errorf("ignored by Git = %v, want %v:\n%s", got, tt.wantIgnored, gitignore)
			}
			if got := len(commit) == 1 && commit[0] == ".skillshare/skills/"+name; got != tt.wantCommit {
				t.Errorf("commit = %v, want %v", commit, tt.wantCommit)
			}
			if got := strings.Join(warnings, "\n"); (got == "") != (tt.wantWarning == "") || !strings.Contains(got, tt.wantWarning) {
				t.Errorf("warnings = %q, want %q", got, tt.wantWarning)
			}
		})
	}
}

// The files a note names must be ones that Git takes.
func TestSharingNotes_NamesWhatGitTakes(t *testing.T) {
	for name, tt := range map[string]struct {
		rootIgnore, link       bool
		wantCommit, wantInWarn string
	}{
		"ignored by the project's own rule": {rootIgnore: true, wantInWarn: ".gitignore:2"},
		"below a source link":               {link: true, wantCommit: "vendor/x"},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			if out, err := exec.Command("git", "-C", root, "init", "-q").CombinedOutput(); err != nil {
				t.Fatalf("git init: %v\n%s", err, out)
			}
			sourcePath := filepath.Join(root, ".skillshare", "skills")
			key, dir := "x", filepath.Join(sourcePath, "x")
			if tt.link {
				key, dir = "team/x", filepath.Join(root, "vendor", "x")
			}
			for _, d := range []string{sourcePath, dir} {
				if err := os.MkdirAll(d, 0755); err != nil {
					t.Fatal(err)
				}
			}
			if tt.link {
				if err := os.Symlink(filepath.Join(root, "vendor"), filepath.Join(sourcePath, "team")); err != nil {
					t.Skipf("cannot create links here: %v", err)
				}
			}
			if tt.rootIgnore {
				if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte("dist/\n.skillshare/skills/\n"), 0644); err != nil {
					t.Fatal(err)
				}
			}
			store := install.NewMetadataStore()
			store.Set(key, &install.MetadataEntry{Source: filepath.Join(t.TempDir(), "x"), Type: "local"})

			commit, warnings := SharingNotes(root, &ProjectConfig{}, store, sourcePath, []string{key})

			if got := strings.Join(commit, " "); got != tt.wantCommit {
				t.Errorf("commit = %q, want %q", got, tt.wantCommit)
			}
			if got := strings.Join(warnings, " "); (got == "") != (tt.wantInWarn == "") || !strings.Contains(got, tt.wantInWarn) {
				t.Errorf("warnings = %q, want %q", got, tt.wantInWarn)
			}
		})
	}
}

// Its record says where to update it from, so it follows a folder moved by
// hand, and nothing tells the user that config.yaml misses it.
func TestReconcileProjectSkills_FolderOfThisMachineNeedsNoEntry(t *testing.T) {
	root, cfg, store := movedFolderSkill(t)
	skills := filepath.Join(root, ".skillshare", "skills")

	if err := ReconcileProjectSkills(root, cfg, store, skills); err != nil {
		t.Fatal(err)
	}

	if store.GetByPath("team/x") == nil {
		t.Errorf("record did not follow the moved folder: %v", store.List())
	}
	if len(cfg.Skills) != 0 {
		t.Errorf("config skills = %+v, want none", cfg.Skills)
	}
	if got := UndeclaredProjectSkills(cfg, store, skills); len(got) != 0 {
		t.Errorf("reported as missing from config.yaml: %v", got)
	}
}

// An entry that an earlier release wrote goes on deciding after a move.
func TestReconcileProjectSkills_MovedFolderSkillKeepsItsEntry(t *testing.T) {
	root, cfg, store := movedFolderSkill(t)
	cfg.Skills = []SkillEntry{{Name: "x", Source: store.GetByPath("x").Source}}

	if err := ReconcileProjectSkills(root, cfg, store, filepath.Join(root, ".skillshare", "skills")); err != nil {
		t.Fatal(err)
	}

	if len(cfg.Skills) != 1 || cfg.Skills[0].FullName() != "team/x" {
		t.Errorf("config skills = %+v, want the entry at team/x", cfg.Skills)
	}
	if ignored, err := install.GitignoreContains(filepath.Join(root, ".skillshare", ".gitignore"), "skills/team/x"); err != nil || !ignored {
		t.Errorf("a declared skill is not ignored by Git (err %v)", err)
	}
}

// movedFolderSkill returns a project where skill x, installed from a folder of
// this machine, was moved by hand to team/x.
func movedFolderSkill(t *testing.T) (root string, cfg *ProjectConfig, store *install.MetadataStore) {
	t.Helper()
	root = t.TempDir()
	skills := filepath.Join(root, ".skillshare", "skills")
	moved := filepath.Join(skills, "team", "x")
	if err := os.MkdirAll(moved, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(moved, "SKILL.md"), []byte("---\nname: x\n---\n"), 0644); err != nil {
		t.Fatal(err)
	}
	hashes, err := install.ComputeFileHashes(moved)
	if err != nil {
		t.Fatal(err)
	}
	store = install.NewMetadataStore()
	store.Set("x", &install.MetadataEntry{Source: filepath.Join(t.TempDir(), "x"), Type: "local", FileHashes: hashes})
	return root, &ProjectConfig{Targets: []ProjectTargetEntry{{Name: "claude"}}}, store
}
