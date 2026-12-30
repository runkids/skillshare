package sync

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/resource"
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

// A flat name does not tell a folder from a "__" in a name, so sync records
// where each copy came from.
func TestEmptyAgentSources_CopiesKnowTheirFolder(t *testing.T) {
	t.Cleanup(SetFileLinksForTest(false)) // merge mode copies too
	for _, tt := range []struct {
		agent, empty string
		kept         bool
	}{
		{"nas/two.md", "nas", true},
		{"a__b/c.md", "a__b", true},
		{"a__b.md", "a", false}, // deleted from the root, next to an unrelated empty folder
		{"a__b/c.md", "a", false},
	} {
		for _, mode := range []string{"copy", "merge", "toml"} {
			ext := ""
			if mode == "toml" {
				mode, ext = "copy", "toml"
			}
			source, target := t.TempDir(), t.TempDir()
			for _, rel := range []string{"keep.md", "a__b/keep.md", tt.agent} {
				if rel == "a__b/keep.md" && tt.empty == "a__b" {
					continue
				}
				writeDetachFile(t, filepath.Join(source, filepath.FromSlash(rel)), rel)
			}
			run := func() AgentTargetResult {
				agents, err := resource.AgentKind{}.Discover(source)
				if err != nil {
					t.Fatal(err)
				}
				if ext != "" {
					spec := &ExtensionSpec{Run: []string{"cat"}, Dir: source, Name: "x", OutputExt: ext}
					if _, err := SyncAgentsTransform(agents, source, target, "copy", spec, false, false); err != nil {
						t.Fatal(err)
					}
				} else if _, err := SyncAgents(agents, source, target, mode, false, false); err != nil {
					t.Fatal(err)
				}
				empty := NewEmptyAgentSources(target, source)
				pruned, err := PruneOrphanAgentCopies(target, agents, ext, empty, false)
				if err != nil {
					t.Fatal(err)
				}
				return AgentTargetResult{Pruned: pruned, Warnings: empty.Warnings()}
			}
			run()
			if err := os.Remove(filepath.Join(source, filepath.FromSlash(tt.agent))); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Join(source, tt.empty), 0755); err != nil {
				t.Fatal(err)
			}
			for i := range 2 { // a kept copy is still known on the next sync
				if i == 1 && !tt.kept {
					break
				}
				if res := run(); (len(res.Warnings) == 1) != tt.kept || (len(res.Pruned) == 0) != tt.kept {
					t.Errorf("%s %s %s run %d: %+v", tt.agent, mode, ext, i+1, res)
				}
				manifest, err := ReadManifest(target)
				if err != nil {
					t.Fatal(err)
				}
				if len(manifest.Origins) != len(manifest.Managed) {
					t.Errorf("%s %s %s: origins %v of copies %v", tt.agent, mode, ext, manifest.Origins, manifest.Managed)
				}
			}
		}
	}
}

// Two agents can share one flat name; which one is recorded must not alternate.
func TestSyncAgents_UnchangedSyncKeepsTheManifest(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	writeDetachFile(t, filepath.Join(source, "a", "b.md"), "same")
	writeDetachFile(t, filepath.Join(source, "a__b.md"), "same")
	var first []byte
	for range 2 {
		agents, err := resource.AgentKind{}.Discover(source)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := SyncAgents(agents, source, target, "copy", false, false); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(target, ManifestFile))
		if err != nil {
			t.Fatal(err)
		}
		if first == nil {
			first = data
		} else if string(data) != string(first) {
			t.Errorf("rewritten:\n%s\n%s", first, data)
		}
	}
}

