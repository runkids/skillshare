package server

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"skillshare/internal/config"
	ssync "skillshare/internal/sync"
)

func TestComputeTargetDiff_MergeRelativeLinkThroughTargetAlias(t *testing.T) {
	root := t.TempDir()
	source, target := filepath.Join(root, "source"), filepath.Join(root, "target")
	skill := filepath.Join(source, "alpha")
	physical := filepath.Join(root, "physical", "nested")
	for _, dir := range []string{skill, physical} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(skill, "SKILL.md"), []byte("---\nname: alpha\n---\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(physical, target); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	cfg := config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: target, Mode: "merge"}}
	if _, err := ssync.SyncTargetMerge("test", cfg, source, false, false, root); err != nil {
		t.Fatal(err)
	}
	discovered, err := ssync.DiscoverSourceSkills(source)
	if err != nil {
		t.Fatal(err)
	}
	diff := (&Server{}).computeTargetDiff("test", cfg, discovered, "merge", source, nil)
	if len(diff.Items) != 0 {
		t.Fatalf("synced link reported by diff: %+v", diff.Items)
	}
}

func TestComputeTargetDiff_NamingChangeReportsRename(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	addTrackedRepo(t, source, "_emil-design")
	for _, dir := range []string{filepath.Join(source, "_emil-design", "skills", "prototype"), filepath.Join(target, "prototype")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: prototype\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	checksum, err := ssync.DirChecksum(filepath.Join(target, "prototype"))
	if err != nil {
		t.Fatal(err)
	}
	manifest := &ssync.Manifest{Managed: map[string]string{"prototype": checksum}, Naming: map[string]string{"prototype": "standard"}}
	if err := ssync.WriteManifest(target, manifest); err != nil {
		t.Fatal(err)
	}
	discovered, err := ssync.DiscoverSourceSkills(source)
	if err != nil {
		t.Fatal(err)
	}

	dt := (&Server{}).computeTargetDiff("claude", config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: target, Mode: "copy", TargetNaming: "prefixed"}}, discovered, "merge", source, nil)
	if len(dt.Items) != 1 || dt.Items[0].Skill != "emil-design-prototype" || dt.Items[0].Action != "update" || dt.Items[0].Reason != "renamed from prototype (target naming changed)" {
		t.Fatalf("items = %+v, want one update renaming prototype", dt.Items)
	}
	if err := os.WriteFile(filepath.Join(target, "prototype", "SKILL.md"), []byte("# Local edit"), 0644); err != nil {
		t.Fatal(err)
	}
	dt = (&Server{}).computeTargetDiff("claude", config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: target, Mode: "copy", TargetNaming: "prefixed"}}, discovered, "merge", source, nil)
	if len(dt.Items) != 1 || !strings.Contains(dt.Items[0].Reason, ssync.EditedCopyReason) {
		t.Fatalf("edited rename: %+v", dt.Items)
	}
}

func TestComputeTargetDiff_StaleRecordedNamingIsAnUpdate(t *testing.T) {
	// A sync renamed the entry and saved the manifest, then stopped before re-copying it.
	source, target := t.TempDir(), t.TempDir()
	addTrackedRepo(t, source, "_emil-design")
	src := filepath.Join(source, "_emil-design", "skills", "prototype")
	for _, dir := range []string{src, filepath.Join(target, "emil-design-prototype")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: prototype\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	checksum, err := ssync.DirChecksumWithIgnore(src, nil)
	if err != nil {
		t.Fatal(err)
	}
	manifest := &ssync.Manifest{Managed: map[string]string{"emil-design-prototype": checksum}, Naming: map[string]string{"emil-design-prototype": "standard"}}
	if err := ssync.WriteManifest(target, manifest); err != nil {
		t.Fatal(err)
	}
	discovered, err := ssync.DiscoverSourceSkills(source)
	if err != nil {
		t.Fatal(err)
	}

	dt := (&Server{}).computeTargetDiff("claude", config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: target, Mode: "copy", TargetNaming: "prefixed"}}, discovered, "merge", source, nil)
	if len(dt.Items) != 1 || dt.Items[0].Action != "update" || dt.Items[0].Reason != "target naming changed" {
		t.Fatalf("items = %+v, want one update for the stale naming", dt.Items)
	}
}

