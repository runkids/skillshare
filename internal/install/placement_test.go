package install

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/audit"
)

// skillInstalls returns each way to install the skill "demo" with body.
func skillInstalls(t *testing.T, body string) map[string]func(dest string, opts InstallOptions) error {
	t.Helper()
	repo := configGroupRemote(t, map[string]string{"demo/SKILL.md": body, "demo/ref/a.md": "a\n"}, nil)
	whole := configGroupRemote(t, map[string]string{"SKILL.md": body, "ref/a.md": "a\n"}, nil)
	local := t.TempDir()
	writeTree(t, local, map[string]string{"SKILL.md": body, "ref/a.md": "a\n"})
	direct := func(raw string) func(string, InstallOptions) error {
		return func(dest string, opts InstallOptions) error {
			source, err := ParseSource(raw)
			if err != nil {
				t.Fatal(err)
			}
			_, err = Install(source, dest, opts)
			return err
		}
	}
	return map[string]func(string, InstallOptions) error{
		"local":  direct(local),
		"whole":  direct(fileURL(whole)),
		"subdir": direct(fileURL(repo) + "//demo"),
		"discovered": func(dest string, opts InstallOptions) error {
			source, err := ParseSource(fileURL(repo))
			if err != nil {
				t.Fatal(err)
			}
			discovery, err := DiscoverFromGit(source)
			if err != nil {
				t.Fatal(err)
			}
			defer CleanupDiscovery(discovery)
			_, err = InstallFromDiscovery(discovery, discovery.Skills[0], dest, opts)
			return err
		},
	}
}

// A process killed at the audit question must not leave the skill for sync.
func TestInstall_NothingInSourceDuringTheAudit(t *testing.T) {
	for name, install := range skillInstalls(t, flaggedSkill) {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			asked := false
			err := install(filepath.Join(root, "demo"), InstallOptions{SourceDir: root, AuditThreshold: audit.SeverityHigh, AuditConfirm: func(gate *AuditGateResult) (bool, error) {
				asked = gate.Name == "demo"
				if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
					t.Errorf("in the source while asking: %v, %v", entries, err)
				}
				return true, nil
			}})
			if err != nil || !asked || !LoadMetadataOrNew(root).Has("demo") {
				t.Errorf("asked = %v, err = %v", asked, err)
			}
		})
	}
}

// An earlier run that could not save its records is finished by the same install.
func TestInstall_RecordsTheSameFolder(t *testing.T) {
	for name, install := range skillInstalls(t, cleanSkill) {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			dest := filepath.Join(root, "demo")
			if err := install(dest, InstallOptions{SourceDir: root}); err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(MetadataPath(root)); err != nil {
				t.Fatal(err)
			}
			writeTree(t, dest, map[string]string{".DS_Store": "opened in Finder"})
			before, err := os.Stat(dest)
			if err != nil {
				t.Fatal(err)
			}
			if err := install(dest, InstallOptions{SourceDir: root}); err != nil {
				t.Fatal(err)
			}
			if !LoadMetadataOrNew(root).Has("demo") {
				t.Error("no record")
			}
			if after, err := os.Stat(dest); err != nil || !os.SameFile(before, after) {
				t.Errorf("the folder was replaced: %v", err)
			}
		})
	}
}

