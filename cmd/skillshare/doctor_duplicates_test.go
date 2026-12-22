package main

import (
	"path"
	"testing"

	"skillshare/internal/duplicates"
)

// set builds a duplicate set of copies at rels, in order.
func set(rels ...string) duplicates.Set {
	s := duplicates.Set{}
	for _, rel := range rels {
		folder := path.Dir(rel)
		if folder == "." {
			folder = ""
		}
		s.Copies = append(s.Copies, duplicates.Copy{RelPath: rel, Folder: folder})
	}
	return s
}

func TestInstalledTimes_MoreThanOnceWhenASetHasThreeCopies(t *testing.T) {
	sets := []duplicates.Set{set("a/tdd", "tdd"), set("a/tdd", "b/tdd", "tdd")}
	if got := installedTimes(sets); got != "more than once" {
		t.Errorf("installedTimes = %q, want %q", got, "more than once")
	}
}

func TestKeepReason_NamesTheFolderEveryKeptCopyIsIn(t *testing.T) {
	for name, tc := range map[string]struct {
		sets []duplicates.Set
		want string
	}{
		"kept copies share a folder":  {[]duplicates.Set{set("a/tdd", "tdd"), set("a/tdd", "b/tdd")}, "keep the a/ copies"},
		"kept copies in two folders":  {[]duplicates.Set{set("a/tdd", "tdd"), set("b/tdd", "tdd")}, "keep one copy of each"},
		"copies all at the top level": {[]duplicates.Set{set("tdd", "tdd-2")}, "keep one copy of each"},
	} {
		t.Run(name, func(t *testing.T) {
			if got := keepReason(tc.sets); got != tc.want {
				t.Errorf("keepReason = %q, want %q", got, tc.want)
			}
		})
	}
}