func TestComputeTargetDiff_LocalFolderOnNewNameKeepsLegacyEntry(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	addTrackedRepo(t, source, "_emil-design")
	for _, dir := range []string{filepath.Join(source, "_emil-design", "skills", "prototype"), filepath.Join(target, "prototype"), filepath.Join(target, "emil-design-prototype")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: prototype\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// prototype is the managed copy; emil-design-prototype is the user's folder.
	manifest := &ssync.Manifest{Managed: map[string]string{"prototype": "x"}, Naming: map[string]string{"prototype": "standard"}}
	if err := ssync.WriteManifest(target, manifest); err != nil {
		t.Fatal(err)
	}
	discovered, err := ssync.DiscoverSourceSkills(source)
	if err != nil {
		t.Fatal(err)
	}

	dt := (&Server{}).computeTargetDiff("claude", config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: target, Mode: "copy", TargetNaming: "prefixed"}}, discovered, "merge", source, nil)
	if len(dt.Items) != 1 || dt.Items[0].Skill != "emil-design-prototype" || dt.Items[0].Action != "kept" || dt.Items[0].Reason != ssync.KeptLegacyReason("prototype") {
		t.Fatalf("items = %+v, want the local folder reported with the kept legacy entry", dt.Items)
	}
}

func TestComputeTargetDiff_EditedCopy(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	if err := os.Mkdir(filepath.Join(source, "alpha"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "alpha", "SKILL.md"), []byte("# Alpha"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg := config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: target, Mode: "copy"}}
	if _, err := ssync.SyncTargetCopy("claude", cfg, source, false, false); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "alpha", "SKILL.md"), []byte("# Local"), 0644); err != nil {
		t.Fatal(err)
	}
	discovered, err := ssync.DiscoverSourceSkills(source)
	if err != nil {
		t.Fatal(err)
	}
	dt := (&Server{}).computeTargetDiff("claude", cfg, discovered, "copy", source, nil)
	if len(dt.Items) != 1 || dt.Items[0].Action != "skip" || dt.Items[0].Reason != ssync.EditedCopyReason {
		t.Fatalf("unexpected diff: %+v", dt.Items)
	}

	for _, mode := range []string{"copy", "merge"} {
		cfg.Skills.Mode = mode
		dt = (&Server{}).computeTargetDiff("claude", cfg, nil, mode, source, nil)
		if len(dt.Items) != 1 || dt.Items[0].Action != "skip" {
			t.Fatalf("%s: %+v", mode, dt.Items)
		}
	}
}

func TestComputeTargetDiff_ExecutableBit(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows files have no executable bit")
	}
	source, target := t.TempDir(), t.TempDir()
	if err := os.Mkdir(filepath.Join(source, "alpha"), 0755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"SKILL.md", "run.sh"} {
		if err := os.WriteFile(filepath.Join(source, "alpha", name), []byte("# Alpha"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	cfg := config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: target, Mode: "copy"}}
	if _, err := ssync.SyncTargetCopy("claude", cfg, source, false, false); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(source, "alpha", "run.sh"), 0755); err != nil {
		t.Fatal(err)
	}
	discovered, err := ssync.DiscoverSourceSkills(source)
	if err != nil {
		t.Fatal(err)
	}
	dt := (&Server{}).computeTargetDiff("claude", cfg, discovered, "copy", source, nil)
	if len(dt.Items) != 1 || dt.Items[0].Action != "update" || dt.Items[0].Reason != ssync.ExecutableChangedReason {
		t.Fatalf("unexpected diff: %+v", dt.Items)
	}
}

func TestComputeTargetDiff_MergeModeCopyModeCopyIsReplacedWithLink(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	for _, dir := range []string{filepath.Join(source, "alpha"), filepath.Join(target, "alpha")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: alpha\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	checksum, err := ssync.DirChecksumWithIgnore(filepath.Join(source, "alpha"), ssync.DefaultFileIgnorePatterns())
	if err != nil {
		t.Fatal(err)
	}
	if err := ssync.WriteManifest(target, &ssync.Manifest{Managed: map[string]string{"alpha": checksum}}); err != nil {
		t.Fatal(err)
	}
	discovered, err := ssync.DiscoverSourceSkills(source)
	if err != nil {
		t.Fatal(err)
	}

	dt := (&Server{}).computeTargetDiff("claude", config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: target, Mode: "merge"}}, discovered, "merge", source, nil)
	if len(dt.Items) != 1 || dt.Items[0].Action != "update" || dt.Items[0].Reason != ssync.CopyToLinkReason {
		t.Fatalf("items = %+v, want one update replacing the copy with a link", dt.Items)
	}
}

