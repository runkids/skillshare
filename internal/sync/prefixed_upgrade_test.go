package sync

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// upgradedFixture is prefixedFixture as v0.38.10 and older leave it: they write
// the same manifest without rewritten.
func upgradedFixture(t *testing.T, sourceName string) (source, target string) {
	t.Helper()
	source, target = prefixedFixture(t)
	skillFile := filepath.Join(source, "_repo", "review", "SKILL.md")
	writeSwitchFile(t, skillFile, "---\nname: "+sourceName+"\ndescription: Review\n---\nBody\n")
	writeSwitchFile(t, filepath.Join(source, "_repo", "review", "nested", "SKILL.md"), "---\nname: nested\n---\n")
	syncNaming(t, source, target, "prefixed")

	forgetRewritten(t, target)
	return source, target
}

func forgetRewritten(t *testing.T, target string) {
	t.Helper()
	manifest, err := ReadManifest(target)
	if err != nil {
		t.Fatal(err)
	}
	if len(manifest.Rewritten) == 0 {
		t.Fatal("the fixture's copy should have been renamed")
	}
	manifest.Rewritten = nil
	if err := WriteManifest(target, manifest); err != nil {
		t.Fatal(err)
	}
}

func syncNaming(t *testing.T, source, target, naming string, ignorePatterns ...string) SkillTargetResult {
	t.Helper()
	skills, err := DiscoverSourceSkills(source)
	if err != nil {
		t.Fatal(err)
	}
	tc := switchTarget(target, "copy")
	tc.Skills.TargetNaming = naming
	res := SyncSkillTarget(SkillTarget{Name: "claude", Target: tc, Mode: "copy"}, skills, SkillRunOptions{Source: source, IgnorePatterns: ignorePatterns})
	if res.Err != nil {
		t.Fatal(res.Err)
	}
	return res
}

func TestPrefixedUpgrade_UpdatesUneditedCopy(t *testing.T) {
	for _, name := range []string{"review", `"review"`, "'review'"} {
		t.Run(name, func(t *testing.T) {
			source, target := upgradedFixture(t, name)
			writeSwitchFile(t, filepath.Join(source, "_repo", "review", "SKILL.md"), "---\nname: "+name+"\ndescription: Review\n---\nNew body\n")

			syncNaming(t, source, target, "prefixed")

			assertSwitchFile(t, filepath.Join(target, "repo-review", "SKILL.md"), "---\nname: repo-review\ndescription: Review\n---\nNew body\n")
		})
	}
}

func TestPrefixedUpgrade_KeepsEditedCopy(t *testing.T) {
	for name, edit := range map[string]struct{ file, content string }{
		"body":       {"SKILL.md", "---\nname: repo-review\ndescription: Review\n---\nMine\n"},
		"name line":  {"SKILL.md", "---\nname: repo-review # mine\ndescription: Review\n---\nBody\n"},
		"name only":  {"SKILL.md", "---\nname: my-review\ndescription: Review\n---\nBody\n"},
		"other file": {"old.md", "mine"},
		"new file":   {"mine.md", "mine"},
		"repository": {".git/HEAD", "mine"},
	} {
		t.Run(name, func(t *testing.T) {
			source, target := upgradedFixture(t, "review")
			edited := filepath.Join(target, "repo-review", filepath.FromSlash(edit.file))
			writeSwitchFile(t, edited, edit.content)
			writeSwitchFile(t, filepath.Join(source, "_repo", "review", "SKILL.md"), "---\nname: review\ndescription: Review\n---\nNew body\n")

			if res := syncNaming(t, source, target, "prefixed"); !slices.Contains(res.KeptLocal, "repo-review") {
				t.Errorf("want repo-review reported as kept, got %v", res.KeptLocal)
			}
			assertSwitchFile(t, edited, edit.content)
		})
	}
}

func TestPrefixedUpgrade_PrunesUneditedCopy(t *testing.T) {
	source, target := upgradedFixture(t, "review")
	writeSwitchFile(t, filepath.Join(source, "other", "SKILL.md"), "---\nname: other\n---\n")
	if err := os.RemoveAll(filepath.Join(source, "_repo", "review")); err != nil {
		t.Fatal(err)
	}

	syncNaming(t, source, target, "prefixed")

	if _, err := os.Stat(filepath.Join(target, "repo-review")); !os.IsNotExist(err) {
		t.Errorf("the unedited copy of a removed skill should go: %v", err)
	}
}

func TestPrefixedUpgrade_SwitchToFlat(t *testing.T) {
	const updated = "---\nname: review\ndescription: Review\n---\nNew body\n"
	for _, edited := range []bool{false, true} {
		source, target := upgradedFixture(t, "review")
		want := updated
		if edited {
			want = "---\nname: my-review\ndescription: Review\n---\nBody\n"
			writeSwitchFile(t, filepath.Join(target, "repo-review", "SKILL.md"), want)
		}
		writeSwitchFile(t, filepath.Join(source, "_repo", "review", "SKILL.md"), updated)

		syncNaming(t, source, target, "flat")

		assertSwitchFile(t, filepath.Join(target, "_repo__review", "SKILL.md"), want)
	}
}

