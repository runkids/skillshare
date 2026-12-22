package sync

import (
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