// An extra or the agents that use the same folder must not prune the links that
// the owner of an empty source folder keeps.
func TestEmptySources_SharedTargetFolder(t *testing.T) {
	root := t.TempDir()
	rules, agents, other, target := filepath.Join(root, "rules"), filepath.Join(root, "agents"), filepath.Join(root, "other"), filepath.Join(root, "target")
	for _, dir := range []string{rules, agents, target} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	writeDetachFile(t, filepath.Join(other, "o.md"), "o")
	left := func() int {
		n := 0
		for _, name := range []string{"rule.md", "agent.md"} {
			if _, err := os.Lstat(filepath.Join(target, name)); err == nil {
				n++
			}
		}
		return n
	}
	for name, dest := range map[string]string{"rule.md": rules, "agent.md": agents} {
		if err := os.Symlink(filepath.Join(dest, name), filepath.Join(target, name)); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
	}
	extra := func(force bool) {
		if _, err := SyncExtraTarget(config.ExtraConfig{Name: "other"}, config.ExtraTargetConfig{}, other, target, "merge", nil, ExtraSyncOptions{Force: force}); err != nil {
			t.Fatal(err)
		}
	}
	extra(false)
	empty := NewEmptyAgentSources(target, other)
	if _, err := PruneOrphanAgentLinks(target, other, nil, empty, false); err != nil {
		t.Fatal(err)
	}
	// Neither folder is the source of this sync, so it must not ask to delete them.
	want := []string{
		"kept 1 link to " + agents + ", which is empty: if its drive is not connected, connect it; otherwise sync agents with --force to remove it",
		"kept 1 link to " + rules + ", which is empty: if its drive is not connected, connect it; otherwise sync agents with --force to remove it",
	}
	if got := empty.Warnings(); !slices.Equal(got, want) {
		t.Errorf("warnings: %q", got)
	}
	if got := left(); got != 2 {
		t.Errorf("%d links left, want 2", got)
	}
	extra(true)
	if got := left(); got != 0 {
		t.Errorf("%d links left with force, want 0", got)
	}
}