func TestInstall_KeepsAnotherFolderWithoutRecord(t *testing.T) {
	for change, edit := range map[string]func(t *testing.T, dest string){
		"edited": func(t *testing.T, dest string) {
			writeTree(t, dest, map[string]string{"SKILL.md": cleanSkill + "mine\n"})
		},
		"extra file": func(t *testing.T, dest string) { writeTree(t, dest, map[string]string{"notes.md": "mine\n"}) },
		"checkout": func(t *testing.T, dest string) {
			writeTree(t, dest, map[string]string{".git/HEAD": "ref: refs/heads/main\n"})
		},
		"nested checkout": func(t *testing.T, dest string) {
			writeTree(t, dest, map[string]string{"ref/.git/HEAD": "ref: refs/heads/main\n"})
		},
		"empty folder": func(t *testing.T, dest string) {
			if err := os.Mkdir(filepath.Join(dest, "drafts"), 0o755); err != nil {
				t.Fatal(err)
			}
		},
		"linked file": func(t *testing.T, dest string) {
			mine := filepath.Join(t.TempDir(), "a.md")
			writeTree(t, filepath.Dir(mine), map[string]string{"a.md": "a\n"})
			if err := os.Remove(filepath.Join(dest, "ref", "a.md")); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(mine, filepath.Join(dest, "ref", "a.md")); err != nil {
				t.Skip(err)
			}
		},
		"linked folder": func(t *testing.T, dest string) {
			if err := os.Symlink(t.TempDir(), filepath.Join(dest, "assets")); err != nil {
				t.Skip(err)
			}
		},
	} {
		for name, install := range skillInstalls(t, cleanSkill) {
			t.Run(change+"/"+name, func(t *testing.T) {
				root := t.TempDir()
				dest := filepath.Join(root, "demo")
				writeTree(t, dest, map[string]string{"SKILL.md": cleanSkill, "ref/a.md": "a\n"})
				edit(t, dest)
				before, err := os.ReadDir(dest)
				if err != nil {
					t.Fatal(err)
				}
				err = install(dest, InstallOptions{SourceDir: root})
				if err == nil || !strings.Contains(err.Error(), "already exists") {
					t.Errorf("err = %v, want already exists", err)
				}
				if after, err := os.ReadDir(dest); err != nil || len(after) != len(before) {
					t.Errorf("folder = %v, %v, want %v", after, err, before)
				}
				if LoadMetadataOrNew(root).Has("demo") {
					t.Error("recorded another folder")
				}
			})
		}
	}
}

// The same files are not enough when the folder is accounted for otherwise.
func TestInstall_RefusesTheSameFolder(t *testing.T) {
	files := map[string]string{"SKILL.md": cleanSkill, "ref/a.md": "a\n"}
	record := func(name string, entry *MetadataEntry) func(string, *InstallOptions) {
		return func(root string, _ *InstallOptions) {
			store := NewMetadataStore()
			store.Set(name, entry)
			if err := store.Save(root); err != nil {
				t.Fatal(err)
			}
		}
	}
	for reason, prepare := range map[string]func(root string, opts *InstallOptions){
		"recorded from a folder": record("demo", &MetadataEntry{Source: "/elsewhere", Type: "local"}),
		"holds another skill":    record("demo/ref", &MetadataEntry{Source: "/elsewhere", Type: "local", Group: "demo"}),
		"no records kept":        func(_ string, opts *InstallOptions) { opts.NoMetadata = true },
		"staged by caller":       func(root string, opts *InstallOptions) { opts.AuditAcceptPath = filepath.Join(root, "other") },
	} {
		for name, install := range skillInstalls(t, cleanSkill) {
			t.Run(reason+"/"+name, func(t *testing.T) {
				root := t.TempDir()
				dest := filepath.Join(root, "demo")
				writeTree(t, dest, files)
				opts := InstallOptions{SourceDir: root}
				prepare(root, &opts)
				before := LoadMetadataOrNew(root).Get("demo")
				if err := install(dest, opts); err == nil || !strings.Contains(err.Error(), "already") {
					t.Errorf("err = %v, want already exists", err)
				}
				if after := LoadMetadataOrNew(root).Get("demo"); (before == nil) != (after == nil) || after != nil && after.Source != before.Source {
					t.Errorf("record = %+v, want %+v", after, before)
				}
			})
		}
	}
}

// A stopped batch leaves the folder to the run that finishes it.
func TestInstall_StoppedBatchLeavesTheSameFolder(t *testing.T) {
	for name, install := range skillInstalls(t, cleanSkill) {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			dest := filepath.Join(root, "demo")
			writeTree(t, dest, map[string]string{"SKILL.md": cleanSkill, "ref/a.md": "a\n"})
			batch := NewMetadataBatch(root, MetadataBatchOptions{Stop: func() bool { return true }})
			batch.Halted()
			if err := install(dest, batch.InstallOptions(InstallOptions{SourceDir: root})); !errors.Is(err, ErrNotAttempted) {
				t.Errorf("err = %v, want not attempted", err)
			}
		})
	}
}

