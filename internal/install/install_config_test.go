package install

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestGroupConfigSkillsByRepo(t *testing.T) {
	mustParse := func(raw string) *Source {
		s, err := ParseSource(raw)
		if err != nil {
			t.Fatalf("ParseSource(%q): %v", raw, err)
		}
		return s
	}

	t.Run("two skills from same repo are grouped", func(t *testing.T) {
		entries := []configSkillEntry{
			{dto: SkillEntryDTO{Name: "skill-a", Source: "github.com/org/repo/skills/a"}, source: mustParse("github.com/org/repo/skills/a")},
			{dto: SkillEntryDTO{Name: "skill-b", Source: "github.com/org/repo/skills/b"}, source: mustParse("github.com/org/repo/skills/b")},
		}

		groups, singles := groupConfigSkillsByRepo(entries)

		if len(groups) != 1 {
			t.Fatalf("expected 1 group, got %d", len(groups))
		}
		if len(groups[0].skills) != 2 {
			t.Errorf("expected 2 skills in group, got %d", len(groups[0].skills))
		}
		if len(singles) != 0 {
			t.Errorf("expected 0 singles, got %d", len(singles))
		}
	})

	t.Run("single skill from repo stays as single", func(t *testing.T) {
		entries := []configSkillEntry{
			{dto: SkillEntryDTO{Name: "skill-a", Source: "github.com/org/repo/skills/a"}, source: mustParse("github.com/org/repo/skills/a")},
		}

		groups, singles := groupConfigSkillsByRepo(entries)

		if len(groups) != 0 {
			t.Errorf("expected 0 groups, got %d", len(groups))
		}
		if len(singles) != 1 {
			t.Errorf("expected 1 single, got %d", len(singles))
		}
	})

	t.Run("root-level repo (no subdir) stays as single", func(t *testing.T) {
		entries := []configSkillEntry{
			{dto: SkillEntryDTO{Name: "repo-a", Source: "github.com/org/repo-a"}, source: mustParse("github.com/org/repo-a")},
			{dto: SkillEntryDTO{Name: "repo-b", Source: "github.com/org/repo-b"}, source: mustParse("github.com/org/repo-b")},
		}

		groups, singles := groupConfigSkillsByRepo(entries)

		if len(groups) != 0 {
			t.Errorf("expected 0 groups, got %d", len(groups))
		}
		if len(singles) != 2 {
			t.Errorf("expected 2 singles, got %d", len(singles))
		}
	})

	t.Run("local path stays as single", func(t *testing.T) {
		src := &Source{Type: SourceTypeLocalPath, Path: "/tmp/skill", Name: "skill"}
		entries := []configSkillEntry{
			{dto: SkillEntryDTO{Name: "skill", Source: "/tmp/skill"}, source: src},
		}

		groups, singles := groupConfigSkillsByRepo(entries)

		if len(groups) != 0 {
			t.Errorf("expected 0 groups, got %d", len(groups))
		}
		if len(singles) != 1 {
			t.Errorf("expected 1 single, got %d", len(singles))
		}
	})

	t.Run("mixed repos group correctly", func(t *testing.T) {
		entries := []configSkillEntry{
			// Repo A: 3 skills → should group
			{dto: SkillEntryDTO{Name: "a1", Source: "github.com/org/repoA/skills/a1"}, source: mustParse("github.com/org/repoA/skills/a1")},
			{dto: SkillEntryDTO{Name: "a2", Source: "github.com/org/repoA/skills/a2"}, source: mustParse("github.com/org/repoA/skills/a2")},
			{dto: SkillEntryDTO{Name: "a3", Source: "github.com/org/repoA/skills/a3"}, source: mustParse("github.com/org/repoA/skills/a3")},
			// Repo B: 1 skill → single
			{dto: SkillEntryDTO{Name: "b1", Source: "github.com/org/repoB/skills/b1"}, source: mustParse("github.com/org/repoB/skills/b1")},
			// Root-level → single
			{dto: SkillEntryDTO{Name: "root", Source: "github.com/org/root-skill"}, source: mustParse("github.com/org/root-skill")},
		}

		groups, singles := groupConfigSkillsByRepo(entries)

		if len(groups) != 1 {
			t.Fatalf("expected 1 group, got %d", len(groups))
		}
		if len(groups[0].skills) != 3 {
			t.Errorf("expected 3 skills in group, got %d", len(groups[0].skills))
		}
		if len(singles) != 2 {
			t.Errorf("expected 2 singles, got %d", len(singles))
		}
	})

	t.Run("web URLs with a recorded branch share one clone", func(t *testing.T) {
		recorded := func(raw string) *Source {
			s := mustParse(raw)
			s.ApplyRecordedBranch("main")
			return s
		}
		entries := []configSkillEntry{
			{dto: SkillEntryDTO{Name: "a"}, source: recorded("github.com/org/repo/tree/main/skills/a")},
			{dto: SkillEntryDTO{Name: "b"}, source: recorded("github.com/org/repo/tree/main/skills/b")},
		}

		groups, singles := groupConfigSkillsByRepo(entries)

		if len(groups) != 1 || len(singles) != 0 {
			t.Errorf("got %d groups and %d singles, want 1 group and 0 singles", len(groups), len(singles))
		}
	})

	t.Run("empty input returns empty results", func(t *testing.T) {
		groups, singles := groupConfigSkillsByRepo(nil)

		if len(groups) != 0 {
			t.Errorf("expected 0 groups, got %d", len(groups))
		}
		if len(singles) != 0 {
			t.Errorf("expected 0 singles, got %d", len(singles))
		}
	})
}

