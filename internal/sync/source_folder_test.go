package sync

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/resource"
)

func writeSourceFile(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("---\nname: notes\ndescription: d\n---\nonly copy\n"), 0644); err != nil {
		t.Fatal(err)
	}
}

func symlinkOrSkip(t *testing.T, dest, link string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(link), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(dest, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
}

// Each layout lets the source and a real target folder share files. Every
// refused mode used to delete the only copy, some of them only with --force.
func TestSync_RefusesTargetThatSharesFilesWithSource(t *testing.T) {
	layouts := []struct {
		name  string
		file  string // the only copy, below the root
		link  [2]string
		modes []string
	}{
		{"source links to target", "target/notes/SKILL.md", [2]string{"target", "source"}, []string{"symlink", "merge", "copy"}},
		{"target reached through a linked parent", "source/notes/SKILL.md", [2]string{".", "via"}, []string{"symlink", "merge", "copy"}},
		{"source inside target", "target/team/notes/SKILL.md", [2]string{"target/team", "source"}, []string{"symlink"}},
		{"target inside source", "source/target/notes/SKILL.md", [2]string{}, []string{"symlink"}},
		{"source entry links into target", "target/notes/SKILL.md", [2]string{"target/notes", "source/notes"}, []string{"symlink"}},
	}
	for _, l := range layouts {
		for _, mode := range l.modes {
			for _, force := range []bool{false, true} {
				for _, dryRun := range []bool{false, true} {
					name := l.name + "/" + mode
					if force {
						name += "/force"
					}
					if dryRun {
						name += "/dry-run"
					}
					t.Run(name, func(t *testing.T) {
						root := t.TempDir()
						file := filepath.Join(root, filepath.FromSlash(l.file))
						writeSourceFile(t, file)
						if l.link[1] != "" {
							symlinkOrSkip(t, filepath.Join(root, l.link[0]), filepath.Join(root, l.link[1]))
						}
						source, target := filepath.Join(root, "source"), filepath.Join(root, "target")
						switch l.link[1] {
						case "via":
							target = filepath.Join(root, "via", "source")
						case "":
							target = filepath.Join(source, "target")
						}

						skills, err := DiscoverSourceSkills(source)
						if err != nil {
							t.Fatal(err)
						}
						tc := config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: target, Mode: mode}}
						if r := SyncSkillTarget(SkillTarget{Name: "claude", Target: tc, Mode: mode}, skills, SkillRunOptions{Source: source, Force: force, DryRun: dryRun}); r.Err == nil || errors.Is(r.Err, ErrLocalEdits) {
							t.Errorf("skills: got %v, want an error that offers no Force", r.Err)
						}
						agents := []resource.DiscoveredResource{}
						ar := RunAgentSync([]AgentTarget{{Name: "claude", Path: target, Config: config.ResourceTargetConfig{Mode: mode}}}, agents, AgentRunOptions{Source: source, Force: force, DryRun: dryRun,
							ResolveExtension: func(string) (*ExtensionSpec, error) { return nil, nil }})
						if ar[0].SyncErr == nil {
							t.Error("agents: want an error")
						}
						if _, err := SyncExtraTarget(config.ExtraConfig{Name: "rules"}, config.ExtraTargetConfig{}, source, target, mode, nil, ExtraSyncOptions{Force: force, DryRun: dryRun}); err == nil {
							t.Error("extras: want an error")
						}
						if data, err := os.ReadFile(file); err != nil || !strings.Contains(string(data), "only copy") {
							t.Errorf("the only copy is gone: %v", err)
						}
					})
				}
			}
		}
	}
}

func TestCheckSourceApart_AllowsSeparateFolders(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "skills")
	writeSourceFile(t, filepath.Join(source, "notes", "SKILL.md"))
	sibling := filepath.Join(root, "skills-old") // shares only a name prefix
	writeSourceFile(t, filepath.Join(sibling, "notes", "SKILL.md"))

	for _, target := range []string{sibling, filepath.Join(root, "missing")} {
		if err := checkSourceApart(target, source, true); err != nil {
			t.Errorf("%s: %v", filepath.Base(target), err)
		}
	}

	linked := filepath.Join(root, "linked")
	symlinkOrSkip(t, source, linked) // already in symlink mode
	if err := checkSourceApart(linked, source, true); err != nil {
		t.Errorf("linked: %v", err)
	}
}

