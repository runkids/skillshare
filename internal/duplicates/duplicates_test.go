package duplicates

import (
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/install"
	ssync "skillshare/internal/sync"
)

type fixture struct {
	root       string
	store      *install.MetadataStore
	discovered []ssync.DiscoveredSkill
}

func newFixture(t *testing.T) *fixture {
	return &fixture{root: t.TempDir(), store: install.NewMetadataStore()}
}

// add creates a skill at relPath with body as its SKILL.md and records entry for it.
func (f *fixture) add(t *testing.T, relPath, body string, entry *install.MetadataEntry, disabled bool) {
	t.Helper()
	dir := filepath.Join(f.root, filepath.FromSlash(relPath))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if entry != nil {
		f.store.Set(relPath, entry)
	}
	f.discovered = append(f.discovered, ssync.DiscoveredSkill{
		SourcePath: dir, RelPath: relPath, FlatName: relPath, Disabled: disabled,
	})
}

func fromRepo(url, subdir string) *install.MetadataEntry {
	return &install.MetadataEntry{Source: url, RepoURL: url, Subdir: subdir}
}

func TestFind_SameRepoAndPathIsOneSet(t *testing.T) {
	f := newFixture(t)
	f.add(t, "tdd", "# tdd", fromRepo("git@github.com:MattPocock/skills.git", "skills/tdd"), false)
	f.add(t, "matt-pocock/tdd", "# tdd", fromRepo("https://github.com/mattpocock/skills.git", "skills/tdd/"), false)
	f.add(t, "grill-me", "# grill", fromRepo("https://github.com/mattpocock/skills.git", "skills/grill-me"), false)

	sets := Find(f.discovered, f.store.GetExact)

	if len(sets) != 1 {
		t.Fatalf("sets = %+v, want one", sets)
	}
	s := sets[0]
	if s.Repo != "github.com/mattpocock/skills" || s.Subdir != "skills/tdd" || s.Differ {
		t.Errorf("set = %+v, want github.com/mattpocock/skills skills/tdd with the same files", s)
	}
	if len(s.Copies) != 2 || s.Copies[0].RelPath != "matt-pocock/tdd" || s.Copies[1].RelPath != "tdd" {
		t.Errorf("copies = %+v, want the copy inside a folder first", s.Copies)
	}
}

func TestFind_DifferentFilesAreFlagged(t *testing.T) {
	f := newFixture(t)
	f.add(t, "tdd", "# old", fromRepo("https://github.com/o/r", "tdd"), false)
	f.add(t, "g/tdd", "# new", fromRepo("https://github.com/o/r", "tdd"), false)

	sets := Find(f.discovered, f.store.GetExact)
	MarkDiffer(sets, f.discovered, nil)
	if len(sets) != 1 || !sets[0].Differ {
		t.Errorf("sets = %+v, want one set whose copies differ", sets)
	}
}

// A web URL such as github.com/o/r/tree/main/a records its branch, while
// `install o/r` leaves it empty: both copies sync, so they are one set.
func TestFind_BranchDoesNotSplitASet(t *testing.T) {
	f := newFixture(t)
	f.add(t, "a", "# a", fromRepo("https://github.com/o/r", "a"), false)
	onMain := fromRepo("https://github.com/o/r", "a")
	onMain.Branch = "main"
	f.add(t, "g/a", "# a", onMain, false)

	sets := Find(f.discovered, f.store.GetExact)
	if len(sets) != 1 || sets[0].Copies[0].Branch != "main" || sets[0].Copies[1].Branch != "" {
		t.Errorf("sets = %+v, want one set recording each copy's branch", sets)
	}
}

func TestFind_IgnoresCopiesThatAreNotDuplicates(t *testing.T) {
	tracked := fromRepo("https://github.com/o/r", "a")
	tracked.Tracked = true
	for name, second := range map[string]struct {
		entry    *install.MetadataEntry
		disabled bool
	}{
		"local skills":  {&install.MetadataEntry{Source: "/tmp/a"}, false},
		"other path":    {fromRepo("https://github.com/o/r", "b"), false},
		"disabled copy": {fromRepo("https://github.com/o/r", "a"), true},
		"tracked repo":  {tracked, false},
		"no metadata":   {nil, false},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			first := fromRepo("https://github.com/o/r", "a")
			if second.entry != nil && second.entry.RepoURL == "" {
				first = &install.MetadataEntry{Source: "/tmp/a"}
			}
			f.add(t, "a", "# a", first, false)
			f.add(t, "g/a", "# a", second.entry, second.disabled)
			if sets := Find(f.discovered, f.store.GetExact); len(sets) != 0 {
				t.Errorf("sets = %+v, want none", sets)
			}
		})
	}
}