// A copy made under ignore: ["!.DS_Store"] holds .DS_Store; it is still copy mode's copy.
func TestComputeTargetDiff_MergeModeCopyWithReincludedDefaultIsReplacedWithLink(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	for _, dir := range []string{filepath.Join(source, "alpha"), filepath.Join(target, "alpha")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for name, body := range map[string]string{"SKILL.md": "---\nname: alpha\n---\n", ".DS_Store": "finder"} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	patterns := ssync.EffectiveFileIgnorePatterns([]string{"!.DS_Store"})
	checksum, err := ssync.DirChecksumWithIgnore(filepath.Join(source, "alpha"), patterns)
	if err != nil {
		t.Fatal(err)
	}
	if err := ssync.WriteManifest(target, &ssync.Manifest{Managed: map[string]string{"alpha": checksum}}); err != nil {
		t.Fatal(err)
	}
	discovered, err := ssync.DiscoverSourceSkills(source)
	if err != nil {
		t.Fatal(err)
	}

	dt := (&Server{}).computeTargetDiff("claude", config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: target, Mode: "merge"}}, discovered, "merge", source, patterns)
	if len(dt.Items) != 1 || dt.Items[0].Action != "update" || dt.Items[0].Reason != ssync.CopyToLinkReason {
		t.Fatalf("items = %+v, want one update replacing the copy with a link", dt.Items)
	}
}

func TestComputeTargetDiff_CountsNamingSkipsButNotSharedNames(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	skills := map[string]string{"a/dev": "dev", "b/dev": "dev", "odd": "not-odd"}
	for dir, name := range skills {
		if err := os.MkdirAll(filepath.Join(source, dir), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(source, dir, "SKILL.md"), []byte("---\nname: "+name+"\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	discovered, err := ssync.DiscoverSourceSkills(source)
	if err != nil {
		t.Fatal(err)
	}

	dt := (&Server{}).computeTargetDiff("claude", config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: target, Mode: "copy", TargetNaming: "standard"}}, discovered, "merge", source, nil)
	// The two dev skills sync under their flat names, so only odd is skipped.
	if dt.SkippedCount != 1 || dt.NamingSkippedCount != 1 {
		t.Fatalf("skipped = %d, naming = %d; want 1, 1", dt.SkippedCount, dt.NamingSkippedCount)
	}
}

// Entries whose source folder is empty are kept by sync, so the page lists the
// folder once instead of a removal for each.
func TestComputeTargetDiff_EmptySourceFolder(t *testing.T) {
	// The last case is a copy left from before the target changed to merge mode.
	for _, modes := range [][2]string{{"merge", "merge"}, {"copy", "copy"}, {"copy", "merge"}} {
		mode := modes[0]
		t.Run(strings.Join(modes[:], " to "), func(t *testing.T) {
			source, target := t.TempDir(), t.TempDir()
			skill := filepath.Join(source, "nas", "alpha")
			if err := os.MkdirAll(skill, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(skill, "SKILL.md"), []byte("---\nname: alpha\n---\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			discovered, err := ssync.DiscoverSourceSkills(source)
			if err != nil {
				t.Fatal(err)
			}
			cfg := config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: target, Mode: mode}}
			res := ssync.SyncSkillTarget(ssync.SkillTarget{Name: "claude", Target: cfg, Mode: mode}, discovered, ssync.SkillRunOptions{Source: source})
			if res.Err != nil {
				t.Fatal(res.Err)
			}
			if err := os.RemoveAll(skill); err != nil {
				t.Fatal(err)
			}

			cfg.Skills.Mode = modes[1]
			dt := (&Server{}).computeTargetDiff("claude", cfg, nil, "merge", source, nil)
			if len(dt.Items) != 1 || dt.Items[0].Action != "skip" || dt.Items[0].Skill != "(empty source folder)" {
				t.Fatalf("items = %+v, want one row for the empty folder", dt.Items)
			}
		})
	}
}

func TestComputeTargetDiff_UnreadableSourceFolder(t *testing.T) {
	if os.Geteuid() == 0 || runtime.GOOS == "windows" {
		t.Skip("root, and Windows, read directories regardless of mode")
	}
	source, target := t.TempDir(), t.TempDir()
	skill := filepath.Join(source, "alpha")
	if err := os.MkdirAll(skill, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skill, "SKILL.md"), []byte("---\nname: alpha\n---\n"), 0644); err != nil {
		t.Fatal(err)
	}
	discovered, err := ssync.DiscoverSourceSkills(source)
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: target, Mode: "merge"}}
	if res := ssync.SyncSkillTarget(ssync.SkillTarget{Name: "claude", Target: cfg, Mode: "merge"}, discovered, ssync.SkillRunOptions{Source: source}); res.Err != nil {
		t.Fatal(res.Err)
	}
	if err := os.Chmod(source, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(source, 0755) })

	dt := (&Server{}).computeTargetDiff("claude", cfg, nil, "merge", source, nil)
	if len(dt.Items) != 1 || dt.Items[0].Action != "skip" || dt.Items[0].Skill != "(unreadable source folder)" {
		t.Fatalf("items = %+v, want one row for the unreadable folder", dt.Items)
	}
}

