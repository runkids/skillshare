package sync

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
)

// switchFixture copies the source skills notes and team/guide to a target, as
// a copy-mode sync does. switchSync then syncs the target in symlink mode.
func switchFixture(t *testing.T) (source, target string) {
	t.Helper()
	root := t.TempDir()
	source, target = filepath.Join(root, "source"), filepath.Join(root, "target")
	writeSwitchFile(t, filepath.Join(source, "notes", "SKILL.md"), "shared")
	writeSwitchFile(t, filepath.Join(source, "team", "guide", "SKILL.md"), "shared")
	skills, err := DiscoverSourceSkills(source)
	if err != nil {
		t.Fatal(err)
	}
	if res := SyncSkillTarget(SkillTarget{Name: "claude", Target: switchTarget(target, "copy"), Mode: "copy"}, skills, SkillRunOptions{Source: source}); res.Err != nil {
		t.Fatal(res.Err)
	}
	return source, target
}

func switchTarget(path, mode string) config.TargetConfig {
	return config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: path, Mode: mode}}
}

func switchSync(source, target string, force bool) error {
	return SyncSkillTarget(SkillTarget{Name: "claude", Target: switchTarget(target, "symlink"), Mode: "symlink"}, nil, SkillRunOptions{Source: source, Force: force}).Err
}

func writeSwitchFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func assertSwitchFile(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || string(got) != want {
		t.Errorf("%s = %q, %v; want %q", path, got, err, want)
	}
}

func assertRefused(t *testing.T, err error, target string, names ...string) {
	t.Helper()
	if err == nil {
		t.Fatal("sync replaced the target")
	}
	for _, name := range names {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error %q does not name %s", err, name)
		}
	}
	if _, statErr := os.Stat(filepath.Join(target, ManifestFile)); statErr != nil {
		t.Errorf("a refused switch removed the manifest: %v", statErr)
	}
}

func TestSymlinkSwitch_RefusesBeforeMovingAnything(t *testing.T) {
	source, target := switchFixture(t)
	writeSwitchFile(t, filepath.Join(source, "mine", "SKILL.md"), "source version")
	writeSwitchFile(t, filepath.Join(target, "mine", "SKILL.md"), "local version")
	writeSwitchFile(t, filepath.Join(target, "team__guide", "SKILL.md"), "edited copy")
	writeSwitchFile(t, filepath.Join(target, "another", "SKILL.md"), "only here")

	assertRefused(t, switchSync(source, target, false), target, "mine/SKILL.md", "team__guide/SKILL.md")
	assertSwitchFile(t, filepath.Join(target, "mine", "SKILL.md"), "local version")
	assertSwitchFile(t, filepath.Join(target, "team__guide", "SKILL.md"), "edited copy")
	if _, err := os.Stat(filepath.Join(source, "another")); err == nil {
		t.Error("a refused switch moved a file into the source")
	}

	if err := switchSync(source, target, true); err != nil {
		t.Fatal(err)
	}
	assertSwitchFile(t, filepath.Join(target, "mine", "SKILL.md"), "source version")
	assertSwitchFile(t, filepath.Join(source, "team", "guide", "SKILL.md"), "shared")
	assertSwitchFile(t, filepath.Join(source, "another", "SKILL.md"), "only here")
}

// A file added to a nested skill's copy goes to that skill, and a new local
// skill moves as before. Finder's files never stop the switch.
func TestSymlinkSwitch_MovesLocalFiles(t *testing.T) {
	source, target := switchFixture(t)
	writeSwitchFile(t, filepath.Join(target, "team__guide", "extra.md"), "added")
	writeSwitchFile(t, filepath.Join(target, "mine", "SKILL.md"), "mine")
	writeSwitchFile(t, filepath.Join(source, ".DS_Store"), "a")
	writeSwitchFile(t, filepath.Join(target, ".DS_Store"), "b")

	if err := switchSync(source, target, false); err != nil {
		t.Fatal(err)
	}
	assertSwitchFile(t, filepath.Join(source, "team", "guide", "extra.md"), "added")
	assertSwitchFile(t, filepath.Join(source, "mine", "SKILL.md"), "mine")
	for _, name := range []string{"team__guide", ManifestFile} {
		if _, err := os.Lstat(filepath.Join(source, name)); err == nil {
			t.Errorf("%s was moved into the source", name)
		}
	}
	if CheckStatus(target, source) != StatusLinked {
		t.Error("target is not linked to the source")
	}
}

