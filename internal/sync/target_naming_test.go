package sync

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/utils"
)

func TestPrefixedTargetName(t *testing.T) {
	tests := []struct {
		repo string // RepoRelPath; empty means outside a tracked repo
		name string
		want string
	}{
		{"_emil-design", "prototype", "emil-design-prototype"},
		{"_mattpocock-skills", "prototype", "mattpocock-skills-prototype"},
		{"_bmad", "bmad-ux", "bmad-ux"},
		{"_bmad", "bmad", "bmad"},
		{"", "my-skill", "my-skill"},
		{"org/_My_Team..v2", "dev", "my-team-v2-dev"},
		{"_--", "dev", "dev"},
		{"_技能", "dev", "技能-dev"},
		{"_Café", "dev", "café-dev"},
	}
	for _, tt := range tests {
		skill := DiscoveredSkill{IsInRepo: tt.repo != "", RepoRelPath: tt.repo}
		if got := PrefixedTargetName(skill, tt.name); got != tt.want {
			t.Errorf("PrefixedTargetName(%q, %q) = %q, want %q", tt.repo, tt.name, got, tt.want)
		}
	}
}

func TestResolveTargetSkillsForTarget_BOMFrontmatter(t *testing.T) {
	dir := t.TempDir()
	skill := createTempSkill(t, dir, "notepad-skill", "notepad-skill")
	content := "\ufeff---\nname: notepad-skill\n---\n# notepad-skill"
	if err := os.WriteFile(filepath.Join(skill.SourcePath, "SKILL.md"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	for _, naming := range []string{"standard", "prefixed"} {
		resolution, err := ResolveTargetSkillsForTarget("claude", config.ResourceTargetConfig{TargetNaming: naming}, []DiscoveredSkill{skill})
		if err != nil {
			t.Fatalf("%s: %v", naming, err)
		}
		if len(resolution.Skills) != 1 || resolution.Skills[0].TargetName != "notepad-skill" {
			t.Errorf("%s: skills = %+v, want notepad-skill kept", naming, resolution.Skills)
		}
	}
}

func TestResolveTargetSkillsForTarget_StandardNamingTrackedRoot(t *testing.T) {
	dir := t.TempDir()
	createTempSkill(t, dir, "_rodboev-pr", "pr")
	createTempSkill(t, dir, "_team/skills/odd", "not-odd")
	createTempSkill(t, dir, "_invalid", "bad_name")
	for _, repo := range []string{"_rodboev-pr", "_team", "_invalid"} {
		mustMkdir(t, filepath.Join(dir, repo, ".git"))
	}
	createTempSkill(t, dir, "_draft", "review")
	skills, err := DiscoverSourceSkills(dir)
	if err != nil {
		t.Fatal(err)
	}

	resolution, err := ResolveTargetSkillsForTarget("claude", config.ResourceTargetConfig{TargetNaming: "standard"}, skills)
	if err != nil {
		t.Fatal(err)
	}
	if len(resolution.Skills) != 1 || resolution.Skills[0].TargetName != "pr" || resolution.Skills[0].Naming != "standard" {
		t.Fatalf("skills = %+v, want only pr under standard naming", resolution.Skills)
	}
	if len(resolution.Warnings) != 3 || !strings.Contains(strings.Join(resolution.Warnings, "\n"), `SKILL.md name "review" does not match directory name "_draft"`) {
		t.Fatalf("warnings = %v, want nested and untracked mismatches and invalid name", resolution.Warnings)
	}
}

func TestResolveTargetSkillsForTarget_PrefixedNaming(t *testing.T) {
	dir := t.TempDir()
	inRepo := func(s DiscoveredSkill, repo string) DiscoveredSkill {
		s.IsInRepo, s.RepoRelPath = true, repo
		return s
	}
	longRepo, longName := strings.Repeat("a", 40), strings.Repeat("b", 30)
	skills := []DiscoveredSkill{
		inRepo(createTempSkill(t, dir, "_emil-design/skills/prototype", "prototype"), "_emil-design"),
		inRepo(createTempSkill(t, dir, "_mattpocock-skills/skills/engineering/prototype", "prototype"), "_mattpocock-skills"),
		inRepo(createTempSkill(t, dir, "_bmad/skills/bmad-ux", "bmad-ux"), "_bmad"),
		createTempSkill(t, dir, "my-skill", "my-skill"),
		inRepo(createTempSkill(t, dir, "_"+longRepo+"/"+longName, longName), "_"+longRepo),
		inRepo(createTempSkill(t, dir, "_emil-design/skills/odd", "not-odd"), "_emil-design"),
		inRepo(createTempSkill(t, dir, "_ooux", "ooux"), "_ooux"),
	}

	resolution, err := ResolveTargetSkillsForTarget("claude", config.ResourceTargetConfig{TargetNaming: "prefixed"}, skills)
	if err != nil {
		t.Fatalf("ResolveTargetSkillsForTarget() error = %v", err)
	}

	var got []string
	for _, s := range resolution.Skills {
		got = append(got, s.TargetName)
	}
	// name: need not match the folder: the copy's name: is rewritten anyway.
	want := []string{"emil-design-prototype", "mattpocock-skills-prototype", "bmad-ux", "my-skill", "emil-design-not-odd", "ooux"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("TargetNames = %v, want %v", got, want)
	}
	if len(resolution.Warnings) != 1 {
		t.Fatalf("Warnings = %v, want only the over-long name", resolution.Warnings)
	}
	if !strings.Contains(resolution.Warnings[0], "longer than 64") {
		t.Errorf("over-long warning = %q", resolution.Warnings[0])
	}
}

func TestPrintResolutionSummary_ListsSkillsNamedApartFromFolder(t *testing.T) {
	dir := t.TempDir()
	var skills []DiscoveredSkill
	for i := range 7 {
		skills = append(skills, createTempSkill(t, dir, fmt.Sprintf("dir-%d", i), fmt.Sprintf("name-%d", i)))
	}
	summary := func(naming string) string {
		var out bytes.Buffer
		prev := DiagOutput
		DiagOutput = &out
		defer func() { DiagOutput = prev }()
		resolution, err := ResolveTargetSkillsForTarget("claude", config.ResourceTargetConfig{TargetNaming: naming}, skills)
		if err != nil {
			t.Fatal(err)
		}
		printResolutionSummary(resolution)
		return out.String()
	}

	t.Run("prefixed lists the first few", func(t *testing.T) {
		want := "  7 skill(s) use their SKILL.md name instead of their folder name:\n" +
			"    dir-0 → name-0\n    dir-1 → name-1\n    dir-2 → name-2\n    dir-3 → name-3\n    dir-4 → name-4\n" +
			"    ... and 2 more\n"
		if got := summary("prefixed"); got != want {
			t.Fatalf("summary =\n%s\nwant\n%s", got, want)
		}
	})
	t.Run("standard skips them instead", func(t *testing.T) {
		if got := summary("standard"); strings.Contains(got, "instead of their folder name") {
			t.Fatalf("standard listed skills it skips:\n%s", got)
		}
	})
}

func TestResolveTargetSkillsForTarget_PrefixedNamingKeepsRemainingCollisionsUnderFlatNames(t *testing.T) {
	dir := t.TempDir()
	repoSkill := createTempSkill(t, dir, "_a/b-c", "b-c")
	repoSkill.IsInRepo, repoSkill.RepoRelPath, repoSkill.FlatName = true, "_a", "_a__b-c"
	skills := []DiscoveredSkill{repoSkill, createTempSkill(t, dir, "a-b-c", "a-b-c")}

	resolution, err := ResolveTargetSkillsForTarget("claude", config.ResourceTargetConfig{TargetNaming: "prefixed"}, skills)
	if err != nil {
		t.Fatalf("ResolveTargetSkillsForTarget() error = %v", err)
	}
	if len(resolution.Collisions) != 1 || resolution.Collisions[0].Name != "a-b-c" {
		t.Fatalf("Collisions = %v, want one under a-b-c", resolution.Collisions)
	}
	got := map[string]string{}
	for _, s := range resolution.Skills {
		got[s.TargetName] = s.Naming
	}
	// The top-level a-b-c keeps its name; the tracked skill moves to its flat name.
	if len(got) != 2 || got["a-b-c"] != "prefixed" || got["_a__b-c"] != "flat" {
		t.Fatalf("skills = %v; want a-b-c under prefixed and _a__b-c under flat", got)
	}
}

func TestCopySkillToTarget_RemovesCopyWhenNameRewriteFails(t *testing.T) {
	src := t.TempDir() // no SKILL.md, so the name rewrite cannot read it
	if err := os.WriteFile(filepath.Join(src, "notes.md"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(t.TempDir(), "repo-skill")

	if err := copySkillToTarget(src, dst, "repo-skill", nil); err == nil {
		t.Fatal("expected the rewrite error")
	}
	// A copy left behind without a manifest entry would look user-owned and
	// never be refreshed again.
	if _, err := os.Lstat(dst); !os.IsNotExist(err) {
		t.Fatalf("copy left behind: %v", err)
	}
}

// Regression for #1970: one failed copy left half a skill in the target, and the
// copies made before it were missing from the manifest, so every later sync took
// both for the user's own and stopped updating them.
func TestSyncTargetCopy_FailedCopyIsRepairedByTheNextSync(t *testing.T) {
	source, tgt := t.TempDir(), t.TempDir()
	write := func(path, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"aaa", "mmm", "zzz"} {
		write(filepath.Join(source, name, "SKILL.md"), "---\nname: "+name+"\ndescription: d\n---\nold")
	}
	target := config.TargetConfig{Path: tgt, Mode: "copy"}
	sync := func() (*CopyResult, error) {
		return SyncTargetCopy("claude", target, source, false, false)
	}
	if err := os.RemoveAll(filepath.Join(source, "zzz")); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(source, "aaa")); err != nil {
		t.Fatal(err)
	}
	if _, err := sync(); err != nil { // mmm is managed before the failure
		t.Fatal(err)
	}

	for _, name := range []string{"aaa", "mmm", "zzz"} {
		write(filepath.Join(source, name, "SKILL.md"), "---\nname: "+name+"\ndescription: d\n---\nnew")
	}
	// A cycle fails the copy after SKILL.md was written, as a full disk would.
	loop := filepath.Join(source, "zzz", "loop")
	if err := os.Symlink(filepath.Join(source, "zzz"), loop); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}
	if _, err := sync(); err == nil {
		t.Fatal("expected the copy of zzz to fail")
	}
	if err := os.Remove(loop); err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(source, "aaa", "SKILL.md"), "---\nname: aaa\ndescription: d\n---\nnewer")
	result, err := sync()
	if err != nil {
		t.Fatal(err)
	}
	if len(result.KeptLocal) != 0 {
		t.Errorf("skillshare's own copies were taken for local skills: %v", result.KeptLocal)
	}
	for name, want := range map[string]string{"aaa": "newer", "mmm": "new", "zzz": "new"} {
		data, err := os.ReadFile(filepath.Join(tgt, name, "SKILL.md"))
		if err != nil || !strings.HasSuffix(string(data), "\n"+want) {
			t.Errorf("%s = %q, %v; want it to end with %q", name, data, err, want)
		}
	}
	if left, _ := filepath.Glob(filepath.Join(tgt, ".skillshare-copy-*")); len(left) != 0 {
		t.Errorf("staging folders left behind: %v", left)
	}
}

func TestCopySkillToTarget_RewritesReadOnlySkillFile(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("a read-only file is still writable as root")
	}
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "SKILL.md"), []byte("---\nname: skill\n---\n"), 0o444); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(t.TempDir(), "repo-skill")

	if err := copySkillToTarget(src, dst, "repo-skill", nil); err != nil {
		t.Fatalf("copySkillToTarget: %v", err)
	}
	info, err := os.Stat(filepath.Join(dst, "SKILL.md"))
	if err != nil || info.Mode().Perm() != 0o444 {
		t.Fatalf("copied SKILL.md mode = %v, err = %v; want the source's 0444 kept", info, err)
	}
}