func TestCheckSourceApart_SkipsUnreadableSourceFolder(t *testing.T) {
	root := t.TempDir()
	source, target := filepath.Join(root, "source"), filepath.Join(root, "target")
	locked := filepath.Join(source, "locked")
	writeSourceFile(t, filepath.Join(locked, "SKILL.md"))
	writeSourceFile(t, filepath.Join(target, "own", "SKILL.md"))
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(locked, 0755) })
	if _, err := os.ReadDir(locked); err == nil {
		t.Skip("root, and Windows, read directories regardless of mode")
	}
	if err := checkSourceApart(target, source, true); err != nil {
		t.Error(err)
	}
}

// Merge and copy mode replace single entries, so one that is the source, or
// holds it, must survive even with --force.
func TestSync_ForceKeepsEntryThatHoldsTheSource(t *testing.T) {
	for _, mode := range []string{"merge", "copy"} {
		t.Run("skills/"+mode, func(t *testing.T) {
			target := filepath.Join(t.TempDir(), "target")
			source := filepath.Join(target, "team")
			file := filepath.Join(source, "team", "SKILL.md")
			writeSourceFile(t, file)
			skills, err := DiscoverSourceSkills(source)
			if err != nil {
				t.Fatal(err)
			}
			tc := config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: target, Mode: mode}}
			if r := SyncSkillTarget(SkillTarget{Name: "claude", Target: tc, Mode: mode}, skills, SkillRunOptions{Source: source, Force: true}); r.Err == nil || errors.Is(r.Err, ErrLocalEdits) {
				t.Errorf("got %v, want an error that offers no Force", r.Err)
			}
			if _, err := os.ReadFile(file); err != nil {
				t.Errorf("the only copy is gone: %v", err)
			}
		})
	}

	upper := &ExtensionSpec{Name: "upper", Run: []string{"tr", "a-z", "A-Z"}}
	for _, tt := range []struct {
		name string
		run  func(agents []resource.DiscoveredResource, source, target string)
	}{
		{"agents/merge", func(a []resource.DiscoveredResource, source, target string) {
			SyncAgents(a, source, target, "merge", false, true)
		}},
		{"agents/copy, then excluded", func(a []resource.DiscoveredResource, source, target string) {
			SyncAgents(a, source, target, "copy", false, true)
			PruneOrphanAgentCopies(target, nil, "", nil, false)
		}},
		{"agents/extension", func(a []resource.DiscoveredResource, source, target string) {
			SyncAgentsTransform(a, source, target, "copy", upper, false, true)
		}},
		{"extras/merge", func(_ []resource.DiscoveredResource, source, target string) {
			SyncExtraTarget(config.ExtraConfig{Name: "rules"}, config.ExtraTargetConfig{}, source, target, "merge", nil, ExtraSyncOptions{Force: true})
		}},
		{"extras/extension", func(_ []resource.DiscoveredResource, source, target string) {
			SyncExtraTarget(config.ExtraConfig{Name: "rules"}, config.ExtraTargetConfig{}, source, target, "copy", upper, ExtraSyncOptions{Force: true})
		}},
		{"extras/single file", func(_ []resource.DiscoveredResource, source, target string) {
			SyncExtraTarget(config.ExtraConfig{Name: "rules", File: "notes.md"}, config.ExtraTargetConfig{}, source, target, "merge", nil, ExtraSyncOptions{})
		}},
		{"extras/prepend", func(_ []resource.DiscoveredResource, source, target string) {
			SyncExtraTarget(config.ExtraConfig{Name: "rules", File: "notes.md"}, config.ExtraTargetConfig{}, source, target, "prepend", nil, ExtraSyncOptions{})
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			source, target := filepath.Join(root, "source"), filepath.Join(root, "target")
			file := filepath.Join(target, "notes.md")
			writeSourceFile(t, file)
			before, _ := os.ReadFile(file)
			symlinkOrSkip(t, file, filepath.Join(source, "notes.md"))
			tt.run([]resource.DiscoveredResource{{Name: "notes", FlatName: "notes.md", RelPath: "notes.md", AbsPath: filepath.Join(source, "notes.md")}}, source, target)
			if after, err := os.ReadFile(file); err != nil || string(after) != string(before) {
				t.Errorf("the only copy changed: %q, %v", after, err)
			}
		})
	}
}