// The source moved on after the last copy: the copy is still unedited.
func TestSymlinkSwitch_StaleCopyIsNotAnEdit(t *testing.T) {
	source, target := switchFixture(t)
	writeSwitchFile(t, filepath.Join(source, "notes", "SKILL.md"), "newer")
	if err := switchSync(source, target, false); err != nil {
		t.Fatal(err)
	}
	assertSwitchFile(t, filepath.Join(target, "notes", "SKILL.md"), "newer")
}

func TestSymlinkSwitch_RefusesLinkToFolderElsewhere(t *testing.T) {
	for _, name := range []string{"other", "notes"} { // new to the source, and a source skill's name
		t.Run(name, func(t *testing.T) {
			source, target := switchFixture(t)
			other := filepath.Join(t.TempDir(), "other")
			writeSwitchFile(t, filepath.Join(other, "SKILL.md"), "other tool")
			if err := os.RemoveAll(filepath.Join(target, name)); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(other, filepath.Join(target, name)); err != nil {
				t.Skipf("symlinks unavailable: %v", err)
			}
			assertRefused(t, switchSync(source, target, false), target, "links to other folders cannot move into the source: "+name)
			if _, err := os.Lstat(filepath.Join(source, "other")); err == nil {
				t.Error("a refused switch left a file in the source")
			}
			assertSwitchFile(t, filepath.Join(other, "SKILL.md"), "other tool")
		})
	}
}

// Standard naming calls the copy of team/guide "guide"; only the manifest
// says which skill it is.
func TestSymlinkSwitch_StandardNameFollowsTheRecordedOrigin(t *testing.T) {
	source, target := switchFixture(t)
	manifest, err := ReadManifest(target)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(target, "team__guide"), filepath.Join(target, "guide")); err != nil {
		t.Fatal(err)
	}
	manifest.Managed["guide"], manifest.Origins["guide"] = manifest.Managed["team__guide"], manifest.Origins["team__guide"]
	manifest.Remove("team__guide")
	if err := WriteManifest(target, manifest); err != nil {
		t.Fatal(err)
	}
	writeSwitchFile(t, filepath.Join(target, "guide", "SKILL.md"), "edited")
	assertRefused(t, switchSync(source, target, false), target, "guide/SKILL.md")
}

// A manifest is a plain file in the target, so its paths must stay in the source.
func TestSymlinkSwitch_IgnoresOriginOutsideSource(t *testing.T) {
	source, target := switchFixture(t)
	manifest, err := ReadManifest(target)
	if err != nil {
		t.Fatal(err)
	}
	manifest.Origins["notes"] = "../outside"
	if err := WriteManifest(target, manifest); err != nil {
		t.Fatal(err)
	}
	writeSwitchFile(t, filepath.Join(target, "notes", "extra.md"), "added")
	if err := switchSync(source, target, false); err != nil {
		t.Fatal(err)
	}
	assertSwitchFile(t, filepath.Join(source, "notes", "extra.md"), "added")
	if _, err := os.Stat(filepath.Join(source, "..", "outside")); err == nil {
		t.Error("wrote outside the source")
	}
}

