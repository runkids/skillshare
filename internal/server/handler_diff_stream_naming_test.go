package server

import (
	"os"
	"path/filepath"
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
	if err := os.MkdirAll(filepath.Join(source, "_emil-design", ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{filepath.Join(source, "_emil-design", "skills", "prototype"), filepath.Join(target, "prototype")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: prototype\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	manifest := &ssync.Manifest{Managed: map[string]string{"prototype": "x"}, Naming: map[string]string{"prototype": "standard"}}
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
}

func TestComputeTargetDiff_StaleRecordedNamingIsAnUpdate(t *testing.T) {
	// A sync renamed the entry and saved the manifest, then stopped before re-copying it.
	source, target := t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(source, "_emil-design", ".git"), 0755); err != nil {
		t.Fatal(err)
	}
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
	if err := os.MkdirAll(filepath.Join(source, "_emil-design", ".git"), 0755); err != nil {
		t.Fatal(err)
	}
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