func TestKeptLocalWarning_CapsTheNameList(t *testing.T) {
	names := []string{"a", "b", "c", "d", "e", "f", "g"}
	got := keptLocalWarning(names)
	want := "kept local: a, b, c, d, e ... and 2 more (sync --force replaces them)"
	if got != want {
		t.Fatalf("keptLocalWarning = %q, want %q", got, want)
	}
}

// A flat name that still clashes with another skill's name would put two
// skills in one entry, so those skills are skipped as before.
func TestResolveTargetSkillsForTarget_SkipsFlatNamesThatStillClash(t *testing.T) {
	dir := t.TempDir()
	flat := func(s DiscoveredSkill) DiscoveredSkill {
		s.FlatName = utils.PathToFlatName(s.RelPath)
		return s
	}
	t.Run("prefixed", func(t *testing.T) {
		// bar's name: is foo; it shares foo with x/foo, and its flat name bar is y/bar's name.
		skills := []DiscoveredSkill{
			flat(createTempSkill(t, dir, "p/bar", "foo")),
			flat(createTempSkill(t, dir, "p/x/foo", "foo")),
			flat(createTempSkill(t, dir, "p/y/bar", "bar")),
		}
		skills[0].FlatName = "bar" // a top-level skill's flat name is its folder
		resolution, err := ResolveTargetSkillsForTarget("claude", config.ResourceTargetConfig{TargetNaming: "prefixed"}, skills)
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]string{}
		for _, s := range resolution.Skills {
			got[s.Skill.RelPath] = s.TargetName
		}
		if len(got) != 2 || got["p/x/foo"] != "p__x__foo" || got["p/y/bar"] != "bar" || resolution.SkippedCount != 1 {
			t.Fatalf("skills = %v, skipped = %d; want p/x/foo as p__x__foo, p/y/bar as bar, one skipped", got, resolution.SkippedCount)
		}
		if resolution.SharedNameSkippedCount != 1 || resolution.NamingSkippedCount != 0 || !strings.Contains(strings.Join(resolution.Warnings, "\n"), "p/bar") {
			t.Fatalf("warnings = %v, naming = %d, shared = %d; want one shared-name warning for p/bar", resolution.Warnings, resolution.NamingSkippedCount, resolution.SharedNameSkippedCount)
		}
	})
	t.Run("standard", func(t *testing.T) {
		skills := []DiscoveredSkill{
			flat(createTempSkill(t, dir, "s/a__b/dev", "dev")),
			flat(createTempSkill(t, dir, "s/a/b/dev", "dev")),
		}
		resolution, err := ResolveTargetSkillsForTarget("claude", config.ResourceTargetConfig{TargetNaming: "standard"}, skills)
		if err != nil {
			t.Fatal(err)
		}
		if len(resolution.Skills) != 0 || resolution.SkippedCount != 2 || resolution.SharedNameSkippedCount != 2 || resolution.NamingSkippedCount != 0 {
			t.Fatalf("skills = %v, skipped = %d, warnings = %v; want both skipped with a warning each", resolution.Skills, resolution.SkippedCount, resolution.Warnings)
		}
	})
}