// Agents and extras that leave symlink mode still have the whole folder linked
// to the source, so each target file is the source file.
func TestSync_ForceAfterSymlinkModeKeepsSource(t *testing.T) {
	root := t.TempDir()
	source, target := filepath.Join(root, "source"), filepath.Join(root, "target")
	file := filepath.Join(source, "notes.md")
	writeSourceFile(t, file)
	symlinkOrSkip(t, source, target)

	agent := resource.DiscoveredResource{Name: "notes", FlatName: "notes.md", RelPath: "notes.md", AbsPath: file}
	if _, err := SyncAgents([]resource.DiscoveredResource{agent}, source, target, "merge", false, true); err != nil {
		t.Error(err)
	}
	if _, err := SyncExtraTarget(config.ExtraConfig{Name: "rules"}, config.ExtraTargetConfig{}, source, target, "merge", nil, ExtraSyncOptions{Force: true}); err != nil {
		t.Error(err)
	}
	if _, err := os.ReadFile(file); err != nil {
		t.Errorf("the source file is gone: %v", err)
	}
}

// An earlier version recorded the source's own files as copies in that state,
// so excluding one must not prune it from the source.
func TestSync_PruneAfterSymlinkModeKeepsSource(t *testing.T) {
	root := t.TempDir()
	source, target := filepath.Join(root, "source"), filepath.Join(root, "target")
	file := filepath.Join(source, "notes.md")
	writeSourceFile(t, file)
	symlinkOrSkip(t, source, target)
	record := func() {
		copies := loadCopyTracker(target)
		copies.record("notes.md", "")
		if err := copies.save(); err != nil {
			t.Fatal(err)
		}
	}

	for _, mode := range []string{"copy", "merge"} {
		record()
		RunAgentSync([]AgentTarget{{Name: "claude", Path: target, Config: config.ResourceTargetConfig{Mode: mode}}}, nil, AgentRunOptions{Source: source,
			ResolveExtension: func(string) (*ExtensionSpec, error) { return nil, nil }})
		record()
		if _, err := SyncExtraTarget(config.ExtraConfig{Name: "rules"}, config.ExtraTargetConfig{Exclude: []string{"notes.md"}}, source, target, mode, nil, ExtraSyncOptions{}); err != nil {
			t.Error(err)
		}
		if _, err := os.ReadFile(file); err != nil {
			t.Fatalf("%s: the source file is gone: %v", mode, err)
		}
	}
}

// The documented way out of a shared folder is to remove the extra or target.
func TestClearExtraTarget_KeepsTheSourceItself(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "notes.md")
	writeSourceFile(t, file)
	ClearExtraTarget(config.ExtraConfig{}, dir, dir, "", "copy", map[string]bool{"notes.md": true}, nil)

	source := filepath.Join(t.TempDir(), "source")
	symlinkOrSkip(t, file, filepath.Join(source, "notes.md"))
	ClearExtraTarget(config.ExtraConfig{}, source, dir, "", "copy", map[string]bool{"notes.md": true}, nil)
	for _, mode := range []string{"copy", "merge"} {
		ClearExtraTarget(config.ExtraConfig{File: "notes.md"}, source, dir, "", mode, nil, nil)
	}
	if _, err := os.ReadFile(file); err != nil {
		t.Errorf("the source file is gone: %v", err)
	}
}

func TestSync_ForcePruneKeepsSourceInsideTarget(t *testing.T) {
	for _, mode := range []string{"merge", "copy"} {
		target := filepath.Join(t.TempDir(), "target")
		source := filepath.Join(target, "_team") // named like a tracked repo
		file := filepath.Join(source, "notes", "SKILL.md")
		writeSourceFile(t, file)
		manifest, err := ReadManifest(target)
		if err != nil {
			t.Fatal(err)
		}
		manifest.Managed["_team"] = "0"
		if err := WriteManifest(target, manifest); err != nil {
			t.Fatal(err)
		}
		skills, err := DiscoverSourceSkills(source)
		if err != nil {
			t.Fatal(err)
		}
		tc := config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: target, Mode: mode}}
		if r := SyncSkillTarget(SkillTarget{Name: "claude", Target: tc, Mode: mode}, skills, SkillRunOptions{Source: source, Force: true}); r.Err != nil {
			t.Errorf("%s: %v", mode, r.Err)
		}
		if _, err := os.ReadFile(file); err != nil {
			t.Errorf("%s: the source is gone: %v", mode, err)
		}
	}
}

