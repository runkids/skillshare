package sync

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/config"
)

// emptyFolder removes what is in dir, as when the drive mounted there is not
// connected.
func emptyFolder(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if err := os.RemoveAll(filepath.Join(dir, entry.Name())); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSyncSkillTarget_KeepsEntriesOfAnEmptySourceFolder(t *testing.T) {
	for _, mode := range []string{"merge", "copy"} {
		for _, tt := range []struct {
			name, empty string
			remove      string // deleted together with its folder
			force       bool
			want        []string
			warnings    int
		}{
			{name: "mounted folder", empty: "nas", want: []string{"nas__deep__two", "nas__one", "top"}, warnings: 1},
			{name: "mounted folder, a skill deleted elsewhere", empty: "nas", remove: "top", want: []string{"nas__deep__two", "nas__one"}, warnings: 1},
			{name: "folder inside a group", empty: "nas/deep", want: []string{"nas__deep__two", "nas__one", "top"}, warnings: 1},
			{name: "whole source", empty: ".", want: []string{"nas__deep__two", "nas__one", "top"}, warnings: 1},
			{name: "force", empty: "nas", force: true, want: []string{"top"}},
			{name: "deleted folder", remove: "nas", want: []string{"top"}},
		} {
			t.Run(mode+" "+tt.name, func(t *testing.T) {
				source, target := filepath.Join(t.TempDir(), "source"), filepath.Join(t.TempDir(), "target")
				for _, rel := range []string{"top", "nas/one", "nas/deep/two"} {
					writeDetachFile(t, filepath.Join(source, rel, "SKILL.md"), "---\nname: "+filepath.Base(rel)+"\n---\n")
				}
				run := func(force, dryRun bool) SkillTargetResult {
					t.Helper()
					skills, err := DiscoverSourceSkills(source)
					if err != nil {
						t.Fatal(err)
					}
					res := SyncSkillTarget(SkillTarget{Name: "claude", Target: config.TargetConfig{Path: target}, Mode: mode}, skills,
						SkillRunOptions{Source: source, Force: force, DryRun: dryRun})
					if res.Err != nil {
						t.Fatal(res.Err)
					}
					return res
				}
				run(false, false)
				if tt.empty != "" {
					emptyFolder(t, filepath.Join(source, tt.empty))
				}
				if tt.remove != "" {
					if err := os.RemoveAll(filepath.Join(source, tt.remove)); err != nil {
						t.Fatal(err)
					}
				}

				preview := run(tt.force, true)
				res := run(tt.force, false)
				slices.Sort(preview.Pruned)
				slices.Sort(res.Pruned)
				if !slices.Equal(preview.Pruned, res.Pruned) {
					t.Errorf("dry run prunes %v, sync %v", preview.Pruned, res.Pruned)
				}
				if len(res.Warnings) != tt.warnings || (tt.warnings > 0 && !strings.Contains(res.Warnings[0], filepath.Join(source, tt.empty)+", which is empty")) {
					t.Errorf("warnings: %q", res.Warnings)
				}
				var got []string
				entries, _ := os.ReadDir(target)
				for _, entry := range entries {
					if entry.Name() != ManifestFile {
						got = append(got, entry.Name())
					}
				}
				if !slices.Equal(got, tt.want) {
					t.Errorf("left in the target: %v, want %v", got, tt.want)
				}
			})
		}
	}
}

func TestEmptySources_Keeps(t *testing.T) {
	root := t.TempDir()
	source, target := filepath.Join(root, "source"), filepath.Join(root, "target")
	for _, dir := range []string{filepath.Join(source, "nas"), filepath.Join(source, "full"), filepath.Join(root, "old"), target} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	writeDetachFile(t, filepath.Join(source, "full", "SKILL.md"), "full")
	for name, dest := range map[string]string{
		"link":     filepath.Join(source, "nas", "one"),
		"excluded": filepath.Join(source, "full"),
		"moved":    filepath.Join(root, "old", "one"), // the source was moved, its old folder is empty
	} {
		if err := os.Symlink(dest, filepath.Join(target, name)); err != nil {
			t.Fatal(err)
		}
	}
	manifest := &Manifest{Origins: map[string]string{"renamed": "nas/one", "gone": "full/gone"}}
	empty := NewEmptySources(target, source, manifest)
	for name, want := range map[string]bool{
		"link": true, "excluded": false, "moved": false,
		"renamed": true, "gone": false,
		"nas__old": true, // copied before the manifest recorded origins
	} {
		if got := empty.Keeps(name); got != want {
			t.Errorf("%s: kept = %v, want %v", name, got, want)
		}
	}
}

func TestEmptyAgentSources_Keeps(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	for _, dir := range []string{"nas", "a__b", "full/sub", "full/more"} {
		if err := os.MkdirAll(filepath.Join(source, dir), 0755); err != nil {
			t.Fatal(err)
		}
	}
	writeDetachFile(t, filepath.Join(source, "full", "more", "x.md"), "x")
	empty := NewEmptyAgentSources(target, source)
	for name, want := range map[string]bool{
		"nas__two.md":       true,
		"nas__my__two.toml": true, // "__" in the file name
		"a__b__three.md":    true, // "__" in the folder name
		"full__sub__x.md":   true,
		"full__more__x.md":  false,
		"full__gone.md":     false,
		"gone__two.md":      false, // its folder was deleted too
		"gone.md":           false,
		"a__c.md":           false,
	} {
		if got := empty.Keeps(name); got != want {
			t.Errorf("%s: kept = %v, want %v", name, got, want)
		}
	}
}

func TestEmptyExtraSources_Keeps(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(source, "nas"), 0755); err != nil {
		t.Fatal(err)
	}
	writeDetachFile(t, filepath.Join(source, "r.md"), "r")
	empty := NewEmptyExtraSources(target, source)
	for name, want := range map[string]bool{filepath.Join("nas", "n.md"): true, filepath.Join("gone", "n.md"): false, "x.md": false} {
		if got := empty.Keeps(name); got != want {
			t.Errorf("%s: kept = %v, want %v", name, got, want)
		}
	}
}