// The skill moved after the last copy, so its recorded place is stale.
func TestSymlinkSwitch_EditedCopyOfMovedSkillIsNotRevived(t *testing.T) {
	source, target := switchFixture(t)
	if err := os.Rename(filepath.Join(source, "team"), filepath.Join(source, "archive")); err != nil {
		t.Fatal(err)
	}
	edited := filepath.Join(target, "team__guide", "SKILL.md")
	writeSwitchFile(t, edited, "edited")
	refused := func() {
		t.Helper()
		assertRefused(t, switchSync(source, target, false), target, "moved or uninstalled: team__guide")
		assertSwitchFile(t, edited, "edited")
	}
	refused()
	writeSwitchFile(t, filepath.Join(source, "team"), "a file where the folder was")
	refused()
	if err := os.Remove(filepath.Join(source, "team")); err != nil {
		t.Fatal(err)
	}

	if err := switchSync(source, target, true); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"team", "team__guide"} {
		if _, err := os.Stat(filepath.Join(source, name)); err == nil {
			t.Errorf("the moved skill came back as %s", name)
		}
	}
	assertSwitchFile(t, filepath.Join(source, "archive", "guide", "SKILL.md"), "shared")
}

// Merge mode records no origin for the link a user replaced with a folder.
func TestSymlinkSwitch_FlatNameWithoutOriginIsTheNestedSkill(t *testing.T) {
	source, target := switchFixture(t)
	if err := WriteManifest(target, &Manifest{Managed: map[string]string{"team__guide": manifestSymlink}}); err != nil {
		t.Fatal(err)
	}
	writeSwitchFile(t, filepath.Join(target, "team__guide", "SKILL.md"), "edited")
	writeSwitchFile(t, filepath.Join(target, "team__mine", "SKILL.md"), "mine")
	writeSwitchFile(t, filepath.Join(source, "..", "outside", "SKILL.md"), "outside")
	writeSwitchFile(t, filepath.Join(target, "..__outside", "SKILL.md"), "mine too")

	err := switchSync(source, target, false)
	assertRefused(t, err, target, "team__guide/SKILL.md")
	if strings.Contains(err.Error(), "outside") {
		t.Errorf("error %q compares a folder outside the source", err)
	}

	writeSwitchFile(t, filepath.Join(source, "team", "guide", "SKILL.md"), "edited")
	if err := switchSync(source, target, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(source, "team__guide")); err == nil {
		t.Error("the nested skill returned under its flat name")
	}
	assertSwitchFile(t, filepath.Join(source, "team__mine", "SKILL.md"), "mine")
}

// An edited copy and a nested local folder can both hold a file for one skill.
func TestSymlinkSwitch_RefusesTwoFilesForOnePlace(t *testing.T) {
	source, target := switchFixture(t)
	writeSwitchFile(t, filepath.Join(target, "team", "guide", "extra.md"), "one")
	writeSwitchFile(t, filepath.Join(target, "team__guide", "extra.md"), "two")
	assertRefused(t, switchSync(source, target, false), target, "team__guide/extra.md")
}

func TestSymlinkSwitch_SecondTargetIsComparedWithTheFirst(t *testing.T) {
	source, first := switchFixture(t)
	second := filepath.Join(t.TempDir(), "second")
	writeSwitchFile(t, filepath.Join(first, "mine", "SKILL.md"), "one")
	writeSwitchFile(t, filepath.Join(second, "mine", "SKILL.md"), "two")
	errs := make(chan error, 2)
	for _, target := range []string{first, second} {
		go func() { errs <- switchSync(source, target, false) }()
	}
	if a, b := <-errs, <-errs; (a == nil) == (b == nil) {
		t.Fatalf("errors = %v, %v; want exactly one refusal", a, b)
	}
}

// Copy mode never copies .git, so one inside a copy is the user's own.
func TestSymlinkSwitch_MovesGitFolderOfUneditedCopy(t *testing.T) {
	source, target := switchFixture(t)
	writeSwitchFile(t, filepath.Join(target, "team__guide", ".git", "HEAD"), "local history")

	if err := switchSync(source, target, false); err != nil {
		t.Fatal(err)
	}
	assertSwitchFile(t, filepath.Join(source, "team", "guide", ".git", "HEAD"), "local history")
}