func TestSyncExtra_DryRunLeavesOrphanLinks(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	writeDetachFile(t, filepath.Join(source, "stays.md"), "x")
	link := filepath.Join(target, "gone.md")
	if err := os.Symlink(filepath.Join(source, "gone.md"), link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	for _, dryRun := range []bool{true, false} {
		if _, errs := pruneExtraOrphans(target, source, map[string]bool{"stays.md": true}, "merge", nil, dryRun); len(errs) > 0 {
			t.Fatal(errs)
		}
		if _, err := os.Lstat(link); (err == nil) != dryRun {
			t.Errorf("dry run %v: %v", dryRun, err)
		}
	}
}

// Without file links a merge extra uses copies, which sync tracks and prunes.
func TestSyncExtra_CopiesOfAnEmptySourceFolder(t *testing.T) {
	t.Cleanup(SetFileLinksForTest(false))
	source, target := t.TempDir(), t.TempDir()
	for _, rel := range []string{"r.md", "a__b/n.md", "gone/n.md"} {
		writeDetachFile(t, filepath.Join(source, filepath.FromSlash(rel)), rel)
	}
	run := func(force bool) *ExtraResult {
		res, err := SyncExtraTarget(config.ExtraConfig{Name: "rules"}, config.ExtraTargetConfig{}, source, target, "merge", nil, ExtraSyncOptions{Force: force})
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	run(false)
	emptyFolder(t, filepath.Join(source, "a__b"))
	if err := os.RemoveAll(filepath.Join(source, "gone")); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if res := run(false); len(res.Warnings) == 0 || !strings.Contains(strings.Join(res.Warnings, "\n"), "kept 1 file from "+filepath.Join(source, "a__b")+", which is empty") {
			t.Errorf("warnings: %q", res.Warnings)
		}
	}
	for rel, want := range map[string]bool{"r.md": true, "a__b/n.md": true, "gone/n.md": false} {
		if _, err := os.Lstat(filepath.Join(target, filepath.FromSlash(rel))); (err == nil) != want {
			t.Errorf("%s: %v, want in the target: %v", rel, err, want)
		}
	}
	if res := run(true); res.Pruned != 1 {
		t.Errorf("force pruned %d, want 1", res.Pruned)
	}
}

func TestSyncExtra_KeepsFilesOfAnUnreadableSourceFolder(t *testing.T) {
	if os.Geteuid() == 0 || runtime.GOOS == "windows" {
		t.Skip("root, and Windows, read directories regardless of mode")
	}
	for _, mode := range []string{"merge", "copy"} {
		source, target := t.TempDir(), t.TempDir()
		writeDetachFile(t, filepath.Join(source, "r.md"), "r")
		writeDetachFile(t, filepath.Join(source, "nas", "n.md"), "n")
		run := func(force bool) {
			if _, err := SyncExtraTarget(config.ExtraConfig{Name: "rules"}, config.ExtraTargetConfig{}, source, target, mode, nil, ExtraSyncOptions{Force: force}); err != nil {
				t.Fatal(err)
			}
		}
		run(false)
		nas := filepath.Join(source, "nas")
		if err := os.Chmod(nas, 0); err != nil {
			t.Fatal(err)
		}
		defer os.Chmod(nas, 0755) //nolint:errcheck
		run(false)
		run(true)
		if _, err := os.Lstat(filepath.Join(target, "nas", "n.md")); err != nil {
			t.Errorf("%s: %v", mode, err)
		}
	}
}

func TestEmptyExtraSources_Keeps(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	for _, dir := range []string{"nas", "a__b", "c"} {
		if err := os.MkdirAll(filepath.Join(source, dir), 0755); err != nil {
			t.Fatal(err)
		}
	}
	writeDetachFile(t, filepath.Join(source, "r.md"), "r")
	empty := NewEmptyExtraSources(target, source)
	for name, want := range map[string]bool{filepath.Join("nas", "n.md"): true, filepath.Join("gone", "n.md"): false, "x.md": false,
		filepath.Join("a__b", "n.md"): true, "c__n.md": false} { // a copy has the path of its source
		if got := empty.Keeps(name); got != want {
			t.Errorf("%s: kept = %v, want %v", name, got, want)
		}
	}
}

// A folder that cannot be read says nothing about what was deleted, so its
// entries stay, with --force too.
func TestSync_KeepsEntriesOfAnUnreadableSourceFolder(t *testing.T) {
	if os.Geteuid() == 0 || runtime.GOOS == "windows" {
		t.Skip("root, and Windows, read directories regardless of mode")
	}
	for _, tt := range []struct {
		name, folder string
		mode         os.FileMode
		remove       string
		pruned       int
	}{
		{name: "whole source", folder: ".", mode: 0},
		{name: "folder in the source", folder: "nas", mode: 0},
		{name: "folder that lists but cannot be entered", folder: "nas", mode: 0444},
		{name: "whole source that lists but cannot be entered", folder: ".", mode: 0444},
		{name: "other entries are still pruned", folder: "nas", mode: 0, remove: "gone", pruned: 1},
	} {
		for _, kind := range []string{"skills merge", "skills copy", "agents copy"} {
			for _, force := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s %s force=%v", tt.name, kind, force), func(t *testing.T) {
					source, target := filepath.Join(t.TempDir(), "source"), filepath.Join(t.TempDir(), "target")
					resKind, mode, _ := strings.Cut(kind, " ")
					file := func(rel string) string {
						if resKind == "agents" {
							return filepath.Join(source, rel+".md")
						}
						return filepath.Join(source, rel, "SKILL.md")
					}
					for _, rel := range []string{"nas/one", "gone"} {
						writeDetachFile(t, file(rel), "---\nname: "+filepath.Base(rel)+"\n---\n")
					}
					run := func(force bool) (pruned, warnings []string) {
						t.Helper()
						var err error
						if resKind == "agents" {
							agents, discoverErr := resource.AgentKind{}.Discover(source)
							res := runAgentTarget(AgentTarget{Name: "claude", Path: target, Config: config.ResourceTargetConfig{Mode: mode}}, agents, AgentRunOptions{Source: source, Force: force,
								ResolveExtension: func(string) (*ExtensionSpec, error) { return nil, nil }})
							pruned, warnings, err = res.Pruned, res.Warnings, errors.Join(discoverErr, res.Err)
						} else {
							skills, discoverErr := DiscoverSourceSkills(source)
							res := SyncSkillTarget(SkillTarget{Name: "claude", Target: config.TargetConfig{Path: target}, Mode: mode}, skills, SkillRunOptions{Source: source, Force: force})
							pruned, warnings, err = res.Pruned, res.Warnings, errors.Join(discoverErr, res.Err)
						}
						if err != nil {
							t.Fatal(err)
						}
						return pruned, warnings
					}
					run(false)
					if tt.remove != "" {
						if err := os.RemoveAll(strings.TrimSuffix(file(tt.remove), string(filepath.Separator)+"SKILL.md")); err != nil {
							t.Fatal(err)
						}
					}
					folder := filepath.Join(source, tt.folder)
					if err := os.Chmod(folder, tt.mode); err != nil {
						t.Fatal(err)
					}
					t.Cleanup(func() { os.Chmod(folder, 0755) })

					pruned, warnings := run(force)
					if len(pruned) != tt.pruned || len(warnings) != 1 || !strings.Contains(warnings[0], "from "+folder+", which cannot be read") {
						t.Errorf("pruned %v, warnings %q", pruned, warnings)
					}
				})
			}
		}
	}
}