// Only the untracked top-level skill already has its flat name.
func TestResolveTargetSkillsForTarget_TopLevelSkillKeepsItsNameInACollision(t *testing.T) {
	dir := t.TempDir()
	top := createTempSkill(t, dir, "dev", "dev")
	nested := createTempSkill(t, dir, "frontend/dev", "dev")
	nested.FlatName = "frontend__dev"
	root := createTempSkill(t, dir, "_team", "dev")
	mustMkdir(t, filepath.Join(root.SourcePath, ".git"))
	root.IsInRepo, root.RepoRelPath = true, "_team"

	resolution, err := ResolveTargetSkillsForTarget("claude", config.ResourceTargetConfig{TargetNaming: "standard"}, []DiscoveredSkill{top, nested, root})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, s := range resolution.Skills {
		got[s.TargetName] = s.Naming
	}
	if len(got) != 3 || got["_team"] != "flat" || got["dev"] != "standard" || got["frontend__dev"] != "flat" {
		t.Fatalf("skills = %v; want dev under standard and _team and frontend__dev under flat", got)
	}
}

// When a collision appears, both skills can claim the copy under the shared
// name. Sync renames it for the first, so diff must report the same.
func TestLegacyNames_FirstSkillClaimsASharedLegacyCopy(t *testing.T) {
	src, target := t.TempDir(), t.TempDir()
	a := createTempSkill(t, src, "a/dev", "dev")
	b := createTempSkill(t, src, "b/dev", "dev")
	a.FlatName, b.FlatName = "a__dev", "b__dev"
	if err := os.MkdirAll(filepath.Join(target, "dev"), 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := &Manifest{Managed: map[string]string{"dev": "sum"}, Naming: map[string]string{"dev": "standard"}}

	resolution, err := ResolveTargetSkillsForTarget("claude", config.ResourceTargetConfig{TargetNaming: "standard"}, []DiscoveredSkill{a, b})
	if err != nil {
		t.Fatal(err)
	}
	if err := WriteManifest(target, manifest); err != nil {
		t.Fatal(err)
	}
	if got := resolution.SyncedSkillCount("copy", target, nil); got != 1 {
		t.Fatalf("shared legacy copy counted %d times, want once", got)
	}
	legacy := resolution.LegacyNames("copy", target, manifest)
	if got := legacy["dev"].Skill.RelPath; got != "a/dev" {
		t.Fatalf("dev is claimed by %q, want a/dev", got)
	}
}

// A dry run leaves the shared copy where it is, so the second skill must not
// also claim it.
func TestSelectActiveTargetNameForSync_DryRunRenamesASharedCopyOnce(t *testing.T) {
	src, target := t.TempDir(), t.TempDir()
	a := createTempSkill(t, src, "a/dev", "dev")
	b := createTempSkill(t, src, "b/dev", "dev")
	a.FlatName, b.FlatName = "a__dev", "b__dev"
	if err := os.MkdirAll(filepath.Join(target, "dev"), 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := &Manifest{Managed: map[string]string{"dev": "sum"}, Naming: map[string]string{"dev": "standard"}}

	resolution, err := ResolveTargetSkillsForTarget("claude", config.ResourceTargetConfig{TargetNaming: "standard"}, []DiscoveredSkill{a, b})
	if err != nil {
		t.Fatal(err)
	}
	taken := resolution.ValidTargetNames()
	var got []string
	for _, s := range resolution.Skills {
		_, path, err := selectActiveTargetNameForSync("copy", target, s, taken, manifest, nil, true)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, filepath.Base(path))
	}
	if strings.Join(got, ",") != "dev,b__dev" {
		t.Fatalf("inspected entries = %v, want dev for a/dev (renamed later) and b__dev", got)
	}
}

func TestSelectActiveTargetNameForSync_DryRunRenamesAMergeLink(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	skill := createTempSkill(t, source, "frontend/dev", "dev")
	skill.FlatName = "frontend__dev"
	old := filepath.Join(target, "frontend__dev")
	if err := os.Symlink(skill.SourcePath, old); err != nil {
		t.Fatal(err)
	}
	manifest := &Manifest{Managed: map[string]string{"frontend__dev": manifestSymlink}}

	name, path, err := selectActiveTargetNameForSync("merge", target, ResolvedTargetSkill{Skill: skill, TargetName: "dev"}, map[string]bool{"dev": true}, manifest, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	if name != "dev" || path != old {
		t.Fatalf("name %q, inspected %q; want dev, inspected at its old link %q", name, path, old)
	}
}

func TestSyncedSkillCount_PrefixedToFlat(t *testing.T) {
	target := t.TempDir()
	skill := createTempSkill(t, t.TempDir(), "red/notes", "notes")
	skill.FlatName = "red__notes"
	if err := os.Mkdir(filepath.Join(target, "notes"), 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := &Manifest{Managed: map[string]string{"notes": "sum"}, Naming: map[string]string{"notes": "prefixed"}}
	if err := WriteManifest(target, manifest); err != nil {
		t.Fatal(err)
	}
	resolution, err := ResolveTargetSkillsForTarget("claude", config.ResourceTargetConfig{TargetNaming: "flat"}, []DiscoveredSkill{skill})
	if err != nil {
		t.Fatal(err)
	}
	if got := resolution.SyncedSkillCount("copy", target, nil); got != 1 {
		t.Fatalf("synced count = %d, want 1", got)
	}
}

func TestSyncedSkillCount_IgnoresLeftoverEntries(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	notes := createTempSkill(t, source, "notes", "notes")
	diary := createTempSkill(t, source, "diary", "diary")
	if err := os.Symlink(notes.SourcePath, filepath.Join(target, "notes")); err != nil {
		t.Fatal(err)
	}
	if err := WriteManifest(target, &Manifest{Managed: map[string]string{"notes": manifestSymlink}}); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"merge", "copy"} {
		resolution, err := ResolveTargetSkillsForTarget("claude", config.ResourceTargetConfig{Include: []string{"diary"}}, []DiscoveredSkill{notes, diary})
		if err != nil {
			t.Fatal(err)
		}
		if got := resolution.SyncedSkillCount(mode, target, nil); got != 0 {
			t.Errorf("%s: a leftover entry counted as the missing skill: %d", mode, got)
		}
	}
}

// Standard naming keeps the entry name when a skill moves, so its copy is still
// recorded under the old path.
func TestSyncedSkillCount_MovedSkillCopy(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	moved := createTempSkill(t, source, "red/dev", "dev")
	if err := os.Mkdir(filepath.Join(target, "dev"), 0o755); err != nil {
		t.Fatal(err)
	}
	checksum, err := DirChecksumWithIgnore(moved.SourcePath, nil)
	if err != nil {
		t.Fatal(err)
	}
	resolution, err := ResolveTargetSkillsForTarget("claude", config.ResourceTargetConfig{TargetNaming: "standard"}, []DiscoveredSkill{moved})
	if err != nil {
		t.Fatal(err)
	}
	for recorded, want := range map[string]int{checksum: 1, "another skill": 0} {
		manifest := &Manifest{Managed: map[string]string{"dev": recorded}, Naming: map[string]string{"dev": "standard"}, Origins: map[string]string{"dev": "dev"}}
		if err := WriteManifest(target, manifest); err != nil {
			t.Fatal(err)
		}
		if got := resolution.SyncedSkillCount("copy", target, nil); got != want {
			t.Errorf("checksum %q: synced count = %d, want %d", recorded, got, want)
		}
	}
}

func TestLegacyNames_TrackedRootStandardToFlat(t *testing.T) {
	for _, tc := range []struct {
		mode  string
		local bool
	}{
		{"merge", false}, {"merge", true},
		{"copy", false}, {"copy", true},
	} {
		mode, local := tc.mode, tc.local
		t.Run(fmt.Sprintf("%s/local=%t", mode, local), func(t *testing.T) {
			source, target := t.TempDir(), t.TempDir()
			root := createTempSkill(t, source, "_rodboev-pr", "pr")
			mustMkdir(t, filepath.Join(root.SourcePath, ".git"))
			if local {
				createTempSkill(t, target, "pr", "local")
			}
			for _, naming := range []string{"flat", "standard", "flat"} {
				cfg := config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: target, Mode: mode, TargetNaming: naming}}
				var pruned *PruneResult
				var err error
				if mode == "merge" {
					if _, err := SyncTargetMerge("claude", cfg, source, false, false, ""); err != nil {
						t.Fatal(err)
					}
					pruned, err = PruneOrphanLinks(target, source, nil, nil, "claude", naming, false, false)
				} else {
					if _, err := SyncTargetCopy("claude", cfg, source, false, false); err != nil {
						t.Fatal(err)
					}
					pruned, err = PruneOrphanCopies(target, source, nil, nil, "claude", naming, false)
				}
				if err != nil {
					t.Fatal(err)
				}
				if len(pruned.Removed) != 0 {
					t.Fatalf("%s: pruned %v instead of migrating the entry", naming, pruned.Removed)
				}
				want, absent := root.FlatName, "pr"
				if naming == "standard" && !local {
					want, absent = absent, want
				}
				entry := filepath.Join(target, want)
				if mode == "merge" {
					if !IsSymlinkToSource(entry, root.SourcePath) {
						t.Fatalf("%s: expected %s to link to the tracked root", naming, want)
					}
				} else if name, err := utils.ParseSkillName(entry); err != nil || name != "pr" || utils.IsSymlinkOrJunction(entry) {
					t.Fatalf("%s: expected a copy of pr at %s, got name %q, err = %v", naming, want, name, err)
				}
				if local {
					if name, err := utils.ParseSkillName(filepath.Join(target, "pr")); err != nil || name != "local" {
						t.Fatalf("%s: local skill name = %q, err = %v", naming, name, err)
					}
				} else if _, err := os.Lstat(filepath.Join(target, absent)); !os.IsNotExist(err) {
					t.Fatalf("%s: expected %s to be absent, got %v", naming, absent, err)
				}
			}
		})
	}
}