// Two repositories cannot be merged file by file.
func TestSymlinkSwitch_DoesNotMixGitFolders(t *testing.T) {
	source, target := switchFixture(t)
	writeSwitchFile(t, filepath.Join(source, "notes", ".git", "HEAD"), "source history")
	writeSwitchFile(t, filepath.Join(target, "notes", ".git", "refs", "mine"), "local history")

	assertRefused(t, switchSync(source, target, false), target, "notes/.git")
	if err := switchSync(source, target, true); err != nil {
		t.Fatal(err)
	}
	assertSwitchFile(t, filepath.Join(source, "notes", ".git", "HEAD"), "source history")
	if _, err := os.Stat(filepath.Join(source, "notes", ".git", "refs")); !os.IsNotExist(err) {
		t.Errorf("--force added the target's history to the source's: %v", err)
	}
}

func TestMergeSwitch_KeepsCopyWithGitFolder(t *testing.T) {
	source, target := switchFixture(t)
	writeSwitchFile(t, filepath.Join(target, "notes", ".git", "HEAD"), "local history")
	skills, err := DiscoverSourceSkills(source)
	if err != nil {
		t.Fatal(err)
	}

	res := SyncSkillTarget(SkillTarget{Name: "claude", Target: switchTarget(target, "merge"), Mode: "merge"}, skills, SkillRunOptions{Source: source})
	if res.Err != nil {
		t.Fatal(res.Err)
	}
	assertSwitchFile(t, filepath.Join(target, "notes", ".git", "HEAD"), "local history")
}

// prefixedFixture copies _repo/review to a target as repo-review, with its
// name: rewritten to match.
func prefixedFixture(t *testing.T) (source, target string) {
	t.Helper()
	root := t.TempDir()
	source, target = filepath.Join(root, "source"), filepath.Join(root, "target")
	writeSwitchFile(t, filepath.Join(source, "_repo", ".git", "HEAD"), "ref: refs/heads/main")
	writeSwitchFile(t, filepath.Join(source, "_repo", "review", "SKILL.md"), "---\nname: \"review\"\ndescription: Review\n---\nBody\n")
	writeSwitchFile(t, filepath.Join(source, "_repo", "review", "old.md"), "old")
	skills, err := DiscoverSourceSkills(source)
	if err != nil {
		t.Fatal(err)
	}
	tc := switchTarget(target, "copy")
	tc.Skills.TargetNaming = "prefixed"
	if res := SyncSkillTarget(SkillTarget{Name: "claude", Target: tc, Mode: "copy"}, skills, SkillRunOptions{Source: source}); res.Err != nil {
		t.Fatal(res.Err)
	}
	assertSwitchFile(t, filepath.Join(target, "repo-review", "SKILL.md"), "---\nname: repo-review\ndescription: Review\n---\nBody\n")
	return source, target
}

func TestSymlinkSwitch_PrefixedNameIsNotAnEdit(t *testing.T) {
	source, target := prefixedFixture(t)
	writeSwitchFile(t, filepath.Join(target, "repo-review", "mine.md"), "only here")

	if err := switchSync(source, target, false); err != nil {
		t.Fatal(err)
	}
	assertSwitchFile(t, filepath.Join(source, "_repo", "review", "SKILL.md"), "---\nname: \"review\"\ndescription: Review\n---\nBody\n")
	assertSwitchFile(t, filepath.Join(source, "_repo", "review", "mine.md"), "only here")
	if _, err := os.Stat(filepath.Join(source, "repo-review")); !os.IsNotExist(err) {
		t.Errorf("the copy came back as a second skill: %v", err)
	}
}

func TestSymlinkSwitch_RefusesEditedPrefixedCopy(t *testing.T) {
	source, target := prefixedFixture(t)
	writeSwitchFile(t, filepath.Join(target, "repo-review", "SKILL.md"), "---\nname: repo-review\ndescription: Review\n---\nMy body\n")

	assertRefused(t, switchSync(source, target, false), target, "repo-review/SKILL.md")
}

