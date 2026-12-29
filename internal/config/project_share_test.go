package config

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/install"
	"skillshare/internal/utils"
)

// Teammates get an installed skill from config.yaml or from its committed
// files. What config.yaml and .gitignore already say stays as it is.
func TestReconcileProjectInstall_SharesSkillWithTeammates(t *testing.T) {
	const remote = "github.com/team/skills/x"
	local := filepath.Join(t.TempDir(), "x")
	for name, tt := range map[string]struct {
		configIsLocal bool
		declared      string // source config.yaml lists before the install
		byHand        bool   // the user wrote that entry, so nothing was installed yet
		entry         install.MetadataEntry
		checkout      bool // the installed folder has its own .git
		committed     bool // Git tracks the skill's files
		outside       bool // the skills folder is outside the project, in another repository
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
		"folder declared by hand":       {declared: local, byHand: true, entry: install.MetadataEntry{Source: local, Type: "local"}, wantDeclared: local, wantIgnored: true, wantWarning: "path of this machine"},
		"repository on this machine":    {entry: install.MetadataEntry{Source: "file:///home/me/x", Type: "git"}, wantDeclared: "file:///home/me/x", wantIgnored: true, wantWarning: "a URL they can reach"},
		"repository on this drive":      {entry: install.MetadataEntry{Source: "file://C:/me/x", Type: "git"}, wantDeclared: "file://C:/me/x", wantIgnored: true, wantWarning: "a URL they can reach"},
		"remote with a login":           {entry: install.MetadataEntry{Source: "https://user:s3cret@example.com/x.git", Type: "git"}, wantDeclared: "https://example.com/x.git", wantIgnored: true, wantWarning: "their own access"},
		"login written before":          {declared: "https://user:s3cret@example.com/x.git", entry: install.MetadataEntry{Source: "https://user:s3cret@example.com/x.git", Type: "git"}, wantDeclared: "https://user:s3cret@example.com/x.git", wantIgnored: true},
		"repository on a server":        {entry: install.MetadataEntry{Source: "file://server/team/x", Type: "git"}, wantDeclared: "file://server/team/x", wantIgnored: true},
		"outside the project":           {outside: true, committed: true, entry: install.MetadataEntry{Source: remote, Type: "github"}, wantDeclared: remote},
		"folder, outside the project":   {outside: true, entry: install.MetadataEntry{Source: local, Type: "local"}, wantDeclared: local, wantWarning: "outside the project"},
		"declared, committed, replaced": {declared: "github.com/acme/skills/old", committed: true, entry: install.MetadataEntry{Source: remote, Type: "github"}, wantDeclared: remote, wantIgnored: true},
		"committed, then from a remote": {committed: true, entry: install.MetadataEntry{Source: remote, Type: "github"}, wantCommit: true},
		"local config, remote":          {configIsLocal: true, entry: install.MetadataEntry{Source: remote, Type: "github"}, wantDeclared: remote, wantCommit: true},
		"local config, folder":          {configIsLocal: true, entry: install.MetadataEntry{Source: local, Type: "local"}, wantCommit: true},
		"local config, earlier install": {configIsLocal: true, declared: remote, entry: install.MetadataEntry{Source: remote, Type: "github"}, wantDeclared: remote, wantIgnored: true, wantWarning: "remove the rule at"},
		"local config, tracked repo":    {configIsLocal: true, entry: install.MetadataEntry{Source: remote, Type: "github", Tracked: true}, checkout: true, wantDeclared: remote, wantIgnored: true, wantWarning: "without --track"},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			dir := filepath.Join(root, ".skillshare")
			sourcePath, repo := filepath.Join(dir, "skills"), root
			if tt.outside {
				repo = t.TempDir()
				sourcePath = filepath.Join(repo, "skills")
			}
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
				if out, err := exec.Command("git", append([]string{"-C", repo}, args...)...).CombinedOutput(); err != nil {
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
			if tt.declared != "" {
				cfg.Skills = []SkillEntry{{Name: "x", Source: tt.declared}}
			}
			if tt.declared != "" && !tt.byHand { // as an earlier install left it
				ignored = append(ignored, "skills/x/")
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
		rootIgnore             string
		link                   string // what of the source is a link into the project
		file                   string // one more file of the skill
		wantCommit, wantInWarn string
	}{
		"ignored by the project's own rule": {rootIgnore: "dist/\n.skillshare/skills/\n", wantInWarn: "ROOT/.gitignore:2"},
		"one file ignored":                  {rootIgnore: "lib/\n", wantCommit: ".skillshare/skills/x", wantInWarn: "ignores lib/run.sh by the rule at ROOT/.gitignore:1"},
		"several files ignored":             {rootIgnore: "lib/\n*.md\n!SKILL.md\n", wantCommit: ".skillshare/skills/x", wantInWarn: " and 1 more"},
		"file name Git reads as a pattern":  {rootIgnore: "*x).sh\n", file: ":(x).sh", wantCommit: ".skillshare/skills/x", wantInWarn: "by the rule at ROOT/.gitignore:1"},
		"files kept by a later rule":        {rootIgnore: "*.sh\n!run.sh\n", wantCommit: ".skillshare/skills/x"},
		"file manager's own file":           {rootIgnore: ".DS_Store\n", wantCommit: ".skillshare/skills/x"},
		"below a source link":               {link: "team", wantCommit: "vendor/x"},
		"the skill is a source link":        {link: "team/x", wantCommit: "vendor/x"},
	} {
		t.Run(name, func(t *testing.T) {
			if tt.file != "" && runtime.GOOS == "windows" {
				t.Skip("Windows does not allow this file name")
			}
			root := t.TempDir()
			if out, err := exec.Command("git", "-C", root, "init", "-q").CombinedOutput(); err != nil {
				t.Fatalf("git init: %v\n%s", err, out)
			}
			sourcePath := filepath.Join(root, ".skillshare", "skills")
			key, dir := "x", filepath.Join(sourcePath, "x")
			if tt.link != "" {
				key, dir = "team/x", filepath.Join(root, "vendor", "x")
			}
			for _, d := range []string{sourcePath, dir} {
				if err := os.MkdirAll(d, 0755); err != nil {
					t.Fatal(err)
				}
			}
			if tt.link != "" {
				at := filepath.Join(sourcePath, filepath.FromSlash(tt.link))
				if err := os.MkdirAll(filepath.Dir(at), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(filepath.Join(root, "vendor", strings.TrimPrefix(strings.TrimPrefix(tt.link, "team"), "/")), at); err != nil {
					t.Skipf("cannot create links here: %v", err)
				}
			}
			files := map[string]string{filepath.Join(root, ".gitignore"): tt.rootIgnore}
			for _, file := range []string{"SKILL.md", "notes.md", "lib/run.sh", ".DS_Store"} {
				files[filepath.Join(dir, filepath.FromSlash(file))] = "x"
			}
			if tt.file != "" {
				files[filepath.Join(dir, tt.file)] = "x"
			}
			for path, content := range files {
				if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(content), 0644); err != nil {
					t.Fatal(err)
				}
			}
			store := install.NewMetadataStore()
			store.Set(key, &install.MetadataEntry{Source: filepath.Join(t.TempDir(), "x"), Type: "local"})

			commit, warnings := SharingNotes(root, &ProjectConfig{}, store, sourcePath, []string{key})

			if got := strings.Join(commit, " "); got != tt.wantCommit {
				t.Errorf("commit = %q, want %q", got, tt.wantCommit)
			}
			top, err := filepath.EvalSymlinks(root)
			if err != nil {
				t.Fatal(err)
			}
			wantInWarn := strings.ReplaceAll(tt.wantInWarn, "ROOT/.gitignore", utils.FoldHomePath(filepath.Join(top, ".gitignore")))
			if got := strings.Join(warnings, " "); (got == "") != (wantInWarn == "") || !strings.Contains(got, wantInWarn) {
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
	if got := UndeclaredProjectSkills(root, cfg, store, skills); len(got) != 0 {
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

// `install -p` writes ignore lines as it goes, before the reconcile.
func TestIgnoreProjectSkills_LocalConfigKeepsFilesVisible(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".skillshare")
	skills := filepath.Join(dir, "skills")
	for _, d := range []string{"plain", filepath.Join("_repo", ".git")} {
		if err := os.MkdirAll(filepath.Join(skills, d), 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := install.UpdateGitIgnoreFiles(dir, []string{"/config.yaml"}); err != nil {
		t.Fatal(err)
	}

	if err := IgnoreProjectSkills(root, skills, []string{"plain", "_repo"}); err != nil {
		t.Fatal(err)
	}

	for name, want := range map[string]bool{"plain": false, "_repo": true} {
		if got, err := install.GitignoreContains(filepath.Join(dir, ".gitignore"), "skills/"+name); err != nil || got != want {
			t.Errorf("%s ignored = %v (%v), want %v", name, got, err, want)
		}
	}
}

// The lockfile is committed while config.yaml is not, so this machine's config
// does not say which pins are still in use.
func TestWriteProjectLock_LocalConfigKeepsTeammatesPins(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".skillshare")
	pin := install.LockEntry{Source: "github.com/a/b/theirs", Commit: "v1"}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	for _, configIsLocal := range []bool{true, false} {
		if err := (&install.Lock{Skills: map[string]install.LockEntry{"theirs": pin}}).Save(dir); err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(filepath.Join(dir, ".gitignore")); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		if configIsLocal {
			if err := install.UpdateGitIgnoreFiles(dir, []string{"/config.yaml"}); err != nil {
				t.Fatal(err)
			}
		}

		if err := WriteProjectLock(root, &ProjectConfig{}, install.NewMetadataStore(), filepath.Join(dir, "skills")); err != nil {
			t.Fatal(err)
		}

		lock, err := install.LoadLock(dir)
		if err != nil {
			t.Fatal(err)
		}
		if _, kept := lock.Skills["theirs"]; kept != configIsLocal {
			t.Errorf("local config %v: pin kept = %v", configIsLocal, kept)
		}
	}
}

// A pin of the source it had before says nothing about the skill there now.
func TestWriteProjectLock_LocalConfigDropsPinOfReplacedSource(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".skillshare")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := install.UpdateGitIgnoreFiles(dir, []string{"/config.yaml"}); err != nil {
		t.Fatal(err)
	}
	if err := (&install.Lock{Skills: map[string]install.LockEntry{"x": {Source: "github.com/a/b/x", Commit: "v1"}}}).Save(dir); err != nil {
		t.Fatal(err)
	}
	cfg := &ProjectConfig{Skills: []SkillEntry{{Name: "x", Source: "/home/me/x"}}}

	if err := WriteProjectLock(root, cfg, install.NewMetadataStore(), filepath.Join(dir, "skills")); err != nil {
		t.Fatal(err)
	}

	if lock, err := install.LoadLock(dir); err != nil || len(lock.Skills) != 0 {
		t.Errorf("pins = %v (%v), want none", lock.Skills, err)
	}
}

// Committed files reach teammates only when they are in the project's repository.
func TestUndeclaredProjectSkills_LeavesOutCommittedOnes(t *testing.T) {
	for _, outside := range []bool{false, true} {
		root := t.TempDir()
		repo := root
		if outside {
			repo = t.TempDir()
		}
		skills := filepath.Join(repo, "skills")
		if err := os.MkdirAll(filepath.Join(skills, "x"), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(skills, "x", "SKILL.md"), []byte("x"), 0644); err != nil {
			t.Fatal(err)
		}
		for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}} {
			if out, err := exec.Command("git", append([]string{"-C", repo}, args...)...).CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v\n%s", args, err, out)
			}
		}
		store := install.NewMetadataStore()
		store.Set("x", &install.MetadataEntry{Source: "github.com/acme/x"})

		if got := UndeclaredProjectSkills(root, &ProjectConfig{}, store, skills); (len(got) == 1) != outside {
			t.Errorf("outside the project %v: undeclared = %v", outside, got)
		}
	}
}

func TestSharingNotes_JudgesTheSkillItself(t *testing.T) {
	root := t.TempDir()
	skills := filepath.Join(root, ".skillshare", "skills")
	for _, name := range []string{"mine", "x"} {
		if err := os.MkdirAll(filepath.Join(skills, name), 0755); err != nil {
			t.Fatal(err)
		}
	}
	store := install.NewMetadataStore()
	store.Set("mine", &install.MetadataEntry{}) // written by hand, with a record of its targets
	store.Set("x", &install.MetadataEntry{Source: "/home/me/x", Type: "local"})
	cfg := &ProjectConfig{Skills: []SkillEntry{{Name: "x", Kind: "agent", Source: "github.com/acme/x"}}}

	commit, warnings := SharingNotes(root, cfg, store, skills, []string{"mine", "x"})

	if !slices.Equal(commit, []string{".skillshare/skills/x"}) || len(warnings) != 0 {
		t.Errorf("commit = %v, warnings = %v, want only the folder of x", commit, warnings)
	}
}

// A copy deleted by hand leaves this machine's config and takes its pin along.
func TestReconcileProjectSkills_LocalConfigDropsPinOfDeletedSkill(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".skillshare")
	skills := filepath.Join(dir, "skills")
	if err := os.MkdirAll(filepath.Join(skills, "other"), 0755); err != nil { // an empty source may be an unmounted one
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skills, "other", "SKILL.md"), []byte("---\nname: other\n---\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := install.UpdateGitIgnoreFiles(dir, []string{"/config.yaml"}); err != nil {
		t.Fatal(err)
	}
	mine := install.LockEntry{Source: "github.com/a/b/mine", Commit: "v1"}
	theirs := install.LockEntry{Source: "github.com/a/b/theirs", Commit: "v1"}
	if err := (&install.Lock{Skills: map[string]install.LockEntry{"mine": mine, "theirs": theirs}}).Save(dir); err != nil {
		t.Fatal(err)
	}
	cfg := &ProjectConfig{Targets: []ProjectTargetEntry{{Name: "claude"}}, Skills: []SkillEntry{{Name: "mine", Source: mine.Source}}}
	store := install.NewMetadataStore()
	store.Set("mine", &install.MetadataEntry{Source: mine.Source})

	if err := ReconcileProjectSkills(root, cfg, store, skills); err != nil {
		t.Fatal(err)
	}

	if lock, err := install.LoadLock(dir); err != nil || !slices.Equal(slices.Collect(maps.Keys(lock.Skills)), []string{"theirs"}) {
		t.Errorf("pins = %v (%v), want only the teammate's", lock.Skills, err)
	}
}