func TestLegacyNames_SkillFileNameNeedsPrefixedRecord(t *testing.T) {
	target := t.TempDir()
	skill := createTempSkill(t, t.TempDir(), "notes", "diary")
	if err := os.Mkdir(filepath.Join(target, "diary"), 0o755); err != nil {
		t.Fatal(err)
	}
	resolution, err := ResolveTargetSkillsForTarget("claude", config.ResourceTargetConfig{}, []DiscoveredSkill{skill})
	if err != nil {
		t.Fatal(err)
	}
	for recorded, want := range map[string]int{"prefixed": 1, "flat": 0, "": 0} {
		manifest := &Manifest{Managed: map[string]string{"diary": "sum"}, Naming: map[string]string{"diary": recorded, "other": "flat"}}
		if got := len(resolution.LegacyNames("copy", target, manifest)); got != want {
			t.Errorf("recorded naming %q: %d legacy names, want %d", recorded, got, want)
		}
	}
}

func TestSkillFileCandidates_RejectsInvalidName(t *testing.T) {
	skill := createTempSkill(t, t.TempDir(), "notes", "../diary")
	if c := (ResolvedTargetSkill{Skill: skill}).skillFileCandidates(true); len(c) != 0 {
		t.Fatalf("invalid SKILL.md name produced candidates %v", c)
	}
}