// Force discards edits and a link in the place of a source folder, but a link
// the source has nothing for stops it too.
func TestSymlinkSwitch_ReportsWhetherForceHelps(t *testing.T) {
	source, target := switchFixture(t)
	writeSwitchFile(t, filepath.Join(target, "notes", "SKILL.md"), "edited copy")
	if err := switchSync(source, target, false); !errors.Is(err, ErrLocalEdits) {
		t.Errorf("edits only: got %v, want ErrLocalEdits", err)
	}

	writeSwitchFile(t, filepath.Join(source, "notes", "assets", "a.md"), "asset")
	if err := os.Symlink(t.TempDir(), filepath.Join(target, "notes", "assets")); err != nil {
		t.Skip("symlinks unavailable")
	}
	if err := switchSync(source, target, false); !errors.Is(err, ErrLocalEdits) {
		t.Errorf("with a link the source has a folder for: got %v, want ErrLocalEdits", err)
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(target, "elsewhere")); err != nil {
		t.Fatal(err)
	}
	if err := switchSync(source, target, false); err == nil || errors.Is(err, ErrLocalEdits) {
		t.Errorf("with a link: got %v, want an error force does not fix", err)
	}
}

// Only the repository moves out of an unedited copy: its other files are the
// source's older ones, and one the source deleted must not come back.
func TestSymlinkSwitch_StaleCopyWithGitMovesOnlyTheRepository(t *testing.T) {
	source, target := switchFixture(t)
	writeSwitchFile(t, filepath.Join(source, "notes", "docs", "old.md"), "old")
	skills, err := DiscoverSourceSkills(source)
	if err != nil {
		t.Fatal(err)
	}
	if res := SyncSkillTarget(SkillTarget{Name: "claude", Target: switchTarget(target, "copy"), Mode: "copy"}, skills, SkillRunOptions{Source: source, Force: true}); res.Err != nil {
		t.Fatal(res.Err)
	}
	writeSwitchFile(t, filepath.Join(target, "notes", ".git", "HEAD"), "local history")
	writeSwitchFile(t, filepath.Join(source, "notes", "SKILL.md"), "newer")
	if err := os.RemoveAll(filepath.Join(source, "notes", "docs")); err != nil {
		t.Fatal(err)
	}

	if err := switchSync(source, target, false); err != nil {
		t.Fatal(err)
	}
	assertSwitchFile(t, filepath.Join(source, "notes", ".git", "HEAD"), "local history")
	assertSwitchFile(t, filepath.Join(source, "notes", "SKILL.md"), "newer")
	if _, err := os.Stat(filepath.Join(source, "notes", "docs")); !os.IsNotExist(err) {
		t.Errorf("a folder deleted from the source came back: %v", err)
	}
}

// Git's file monitor keeps a socket in .git; it has no content to lose.
func TestSymlinkSwitch_SkipsSocketInGitFolder(t *testing.T) {
	source, target := switchFixture(t)
	writeSwitchFile(t, filepath.Join(target, "notes", ".git", "HEAD"), "local history")
	t.Chdir(filepath.Join(target, "notes", ".git")) // a socket path has a short length limit
	l, err := net.Listen("unix", "fsmonitor--daemon.ipc")
	if err != nil {
		t.Skipf("unix sockets unavailable: %v", err)
	}
	l.(*net.UnixListener).SetUnlinkOnClose(false) // leave the file behind
	l.Close()
	// A second t.Chdir would hold .git open until cleanup, and Windows then cannot delete it.
	if err := os.Chdir(source); err != nil {
		t.Fatal(err)
	}

	if err := switchSync(source, target, false); err != nil {
		t.Fatal(err)
	}
	assertSwitchFile(t, filepath.Join(source, "notes", ".git", "HEAD"), "local history")
}

// Once the source changed, the rewritten name: no longer proves the copy is
// unedited, and moving its files would bring back one the source deleted.
func TestSymlinkSwitch_RefusesStalePrefixedCopy(t *testing.T) {
	source, target := prefixedFixture(t)
	old := filepath.Join(source, "_repo", "review", "old.md")
	if err := os.Remove(old); err != nil {
		t.Fatal(err)
	}

	assertRefused(t, switchSync(source, target, false), target, "repo-review/SKILL.md")
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Errorf("a file deleted from the source came back: %v", err)
	}
}
