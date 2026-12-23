package sync

import (
	"errors"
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
			PruneOrphanAgentCopies(target, nil, "", false)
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
		copies.record("notes.md")
		if err := copies.save(); err != nil {
			t.Fatal(err)
		}
	}

	for _, mode := range []string{"copy", "merge"} {
		record()
		RunAgentSync([]AgentTarget{{Name: "claude", Path: target, Config: config.ResourceTargetConfig{Mode: mode}}}, nil, AgentRunOptions{Source: source,
			ResolveExtension: func(string) (*ExtensionSpec, error) { return nil, nil }})
		record()
		cfg := config.ExtraTargetConfig{Path: target, Mode: mode, Exclude: []string{"notes.md"}}
		extra := config.ExtraConfig{Name: "rules"}
		preview, err := SyncExtraTarget(extra, cfg, source, target, mode, nil, ExtraSyncOptions{DryRun: true})
		if err != nil {
			t.Fatal(err)
		}
		if preview.Pruned != 0 {
			t.Errorf("%s: dry run would prune %d files", mode, preview.Pruned)
		}
		if removed := ExtraMergeOrphans(source, cfg, nil); len(removed) != 0 {
			t.Errorf("%s: diff would remove %v", mode, removed)
		}
		if _, err := SyncExtraTarget(extra, cfg, source, target, mode, nil, ExtraSyncOptions{}); err != nil {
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
	ClearExtraTarget("", dir, dir, "", "copy", map[string]bool{"notes.md": true})

	source := filepath.Join(t.TempDir(), "source")
	symlinkOrSkip(t, file, filepath.Join(source, "notes.md"))
	ClearExtraTarget("", source, dir, "", "copy", map[string]bool{"notes.md": true})
	for _, mode := range []string{"copy", "merge"} {
		ClearExtraTarget("notes.md", source, dir, "", mode, nil)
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