// A link that leads to itself holds nothing, so what it replaced is gone.
func TestSyncSkillTarget_PrunesBelowALinkToItself(t *testing.T) {
	source, target := filepath.Join(t.TempDir(), "source"), filepath.Join(t.TempDir(), "target")
	writeDetachFile(t, filepath.Join(source, "nas", "one", "SKILL.md"), "---\nname: one\n---\n")
	writeDetachFile(t, filepath.Join(source, "top", "SKILL.md"), "---\nname: top\n---\n")
	run := func() SkillTargetResult {
		skills, err := DiscoverSourceSkills(source)
		if err != nil {
			t.Fatal(err)
		}
		return SyncSkillTarget(SkillTarget{Name: "claude", Target: config.TargetConfig{Path: target}, Mode: "copy"}, skills, SkillRunOptions{Source: source})
	}
	run()
	if err := os.RemoveAll(filepath.Join(source, "nas")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("nas", filepath.Join(source, "nas")); err != nil {
		t.Skipf("symlinks are not available: %v", err)
	}
	if res := run(); len(res.Pruned) != 1 || len(res.Warnings) != 0 {
		t.Errorf("pruned %v, warnings %q", res.Pruned, res.Warnings)
	}
}

func TestNoSkillsWarning(t *testing.T) {
	source := t.TempDir()
	if got := NoSkillsWarning(source); !strings.Contains(got, "is empty") {
		t.Errorf("empty source: %q", got)
	}
	if os.Geteuid() == 0 || runtime.GOOS == "windows" {
		t.Skip("root, and Windows, read directories regardless of mode")
	}
	if err := os.Chmod(source, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(source, 0755) })
	if got := NoSkillsWarning(source); !strings.Contains(got, "cannot be read: "+source) {
		t.Errorf("unreadable source: %q", got)
	}
}

// A file that took the place of a folder was put there: what the folder held is gone.
func TestSyncSkillTarget_PrunesBelowAFileThatReplacedTheFolder(t *testing.T) {
	source, target := filepath.Join(t.TempDir(), "source"), filepath.Join(t.TempDir(), "target")
	writeDetachFile(t, filepath.Join(source, "nas", "one", "SKILL.md"), "---\nname: one\n---\n")
	run := func() SkillTargetResult {
		skills, err := DiscoverSourceSkills(source)
		if err != nil {
			t.Fatal(err)
		}
		return SyncSkillTarget(SkillTarget{Name: "claude", Target: config.TargetConfig{Path: target}, Mode: "copy"}, skills, SkillRunOptions{Source: source})
	}
	run()
	if err := os.RemoveAll(filepath.Join(source, "nas")); err != nil {
		t.Fatal(err)
	}
	writeDetachFile(t, filepath.Join(source, "nas"), "a file")
	if res := run(); len(res.Pruned) != 1 || len(res.Warnings) != 0 {
		t.Errorf("pruned %v, warnings %q", res.Pruned, res.Warnings)
	}
}