func TestWithoutPrunesKeepsOnlyEditsWithLiveSources(t *testing.T) {
	items := []diffItem{
		{Action: "skip", Reason: ssync.EditedRemovalReason},
		{Action: "skip", Reason: ssync.EditedCopyReason},
		{Action: "prune"},
	}
	if got := withoutPrunes(items); len(got) != 1 || got[0].Reason != ssync.EditedCopyReason {
		t.Fatalf("unexpected preview with an unavailable source: %+v", got)
	}
}

func TestComputeTargetDiff_UnreadableManifest(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	for _, dir := range []string{filepath.Join(source, "alpha"), filepath.Join(target, "alpha"), filepath.Join(target, ssync.ManifestFile)} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(source, "alpha", "SKILL.md"), []byte("---\nname: alpha\n---\n"), 0644); err != nil {
		t.Fatal(err)
	}
	discovered, err := ssync.DiscoverSourceSkills(source)
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"copy", "merge"} {
		cfg := config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: target, Mode: mode}}
		dt := (&Server{}).computeTargetDiff("claude", cfg, discovered, mode, source, nil)
		if len(dt.Items) != 1 || dt.Items[0].Skill != "(sync manifest)" || !strings.Contains(dt.Items[0].Reason, "failed to read manifest") {
			t.Errorf("%s: want only the manifest problem, got %+v", mode, dt.Items)
		}
	}
}

func TestComputeTargetDiff_BrokenCopyLink(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	for _, name := range []string{"alpha", "beta"} {
		dir := filepath.Join(src, name)
		if err := os.Mkdir(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("# skill"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	cfg := config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: dst, Mode: "copy"}}
	if _, err := ssync.SyncTargetCopy("claude", cfg, src, false, false); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(src, "alpha"), filepath.Join(t.TempDir(), "removed")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("missing", filepath.Join(src, "beta", "link")); err != nil {
		t.Skip(err)
	}
	skills, err := ssync.DiscoverSourceSkills(src)
	if err != nil {
		t.Fatal(err)
	}
	dt := (&Server{}).computeTargetDiff("claude", cfg, skills, "copy", src, nil)
	if len(dt.Items) != 2 {
		t.Fatalf("want two skips: %+v", dt.Items)
	}
	for _, item := range dt.Items {
		if item.Action != "skip" {
			t.Errorf("unexpected action: %+v", item)
		}
	}
	link := filepath.Join(src, "beta", "link")
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(".", link); err != nil {
		t.Fatal(err)
	}
	dt = (&Server{}).computeTargetDiff("claude", cfg, skills, "copy", src, nil)
	if len(dt.Items) != 1 || dt.Items[0].Action != "skip" {
		t.Fatalf("want only target error for cycle: %+v", dt.Items)
	}
}

func TestComputeTargetDiff_CopyModeBeforeNaming(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no executable bits")
	}
	src, dst := t.TempDir(), t.TempDir()
	dir := filepath.Join(src, "alpha")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: alpha\n---\n"), 0755); err != nil {
		t.Fatal(err)
	}
	cfg := config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: dst, Mode: "copy", TargetNaming: "standard"}}
	if _, err := ssync.SyncTargetCopy("claude", cfg, src, false, false); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(dst, "alpha", "SKILL.md"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg.Skills.TargetNaming = "flat"
	skills, err := ssync.DiscoverSourceSkills(src)
	if err != nil {
		t.Fatal(err)
	}
	dt := (&Server{}).computeTargetDiff("claude", cfg, skills, "copy", src, nil)
	if len(dt.Items) != 1 || dt.Items[0].Reason != ssync.EditedCopyReason {
		t.Fatalf("want local edit: %+v", dt.Items)
	}
}