func TestHoldsSource_HardLinkIsASecondName(t *testing.T) {
	root := t.TempDir()
	source, target := filepath.Join(root, "source", "notes.md"), filepath.Join(root, "target", "notes.md")
	writeSourceFile(t, source)
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(source, target); err != nil {
		t.Skipf("hard links unavailable: %v", err)
	}
	if HoldsSource(target, source) {
		t.Error("a hard link can be replaced without losing the source")
	}
}

func TestPruneOrphanCopies_KeepsSymlinkedSkillPointingIntoTarget(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source")
	target := filepath.Join(root, "target")

	// Source skill is a symlink pointing to a real directory inside target.
	realSkill := filepath.Join(target, "kept-real")
	writeSourceFile(t, filepath.Join(realSkill, "SKILL.md"))
	symlinkOrSkip(t, realSkill, filepath.Join(source, "kept-real"))

	// Source group directory is a symlink pointing to a real directory inside target.
	realGroup := filepath.Join(target, "team")
	writeSourceFile(t, filepath.Join(realGroup, "nested", "SKILL.md"))
	symlinkOrSkip(t, realGroup, filepath.Join(source, "team"))

	// Ordinary orphan copy outside source should be pruned.
	orphan := filepath.Join(target, "orphan")
	writeSourceFile(t, filepath.Join(orphan, "SKILL.md"))
	otherSrc := filepath.Join(source, "other")
	writeSourceFile(t, filepath.Join(otherSrc, "SKILL.md"))

	manifest, err := ReadManifest(target)
	if err != nil {
		t.Fatal(err)
	}
	manifest.Managed["kept-real"] = "abc"
	manifest.Managed["team"] = "def"
	manifest.Managed["orphan"] = deliveredChecksum(t, orphan)
	if err := WriteManifest(target, manifest); err != nil {
		t.Fatal(err)
	}

	allSkills := []DiscoveredSkill{
		{SourcePath: filepath.Join(source, "kept-real"), RelPath: "kept-real", FlatName: "kept-real"},
		{SourcePath: filepath.Join(source, "team", "nested"), RelPath: "team/nested", FlatName: "team__nested"},
		{SourcePath: otherSrc, RelPath: "other", FlatName: "other"},
	}

	res, err := PruneOrphanCopiesWithSkills(target, source, allSkills, nil, []string{"kept-real", "team__nested", "orphan"}, "claude", "flat", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Removed) != 1 || res.Removed[0] != "orphan" {
		t.Fatalf("removed = %v, want [orphan]", res.Removed)
	}
	if _, err := os.Stat(filepath.Join(realSkill, "SKILL.md")); err != nil {
		t.Errorf("symlinked skill inside target was removed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(realGroup, "nested", "SKILL.md")); err != nil {
		t.Errorf("symlinked group inside target was removed: %v", err)
	}
	if _, err := os.Stat(orphan); !os.IsNotExist(err) {
		t.Errorf("orphan copy should be removed, stat err = %v", err)
	}
}

func TestPruneOrphanCopies_SourceInsideTargetKeepsSourceAndPrunesOthers(t *testing.T) {
	target := filepath.Join(t.TempDir(), "target")
	source := filepath.Join(target, "_team")

	manifest := &Manifest{
		Managed: make(map[string]string),
		Mtimes:  make(map[string]int64),
		Naming:  make(map[string]string),
		Origins: make(map[string]string),
	}
	manifest.Managed["_team"] = "0"

	allSkills := make([]DiscoveredSkill, 0, 50)
	exclude := make([]string, 0, 20)
	for i := range 50 {
		name := fmt.Sprintf("team-skill-%02d", i)
		sdir := filepath.Join(source, name)
		writeSourceFile(t, filepath.Join(sdir, "SKILL.md"))
		allSkills = append(allSkills, DiscoveredSkill{
			SourcePath: sdir,
			RelPath:    name,
			FlatName:   name,
		})
	}
	for i := range 20 {
		orphanName := fmt.Sprintf("orphan-%02d", i)
		writeSourceFile(t, filepath.Join(target, orphanName, "SKILL.md"))
		manifest.Managed[orphanName] = deliveredChecksum(t, filepath.Join(target, orphanName))
		exclude = append(exclude, orphanName)
	}
	if err := WriteManifest(target, manifest); err != nil {
		t.Fatal(err)
	}

	res, err := PruneOrphanCopiesWithSkills(target, source, allSkills, nil, exclude, "claude", "flat", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Removed) != 20 {
		t.Fatalf("removed = %d, want 20", len(res.Removed))
	}
	if _, err := os.Stat(filepath.Join(source, "team-skill-00", "SKILL.md")); err != nil {
		t.Errorf("source inside target was removed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(target, "orphan-00")); !os.IsNotExist(err) {
		t.Errorf("orphan-00 should be removed, stat err = %v", err)
	}
}

func BenchmarkPruneOrphanCopies_DisabledMany(b *testing.B) {
	for _, tc := range []struct {
		skills   int
		disabled int
	}{
		{150, 50},
		{600, 200},
	} {
		b.Run(fmt.Sprintf("skills=%d/disabled=%d", tc.skills, tc.disabled), func(b *testing.B) {
			root := b.TempDir()
			source := filepath.Join(root, "source")
			target := filepath.Join(root, "target")
			if err := os.MkdirAll(source, 0755); err != nil {
				b.Fatal(err)
			}
			if err := os.MkdirAll(target, 0755); err != nil {
				b.Fatal(err)
			}
			allSkills := make([]DiscoveredSkill, 0, tc.skills)
			exclude := make([]string, 0, tc.disabled)
			manifest := &Manifest{
				Managed: make(map[string]string, tc.skills),
				Mtimes:  make(map[string]int64, tc.skills),
				Naming:  make(map[string]string, tc.skills),
				Origins: make(map[string]string, tc.skills),
			}
			for i := range tc.skills {
				name := fmt.Sprintf("skill-%04d", i)
				sdir := filepath.Join(source, name)
				tdir := filepath.Join(target, name)
				if err := os.MkdirAll(sdir, 0755); err != nil {
					b.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(sdir, "SKILL.md"), []byte("---\nname: "+name+"\ndescription: d\n---\n"), 0644); err != nil {
					b.Fatal(err)
				}
				if err := os.MkdirAll(tdir, 0755); err != nil {
					b.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(tdir, "SKILL.md"), []byte("---\nname: "+name+"\ndescription: d\n---\n"), 0644); err != nil {
					b.Fatal(err)
				}
				allSkills = append(allSkills, DiscoveredSkill{
					SourcePath: sdir,
					RelPath:    name,
					FlatName:   name,
				})
				manifest.Managed[name] = "abc"
				if i < tc.disabled {
					exclude = append(exclude, name)
				}
			}
			if err := WriteManifest(target, manifest); err != nil {
				b.Fatal(err)
			}

			origDiag := DiagOutput
			DiagOutput = io.Discard
			b.Cleanup(func() { DiagOutput = origDiag })

			b.ResetTimer()
			for range b.N {
				res, err := PruneOrphanCopiesWithSkills(target, source, allSkills, nil, exclude, "claude", "flat", true)
				if err != nil {
					b.Fatal(err)
				}
				if len(res.Removed) != tc.disabled {
					b.Fatalf("removed = %d, want %d", len(res.Removed), tc.disabled)
				}
			}
		})
	}
}

func TestTargetSourceIndexMatchesDirectoryIdentity(t *testing.T) {
	root := t.TempDir()
	source, target := filepath.Join(root, "source"), filepath.Join(root, "target")
	for _, dir := range []string{filepath.Join(source, "nested"), target} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	// Move the directory after indexing to exercise a second path to the
	// same directory identity without requiring a privileged bind mount.
	idx := newTargetSourceIndex([]DiscoveredSkill{{SourcePath: filepath.Join(source, "nested")}})
	dest := filepath.Join(target, "notes")
	if err := os.Rename(source, dest); err != nil {
		t.Fatal(err)
	}
	if !idx.holds(dest) {
		t.Fatal("source ancestor reached through another parent must be protected")
	}
}