func TestFormerUnderscorePrefix(t *testing.T) {
	for _, local := range []bool{false, true} {
		for _, folder := range []string{"foo", "other"} {
			t.Run(fmt.Sprintf("%s/local=%t", folder, local), func(t *testing.T) {
				source, target := t.TempDir(), t.TempDir()
				old := createTempSkill(t, source, "_drafts/"+folder, "foo")
				old.IsInRepo, old.RepoRelPath = true, "_drafts"
				cfg := config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: target, Mode: "copy", TargetNaming: "prefixed"}}
				if _, err := SyncTargetCopyWithSkills("claude", cfg, []DiscoveredSkill{old}, source, false, false, nil); err != nil {
					t.Fatal(err)
				}
				if folder == "other" {
					// Copies through v0.38.10 had no rewritten checksum.
					m, err := ReadManifest(target)
					if err != nil {
						t.Fatal(err)
					}
					m.Rewritten = nil
					if err := WriteManifest(target, m); err != nil {
						t.Fatal(err)
					}
					writeSkillMD(t, old.SourcePath, "---\nname: foo\n---\n# Updated")
				}
				if local {
					createTempSkill(t, target, "foo", "local")
				}
				for _, dry := range []bool{true, false, false} {
					if _, err := SyncTargetCopy("claude", cfg, source, dry, false); err != nil {
						t.Fatal(err)
					}
					pruned, err := PruneOrphanCopies(target, source, nil, nil, "claude", "prefixed", dry)
					if err != nil || len(pruned.Removed) != 0 {
						t.Fatalf("unexpected prune: %+v %v", pruned, err)
					}
					want := "foo"
					if local || dry {
						want = "drafts-foo"
					}
					if name, err := utils.ParseSkillName(filepath.Join(target, want)); err != nil || name != want {
						t.Fatalf("expected %s, got %s, %v", want, name, err)
					}
					if local {
						if name, err := utils.ParseSkillName(filepath.Join(target, "foo")); err != nil || name != "local" {
							t.Fatalf("local skill changed: %s %v", name, err)
						}
					}
				}
			})
		}
	}
}