func TestRepoSourceForConfigGroup(t *testing.T) {
	src, err := ParseSource("github.com/anthropics/skills/skills/pdf")
	if err != nil {
		t.Fatalf("ParseSource: %v", err)
	}

	repoSrc := repoSourceForConfigGroup(src)

	if repoSrc.Subdir != "" {
		t.Errorf("expected empty Subdir, got %q", repoSrc.Subdir)
	}
	if repoSrc.CloneURL != "https://github.com/anthropics/skills.git" {
		t.Errorf("unexpected CloneURL: %s", repoSrc.CloneURL)
	}
	if repoSrc.Name != "skills" {
		t.Errorf("expected Name 'skills', got %q", repoSrc.Name)
	}
}

func TestMatchDiscoveredSkillBySubdir(t *testing.T) {
	discovery := &DiscoveryResult{
		Skills: []SkillInfo{
			{Name: "pdf", Path: "skills/pdf"},
			{Name: "commit", Path: "skills/commit"},
			{Name: "review", Path: "tools/review"},
		},
	}

	t.Run("exact match", func(t *testing.T) {
		skill, found := matchDiscoveredSkillBySubdir(discovery, "skills/pdf")
		if !found {
			t.Fatal("expected to find skill")
		}
		if skill.Name != "pdf" {
			t.Errorf("expected 'pdf', got %q", skill.Name)
		}
	})

	t.Run("no match", func(t *testing.T) {
		_, found := matchDiscoveredSkillBySubdir(discovery, "skills/nonexistent")
		if found {
			t.Error("expected no match")
		}
	})
}

func TestMetadataSkillEntries_SkipsBundleSkills(t *testing.T) {
	store := NewMetadataStore()
	store.Set("plain", &MetadataEntry{Source: "org/repo/plain"})
	store.Set("owned", &MetadataEntry{Source: "org/repo/owned", Bundle: "demo"})

	got := MetadataSkillEntries(store)

	if len(got) != 1 || got[0].Name != "plain" {
		t.Fatalf("MetadataSkillEntries = %+v, want only plain", got)
	}
}