// A folder that holds the skills source, chosen from a list, must not copy the
// installed skill into its new version.
func TestInstallFromDiscovery_ForceDoesNotCopyTheInstalledSkill(t *testing.T) {
	src := t.TempDir()
	writeDemoSkill(t, src, cleanSkill)
	root := filepath.Join(src, "installed")
	dest := filepath.Join(root, "demo")
	discovery := &DiscoveryResult{RepoPath: src, Skills: []SkillInfo{{Name: "demo", Path: "."}}, Source: &Source{Type: SourceTypeLocalPath, Path: src, Raw: src}}
	for range 2 {
		if _, err := InstallFromDiscovery(discovery, discovery.Skills[0], dest, InstallOptions{SourceDir: root, SkipAudit: true, Force: true}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(filepath.Join(dest, "installed", "demo")); !os.IsNotExist(err) {
		t.Errorf("the installed skill was copied into itself: %v", err)
	}
}

// keepLineEndings lets a hand-written file equal its checkout on Windows, where
// Git makes the line endings CRLF.
func keepLineEndings(t *testing.T) {
	t.Helper()
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "core.autocrlf")
	t.Setenv("GIT_CONFIG_VALUE_0", "false")
}

func TestInstall_BlockedAuditKeepsTheFolderWithoutRecord(t *testing.T) {
	keepLineEndings(t)
	for name, install := range skillInstalls(t, flaggedSkill) {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			dest := filepath.Join(root, "demo")
			writeTree(t, dest, map[string]string{"SKILL.md": flaggedSkill, "ref/a.md": "a\n"})
			err := install(dest, InstallOptions{SourceDir: root, AuditThreshold: audit.SeverityHigh})
			if !errors.Is(err, audit.ErrBlocked) || LoadMetadataOrNew(root).Has("demo") {
				t.Errorf("err = %v, recorded = %v", err, LoadMetadataOrNew(root).Has("demo"))
			}
			if _, err := os.Stat(filepath.Join(dest, "ref", "a.md")); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestDiscoveredAgent_RecordsTheSameFile(t *testing.T) {
	for _, tc := range []struct {
		have, action string
		recorded     bool
	}{{"# reviewer\n", "installed", false}, {"# mine\n", "skipped", false}, {"# reviewer\n", "skipped", true}} {
		discovery, agent := agentDiscoveryFixture(t, "# reviewer\n")
		root := t.TempDir()
		writeTree(t, root, map[string]string{"team/reviewer.md": tc.have})
		if tc.recorded {
			store := NewMetadataStore()
			store.Set("team/reviewer", &MetadataEntry{Source: "elsewhere", Kind: "agent", Group: "team"})
			if err := store.Save(root); err != nil {
				t.Fatal(err)
			}
		}
		before, err := os.Stat(filepath.Join(root, "team", "reviewer.md"))
		if err != nil {
			t.Fatal(err)
		}
		result, err := InstallAgentFromDiscovery(discovery, agent, root, InstallOptions{SourceDir: root})
		if after, statErr := os.Stat(filepath.Join(root, "team", "reviewer.md")); statErr != nil || !os.SameFile(before, after) {
			t.Errorf("%q: the file was replaced: %v", tc.have, statErr)
		}
		if err != nil || result.Action != tc.action {
			t.Fatalf("%q: %+v, %v, want %s", tc.have, result, err, tc.action)
		}
		if got := len(LoadMetadataOrNew(root).Entries) == 1; got != (tc.recorded || tc.action == "installed") {
			t.Errorf("%q: recorded = %v", tc.have, got)
		}
		if data, err := os.ReadFile(filepath.Join(root, "team", "reviewer.md")); err != nil || string(data) != tc.have {
			t.Errorf("file = %q, %v, want %q", data, err, tc.have)
		}
	}
}

// A hand-written skill or agent is no source of itself: it stays without a
// record, and --force still replaces it by its own copy.
func TestInstall_FromItself(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{"own/SKILL.md": cleanSkill, "own/notes.md": "mine\n", "reviewer.md": "# reviewer\n"}
	writeTree(t, root, files)
	dest := filepath.Join(root, "own")
	discovery := &DiscoveryResult{RepoPath: root, Source: &Source{Type: SourceTypeLocalPath, Path: root, Raw: root},
		Skills: []SkillInfo{{Name: "own", Path: "own"}}, Agents: []AgentInfo{{Name: "reviewer", Path: "reviewer.md", FileName: "reviewer.md"}}}
	installs := map[string]func(InstallOptions) error{
		"path": func(opts InstallOptions) error {
			_, err := Install(&Source{Type: SourceTypeLocalPath, Path: dest, Raw: dest, Name: "own"}, dest, opts)
			return err
		},
		"selected": func(opts InstallOptions) error {
			_, err := InstallFromDiscovery(discovery, discovery.Skills[0], dest, opts)
			return err
		},
	}
	for name, install := range installs {
		if err := install(InstallOptions{SourceDir: root}); err == nil || !strings.Contains(err.Error(), "already exists") {
			t.Errorf("%s: err = %v, want already exists", name, err)
		}
	}
	if result, err := InstallAgentFromDiscovery(discovery, discovery.Agents[0], root, InstallOptions{SourceDir: root}); err != nil || result.Action != "skipped" {
		t.Errorf("agent = %+v, %v, want skipped", result, err)
	}
	if entries := LoadMetadataOrNew(root).Entries; len(entries) != 0 {
		t.Errorf("records = %v, want none", entries)
	}
	if err := installs["selected"](InstallOptions{SourceDir: root, Force: true}); err != nil {
		t.Errorf("--force: %v", err)
	}
	for file, want := range files {
		if data, err := os.ReadFile(filepath.Join(root, file)); err != nil || string(data) != want {
			t.Errorf("%s = %q, %v, want %q", file, data, err, want)
		}
	}
}

func TestSpelledOnDisk(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{"Group/Demo/SKILL.md": cleanSkill})
	for path, want := range map[string]bool{"Group/Demo": true, "Group/demo": false, "group/Demo": false} {
		if got := spelledOnDisk(root, filepath.Join(root, filepath.FromSlash(path))); got != want {
			t.Errorf("%s = %v, want %v", path, got, want)
		}
	}
}

func TestInstall_FolderWithoutRecordInAnotherCase(t *testing.T) {
	root := t.TempDir()
	writeTree(t, filepath.Join(root, "Demo"), map[string]string{"SKILL.md": cleanSkill, "ref/a.md": "a\n"})
	if _, err := os.Stat(filepath.Join(root, "demo")); err != nil {
		t.Skip("this disk tells letter case apart")
	}
	for name, install := range skillInstalls(t, cleanSkill) {
		if err := install(filepath.Join(root, "demo"), InstallOptions{SourceDir: root}); err == nil || !strings.Contains(err.Error(), "already exists") {
			t.Errorf("%s: err = %v, want already exists", name, err)
		}
	}
}

func TestSameSkillFolder_MetadataFile(t *testing.T) {
	staged, dir := t.TempDir(), t.TempDir()
	writeTree(t, staged, map[string]string{"SKILL.md": cleanSkill, MetadataFileName: "theirs\n"})
	writeTree(t, dir, map[string]string{"SKILL.md": cleanSkill, MetadataFileName: "theirs\n"})
	if !sameSkillFolder(staged, dir) {
		t.Error("an equal folder counts as another one")
	}
	writeTree(t, dir, map[string]string{MetadataFileName: "mine\n"})
	if sameSkillFolder(staged, dir) {
		t.Error("another metadata file counts as the same folder")
	}
}

func TestGitTimeoutError(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 0)
	defer cancel()
	<-ctx.Done()
	killed := errors.New("signal: killed")
	if got := gitTimeoutError(ctx, killed); !strings.Contains(got.Error(), "3 minutes") {
		t.Errorf("err = %v, want the time limit", got)
	}
	if got := gitTimeoutError(context.Background(), killed); got != killed {
		t.Errorf("err = %v, want git's own", got)
	}
}
