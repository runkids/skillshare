package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// These states are not an addition: the update itself reports or repairs them.
func TestCheckFolderAdditions_LeavesOtherStatesToTheUpdate(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"pack/alpha", "solo", "solo/extra"} {
		if err := os.MkdirAll(filepath.Join(root, name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, name, "SKILL.md"), []byte("# Skill"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	hashes := map[string]string{"SKILL.md": "sha256:x"}
	for name, tc := range map[string]struct {
		dir   string
		entry *MetadataEntry
	}{
		"folder deleted by hand":            {"gone", &MetadataEntry{FileHashes: hashes}},
		"skill with a skill inside":         {"solo", &MetadataEntry{FileHashes: hashes}},
		"no hashes and no source to follow": {"pack", &MetadataEntry{}},
	} {
		t.Run(name, func(t *testing.T) {
			if err := CheckFolderAdditions(tc.dir, filepath.Join(root, tc.dir), filepath.Join(root, "no-source"), tc.entry, nil); err != nil {
				t.Errorf("got %v, want no error", err)
			}
		})
	}
}

// Without a list of files or a readable source, what was added cannot be told.
func TestCheckFolderAdditions_RefusesUnreadableSource(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"pack", "source"} {
		if err := os.Mkdir(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("nowhere", filepath.Join(root, "source", "dangling")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	err := CheckFolderAdditions("pack", filepath.Join(root, "pack"), filepath.Join(root, "source"), &MetadataEntry{}, nil)
	if err == nil || !strings.HasPrefix(err.Error(), `cannot replace "pack": its source cannot be read: `) {
		t.Errorf("got %v, want a refusal for the unreadable source", err)
	}
}

func TestIsFolderInstall_KnowsASkillWhoseFileIsGone(t *testing.T) {
	dir := t.TempDir()
	skill := &MetadataEntry{FileHashes: map[string]string{"SKILL.md": "sha256:1"}}
	folder := &MetadataEntry{FileHashes: map[string]string{"alpha/SKILL.md": "sha256:1"}}
	if IsFolderInstall(dir, skill) || !IsFolderInstall(dir, folder) {
		t.Error("the install record must tell a skill without its SKILL.md from a folder of skills")
	}
	if IsFolderInstall(dir, nil) {
		t.Error("a folder without a record is no install")
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if IsFolderInstall(dir, &MetadataEntry{}) {
		t.Error("a skill whose record lists no files is no folder of skills")
	}
}

// A skill whose upstream did not change is left as it is, so a dry run does not
// refuse one for the link it lies under.
func TestCheckUpdate_LeavesSkillUnderLinkToTheUpdate(t *testing.T) {
	root := t.TempDir()
	createLocalSkillSource(t, root, "elsewhere/solo")
	if err := os.Symlink(filepath.Join(root, "elsewhere"), filepath.Join(root, "group")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	opts := InstallOptions{SourceDir: root}
	source := &Source{Type: SourceTypeArchive}
	if err := opts.CheckUpdate(source, filepath.Join(root, "group", "solo"), &MetadataEntry{}); err != nil {
		t.Errorf("got %v, want no error", err)
	}
}

func TestInstall_FolderOfSkillsNeedsNoSkillFile(t *testing.T) {
	source, src := filepath.Join(t.TempDir(), "pack"), t.TempDir()
	if err := os.MkdirAll(filepath.Join(source, "alpha"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "alpha", "SKILL.md"), []byte("# Alpha"), 0o644); err != nil {
		t.Fatal(err)
	}
	parsed, err := ParseSource(source)
	if err != nil {
		t.Fatal(err)
	}
	result, err := Install(parsed, filepath.Join(src, "pack"), InstallOptions{SourceDir: src})
	if err != nil || len(result.Warnings) > 0 {
		t.Errorf("warnings = %v, error = %v; want none", result.Warnings, err)
	}
}

func TestFolderInstallChanged_SkillBecameDirectory(t *testing.T) {
	dir, upstream := t.TempDir(), t.TempDir()
	writeTree(t, dir, map[string]string{"a/SKILL.md": "# A", "b/SKILL.md": "# B"})
	writeTree(t, upstream, map[string]string{"a/SKILL.md/README.md": "notes", "b/SKILL.md": "# B"})
	files, err := ComputeFileHashes(dir)
	if err != nil {
		t.Fatal(err)
	}
	reason, _ := FolderInstallChanged("pack", dir, upstream, &MetadataEntry{FileHashes: files}, nil, nil, "-p")
	if !strings.Contains(reason, "no longer has pack/a") {
		t.Fatalf("would replace a missing skill: %q", reason)
	}
}