// configGroupRemote builds a bare remote holding files (repo-relative path
// to content) and links (repo-relative path to link target).
func configGroupRemote(t *testing.T, files, links map[string]string) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	if !gitSupportsSparseCheckout() {
		t.Skip("git does not support sparse-checkout")
	}
	tmp := t.TempDir()
	work := filepath.Join(tmp, "work")
	remote := filepath.Join(tmp, "remote.git")
	for rel, content := range files {
		path := filepath.Join(work, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	for rel, target := range links {
		path := filepath.Join(work, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, path); err != nil {
			t.Skipf("symlinks not available: %v", err)
		}
	}
	mustRunGit(t, "", "init", work)
	mustRunGit(t, work, "config", "user.email", "test@test.com")
	mustRunGit(t, work, "config", "user.name", "Test")
	mustRunGit(t, work, "add", ".")
	mustRunGit(t, work, "commit", "-m", "init")
	mustRunGit(t, "", "clone", "--bare", work, remote)
	return remote
}

func configGroup(remote string, skills ...[2]string) configSkillGroup {
	group := configSkillGroup{cloneURL: "file://" + remote}
	for _, skill := range skills {
		group.skills = append(group.skills, configSkillEntry{
			dto:    SkillEntryDTO{Name: skill[0]},
			source: &Source{Type: SourceTypeGitHTTPS, CloneURL: "file://" + remote, Subdir: skill[1], Name: skill[0]},
		})
	}
	return group
}

// Two missing skills of one repository must be restored from one sparse
// clone of their folders, not a whole-repository clone (#1386), and the
// source must carry the full commit so the project lock can pin them.
func TestDiscoverConfigGroup_SparseClone(t *testing.T) {
	remote := configGroupRemote(t, map[string]string{
		"skills/a/SKILL.md": "---\nname: a\n---\n# A\n",
		"skills/b/SKILL.md": "---\nname: b\n---\n# B\n",
		"unrelated/big.md":  "not fetched",
	}, nil)
	discovery, err := discoverConfigGroup(configGroup(remote, [2]string{"a", "skills/a"}, [2]string{"b", "skills/b"}), nil)
	if err != nil {
		t.Fatalf("discoverConfigGroup() error = %v", err)
	}
	defer CleanupDiscovery(discovery)
	for _, subdir := range []string{"skills/a", "skills/b"} {
		if _, found := matchDiscoveredSkillBySubdir(discovery, subdir); !found {
			t.Errorf("skill %s not discovered in %+v", subdir, discovery.Skills)
		}
	}
	if _, err := os.Stat(filepath.Join(discovery.RepoPath, "repo", "unrelated", "big.md")); err == nil {
		t.Fatal("unrelated folder was fetched; group clone is not sparse")
	}
	if len(discovery.Source.Commit) != 40 {
		t.Fatalf("discovery.Source.Commit = %q, want the full 40-character SHA for the project lock", discovery.Source.Commit)
	}
}

// A skill linking outside the group's folders falls back to the whole-repo
// clone, so the link target is present as for a single skill (#1044).
func TestDiscoverConfigGroup_LinkOutsideGroupFallsBack(t *testing.T) {
	remote := configGroupRemote(t, map[string]string{
		"skills/a/SKILL.md": "---\nname: a\n---\n# A\n",
		"skills/b/SKILL.md": "---\nname: b\n---\n# B\n",
		"other/README.md":   "linked",
	}, map[string]string{
		"skills/a/ref.md": "../../other/README.md",
	})
	discovery, err := discoverConfigGroup(configGroup(remote, [2]string{"a", "skills/a"}, [2]string{"b", "skills/b"}), nil)
	if err != nil {
		t.Fatalf("discoverConfigGroup() error = %v", err)
	}
	defer CleanupDiscovery(discovery)
	if _, err := os.Stat(filepath.Join(discovery.RepoPath, "repo", "other", "README.md")); err != nil {
		t.Fatalf("fallback clone does not hold the link target: %v", err)
	}
}

// A directory link whose target another group member only partly fetches
// must also fall back: shared/ exists through shared/b, but copying
// skills/a would drop shared/templates.
func TestDiscoverConfigGroup_PartialDirectoryLinkFallsBack(t *testing.T) {
	remote := configGroupRemote(t, map[string]string{
		"skills/a/SKILL.md":     "---\nname: a\n---\n# A\n",
		"shared/b/SKILL.md":     "---\nname: b\n---\n# B\n",
		"shared/templates/t.md": "template",
	}, map[string]string{
		"skills/a/assets": "../../shared",
	})
	discovery, err := discoverConfigGroup(configGroup(remote, [2]string{"a", "skills/a"}, [2]string{"b", "shared/b"}), nil)
	if err != nil {
		t.Fatalf("discoverConfigGroup() error = %v", err)
	}
	defer CleanupDiscovery(discovery)
	if _, err := os.Stat(filepath.Join(discovery.RepoPath, "repo", "shared", "templates", "t.md")); err != nil {
		t.Fatalf("fallback clone does not hold the full link target: %v", err)
	}
}

func TestInstallFromConfig_RefusesOccupiedGroups(t *testing.T) {
	root := t.TempDir()
	guide := createLocalSkillSource(t, root, "guide")
	store := NewMetadataStore()
	for name, source := range map[string]string{
		"single":   "./vendor/single",
		"a":        "github.com/org/repo/skills/a",
		"b":        "github.com/org/repo/skills/b",
		"_tracked": "github.com/org/tracked",
	} {
		store.Set("guide/sub/"+name, &MetadataEntry{Source: source, Group: "guide/sub", Tracked: name == "_tracked"})
	}
	if err := store.Save(root); err != nil {
		t.Fatal(err)
	}
	for _, dry := range []bool{true, false} {
		result, err := InstallFromConfig(metadataInstallContext{root}, InstallOptions{Quiet: true, DryRun: dry})
		if err != nil || len(result.Failures) != 4 {
			t.Fatalf("dry=%v: got %+v, %v", dry, result, err)
		}
		for _, failure := range result.Failures {
			if !strings.Contains(failure.Err.Error(), "dest_is_skill") {
				t.Errorf("%s: %v", failure.Name, failure.Err)
			}
		}
		if _, err := os.Stat(filepath.Join(guide, "sub")); !os.IsNotExist(err) {
			t.Fatalf("unexpected group directory, stat error: %v", err)
		}
	}
}

func TestInstallFromConfig_DeclaredGroups(t *testing.T) {
	root, vendor := t.TempDir(), t.TempDir()
	store := NewMetadataStore()
	store.Set("guide", &MetadataEntry{Source: createLocalSkillSource(t, vendor, "guide")})
	store.Set("guide/tutor", &MetadataEntry{Source: createLocalSkillSource(t, vendor, "tutor"), Group: "guide"})
	store.Set("my.tools/demo", &MetadataEntry{Source: createLocalSkillSource(t, vendor, "demo"), Group: "my.tools"})
	if err := store.Save(root); err != nil {
		t.Fatal(err)
	}
	result, err := InstallFromConfig(metadataInstallContext{root}, InstallOptions{Quiet: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Failures) != 1 || !strings.Contains(result.Failures[0].Err.Error(), "dest_is_skill") {
		t.Errorf("unexpected failures: %+v", result.Failures)
	}
	for _, name := range []string{"guide", "my.tools/demo"} {
		if _, err := os.Stat(filepath.Join(root, name, "SKILL.md")); err != nil {
			t.Error(err)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "guide", "tutor")); !os.IsNotExist(err) {
		t.Errorf("unexpected nested skill, stat error: %v", err)
	}
}

func TestCheckGroup_DeclaredPath(t *testing.T) {
	groups := []string{"missing/../guide", " team/guide"}
	// Windows strips trailing spaces from the final component when creating the fixture.
	if runtime.GOOS != "windows" {
		groups = append(groups, "guide ")
	}
	for _, group := range groups {
		root := t.TempDir()
		createLocalSkillSource(t, root, group)
		if err := CheckGroup(root, group, nil); err == nil || !strings.Contains(err.Error(), "dest_is_skill") {
			t.Errorf("group %q: %v", group, err)
		}
	}
}

func TestInstallFromConfig_RechecksTrackedGroup(t *testing.T) {
	root := t.TempDir()
	repo := createLocalSkillSource(t, t.TempDir(), "guide")
	runGit(t, repo, "init")
	runGit(t, repo, "add", ".")
	runGit(t, repo, "commit", "-m", "guide")
	store := NewMetadataStore()
	store.Set("_guide", &MetadataEntry{Source: repo, Tracked: true})
	store.Set("_guide/_tutor", &MetadataEntry{Source: repo, Group: "_guide", Tracked: true})
	if err := store.Save(root); err != nil {
		t.Fatal(err)
	}
	result, err := InstallFromConfig(metadataInstallContext{root}, InstallOptions{Quiet: true})
	if err != nil || len(result.Failures) != 1 || !strings.Contains(result.Failures[0].Err.Error(), "dest_inside_tracked_repo") {
		t.Fatalf("result %+v, err %v", result, err)
	}
	if _, err := os.Stat(filepath.Join(root, "_guide", "_tutor")); !os.IsNotExist(err) {
		t.Fatalf("nested checkout: %v", err)
	}
}