// The dry run renames only its in-memory record, so it must prove the copy
// unedited under the old name, as the sync that follows does.
func TestPrefixedUpgrade_DryRunMatchesSwitchToFlat(t *testing.T) {
	for _, edited := range []bool{false, true} {
		source, target := upgradedFixture(t, "review")
		if edited {
			writeSwitchFile(t, filepath.Join(target, "repo-review", "old.md"), "mine")
		}
		skills, err := DiscoverSourceSkills(source)
		if err != nil {
			t.Fatal(err)
		}
		tc := switchTarget(target, "copy")
		tc.Skills.TargetNaming = "flat"

		preview := SyncSkillTarget(SkillTarget{Name: "claude", Target: tc, Mode: "copy"}, skills, SkillRunOptions{Source: source, DryRun: true})
		if preview.Err != nil {
			t.Fatal(preview.Err)
		}
		applied := syncNaming(t, source, target, "flat")

		if !slices.Equal(preview.Updated, applied.Updated) || !slices.Equal(preview.KeptLocal, applied.KeptLocal) {
			t.Errorf("edited %v: dry run updated %v kept %v, sync updated %v kept %v", edited, preview.Updated, preview.KeptLocal, applied.Updated, applied.KeptLocal)
		}
	}
}

// Only prefixed naming writes name:. Under flat naming a name: that became the
// entry name is the user's edit.
func TestPrefixedUpgrade_FlatNameEditIsKept(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	skillFile := filepath.Join(source, "my-review", "SKILL.md")
	writeSwitchFile(t, skillFile, "---\nname: review\n---\nBody\n")
	syncNaming(t, source, target, "flat")
	edited := "---\nname: my-review\n---\nBody\n"
	writeSwitchFile(t, filepath.Join(target, "my-review", "SKILL.md"), edited)
	writeSwitchFile(t, skillFile, "---\nname: review\n---\nNew body\n")

	syncNaming(t, source, target, "flat")

	assertSwitchFile(t, filepath.Join(target, "my-review", "SKILL.md"), edited)
}

func TestPrefixedUpgrade_HyphenatedRepoName(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	skillFile := filepath.Join(source, "_my-repo", "review", "SKILL.md")
	writeSwitchFile(t, filepath.Join(source, "_my-repo", ".git", "HEAD"), "ref: refs/heads/main")
	writeSwitchFile(t, skillFile, "---\nname: review\n---\nBody\n")
	syncNaming(t, source, target, "prefixed")
	forgetRewritten(t, target)
	writeSwitchFile(t, skillFile, "---\nname: review\n---\nNew body\n")

	syncNaming(t, source, target, "prefixed")

	assertSwitchFile(t, filepath.Join(target, "my-repo-review", "SKILL.md"), "---\nname: my-repo-review\n---\nNew body\n")
}

// The source's checksum covers files a ! rule re-included, also after that rule
// is gone, but not the junk a tool left in the copy.
func TestPrefixedUpgrade_FollowsIgnoreRules(t *testing.T) {
	const rule = "!__pycache__/"
	defaults := DefaultFileIgnorePatterns()
	for name, tt := range map[string]struct {
		naming, entry string
		junk          bool
		patterns      []string
	}{
		"rule kept":         {"prefixed", "repo-review", true, append(defaults, rule)},
		"rule kept, rename": {"flat", "_repo__review", true, append(defaults, rule)},
		"rule dropped":      {"prefixed", "repo-review", false, defaults},
	} {
		t.Run(name, func(t *testing.T) {
			source, target := prefixedFixture(t)
			skill := filepath.Join(source, "_repo", "review")
			writeSwitchFile(t, filepath.Join(skill, "__pycache__", "a.pyc"), "cache")
			syncNaming(t, source, target, "prefixed", append(defaults, rule)...)
			assertSwitchFile(t, filepath.Join(target, "repo-review", "__pycache__", "a.pyc"), "cache")
			forgetRewritten(t, target)
			if tt.junk {
				writeSwitchFile(t, filepath.Join(target, "repo-review", ".DS_Store"), "junk")
			}
			writeSwitchFile(t, filepath.Join(skill, "old.md"), "new")

			syncNaming(t, source, target, tt.naming, tt.patterns...)

			assertSwitchFile(t, filepath.Join(target, tt.entry, "old.md"), "new")
		})
	}
}

// A sync that fails after the rename leaves the record for the next one. Junk a
// tool changes in between is no edit.
func TestPrefixedUpgrade_RecordLeavesOutJunk(t *testing.T) {
	_, target := upgradedFixture(t, "review")
	copied := filepath.Join(target, "repo-review")
	manifest, err := ReadManifest(target)
	if err != nil {
		t.Fatal(err)
	}
	writeSwitchFile(t, filepath.Join(copied, ".DS_Store"), "junk")
	manifest.recordRenamed("repo-review", copied, nil)
	writeSwitchFile(t, filepath.Join(copied, ".DS_Store"), "other junk")

	if manifest.Rewritten["repo-review"] == "" || manifest.KeepCopy("repo-review", copied, nil) {
		t.Errorf("want the copy recorded and still unedited, got record %q", manifest.Rewritten["repo-review"])
	}
}
