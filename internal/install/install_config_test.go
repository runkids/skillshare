package install

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"skillshare/internal/audit"
)

func TestRecordedSkillName(t *testing.T) {
	for _, name := range []string{"next.js", "one.two.three"} {
		if err := recordedSkillName(name, name); err != nil {
			t.Errorf("source basename %q: %v", name, err)
		}
		if err := recordedSkillName(name, "different-source"); err == nil {
			t.Errorf("accepted dotted alias %q", name)
		}
	}
	for _, name := range []string{"", ".", "..", ".hidden", "end.", "a..b", "dir/a.js", `dir\a.js`, "_tracked.js", "agents", strings.Repeat("a", 63) + ".b"} {
		if err := recordedSkillName(name, name); err == nil {
			t.Errorf("accepted invalid source basename %q", name)
		}
	}
	if runtime.GOOS == "windows" {
		for _, name := range []string{"CON.js", "nul.d.ts", "Com1.foo"} {
			if recordedSkillName(name, name) == nil {
				t.Errorf("accepted Windows device name %q", name)
			}
		}
	}
}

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

type declaredInstallContext struct {
	metadataInstallContext
	skills     []SkillEntryDTO
	batches    [][]string
	reconciled int
}

func (c *declaredInstallContext) Reconcile() error {
	c.reconciled++
	return nil
}

func (c *declaredInstallContext) ConfigSkills() []SkillEntryDTO { return c.skills }
func (c *declaredInstallContext) PostInstallSkills(names []string) error {
	c.batches = append(c.batches, slices.Clone(names))
	return nil
}

func localConfigSkill(t *testing.T, name, body string) SkillEntryDTO {
	t.Helper()
	dir := t.TempDir()
	writeDemoSkill(t, dir, body)
	return SkillEntryDTO{Name: name, Source: dir}
}

func auditConfigContext(t *testing.T) *declaredInstallContext {
	t.Helper()
	ctx := &declaredInstallContext{metadataInstallContext: metadataInstallContext{dir: t.TempDir()}}
	ctx.skills = []SkillEntryDTO{localConfigSkill(t, "clean", cleanSkill), localConfigSkill(t, "flagged", flaggedSkill)}
	return ctx
}

func TestInstallFromConfig_FlushesBeforeAuditConfirm(t *testing.T) {
	ctx := auditConfigContext(t)
	checkRecords := func() {
		t.Helper()
		store := LoadMetadataOrNew(ctx.dir)
		if store.Get("clean") == nil {
			t.Error("missing record for clean")
		}
		if store.Get("flagged") != nil {
			t.Error("recorded declined skill")
		}
	}
	asked := false
	result, err := InstallFromConfig(ctx, InstallOptions{Quiet: true, AuditThreshold: audit.SeverityHigh, AuditConfirm: func(*AuditGateResult) (bool, error) {
		asked = true
		checkRecords()
		if len(ctx.batches) != 1 || !slices.Equal(ctx.batches[0], []string{"clean"}) {
			t.Errorf("batches = %v", ctx.batches)
		}
		return false, nil
	}})
	if err != nil || !asked || !slices.Equal(result.FailedSkills, []string{"flagged"}) {
		t.Fatalf("asked=%v result=%+v err=%v", asked, result, err)
	}
	checkRecords()
}

func remoteConfigSkills(t *testing.T, names ...string) []SkillEntryDTO {
	t.Helper()
	files := map[string]string{}
	for _, name := range names {
		files[name+"/SKILL.md"] = "---\nname: " + name + "\n---\n# Skill\n"
	}
	remote := configGroupRemote(t, files, nil)
	var skills []SkillEntryDTO
	for _, name := range names {
		skills = append(skills, SkillEntryDTO{Name: name, Source: "file://" + remote + "//" + name})
	}
	return skills
}

func TestInstallFromConfig_ReportsFailedSave(t *testing.T) {
	ctx := &declaredInstallContext{metadataInstallContext: metadataInstallContext{dir: t.TempDir()}}
	ctx.skills = append([]SkillEntryDTO{localConfigSkill(t, "local", flaggedSkill)}, remoteConfigSkills(t, "remote")...)

	// Records that are unreadable from the start fail each skill before it is
	// copied, so break them once the first skill is under way.
	_, err := InstallFromConfig(ctx, InstallOptions{Quiet: true, AuditThreshold: audit.SeverityHigh, AuditConfirm: func(*AuditGateResult) (bool, error) {
		return true, os.Mkdir(MetadataPath(ctx.dir), 0755)
	}})
	if err == nil || !strings.Contains(err.Error(), "failed to save install metadata") {
		t.Errorf("install error: %v", err)
	}
	if len(ctx.batches) != 1 || !slices.Equal(ctx.batches[0], []string{"local"}) {
		t.Errorf("batches = %v", ctx.batches)
	}
	if _, err := os.Stat(filepath.Join(ctx.dir, "remote")); !os.IsNotExist(err) {
		t.Errorf("installed after the failed save: %v", err)
	}
}

func TestInstallFromConfig_BoundsPendingRecords(t *testing.T) {
	setSaveInterval(t, time.Hour)
	names := make([]string, maxPendingRecords+2)
	var local []SkillEntryDTO
	for i := range names {
		names[i] = fmt.Sprintf("s%02d", i)
		local = append(local, localConfigSkill(t, names[i], cleanSkill))
	}
	for name, skills := range map[string][]SkillEntryDTO{"singles": local, "group": remoteConfigSkills(t, names...)} {
		t.Run(name, func(t *testing.T) {
			ctx := &declaredInstallContext{metadataInstallContext: metadataInstallContext{dir: t.TempDir()}, skills: skills}
			if _, err := InstallFromConfig(ctx, InstallOptions{Quiet: true}); err != nil {
				t.Fatal(err)
			}
			if len(ctx.batches) != 3 || len(ctx.batches[0]) != 1 || len(ctx.batches[1]) != maxPendingRecords || len(ctx.batches[2]) != 1 {
				t.Errorf("batches = %v", ctx.batches)
			}
			if got := len(LoadMetadataOrNew(ctx.dir).Entries); got != len(names) {
				t.Errorf("records = %d, want %d", got, len(names))
			}
		})
	}
}

func TestInstallFromConfig_FlushesBeforeDownload(t *testing.T) {
	setSaveInterval(t, time.Hour)
	for _, tc := range []struct {
		name          string
		first, second []SkillEntryDTO
	}{
		{"single", []SkillEntryDTO{localConfigSkill(t, "local", cleanSkill), localConfigSkill(t, "local2", cleanSkill)}, remoteConfigSkills(t, "remote")},
		{"groups", remoteConfigSkills(t, "a", "b"), remoteConfigSkills(t, "c", "d")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := &declaredInstallContext{metadataInstallContext: metadataInstallContext{dir: t.TempDir()}, skills: append(tc.first, tc.second...)}
			seen := false
			result, err := InstallFromConfig(ctx, InstallOptions{Quiet: true, OnProgress: func(string) {
				store := LoadMetadataOrNew(ctx.dir)
				for _, skill := range tc.first {
					if store.Get(skill.Name) == nil {
						return
					}
				}
				seen = true
			}})
			if err != nil || result.Installed != len(ctx.skills) || !seen {
				t.Fatalf("saw prior records during download=%v result=%+v err=%v", seen, result, err)
			}
		})
	}
}

// notInstalled records the skills of ctx, plus one whose source is gone and a
// member an older version recorded as its own repo, runs an install that answers
// audit questions with answer, and returns the records marked as not installed.
func notInstalled(t *testing.T, ctx *declaredInstallContext, answer func(*AuditGateResult)) []string {
	t.Helper()
	team := filepath.Join(t.TempDir(), "team.git")
	ctx.skills = append(ctx.skills,
		SkillEntryDTO{Name: "gone", Source: filepath.Join(t.TempDir(), "gone")},
		SkillEntryDTO{Name: "_team", Source: "file://" + team, Tracked: true},
		SkillEntryDTO{Name: "member", Group: "_old", Source: "file://" + team, Tracked: true})
	store := NewMetadataStore()
	for _, s := range ctx.skills {
		store.Set(s.FullName(), &MetadataEntry{Source: s.Source, Tracked: s.Tracked, Group: s.Group})
	}
	store.Set("elsewhere", &MetadataEntry{Source: "not in the config"})
	if err := store.Save(ctx.dir); err != nil {
		t.Fatal(err)
	}
	if _, err := InstallFromConfig(ctx, InstallOptions{Quiet: true, AuditThreshold: audit.SeverityHigh, AuditConfirm: func(gate *AuditGateResult) (bool, error) {
		answer(gate)
		return false, nil
	}}); err != nil {
		t.Fatal(err)
	}
	var marked []string
	store = LoadMetadataOrNew(ctx.dir)
	for _, key := range store.List() {
		if store.Get(key).NotInstalled {
			marked = append(marked, key)
		}
	}
	return marked
}

// A skill the user declined is not one the next install should ask about again.
func TestInstallFromConfig_MarksSkillsNotInstalled(t *testing.T) {
	marked := notInstalled(t, auditConfigContext(t), func(*AuditGateResult) {})
	if !slices.Equal(marked, []string{"_team", "gone"}) {
		t.Errorf("not installed = %v, want _team and gone", marked)
	}
}

// Leaving the audit question is not an answer: the skill is asked about again.
func TestInstallFromConfig_UnansweredAuditIsNotInstalled(t *testing.T) {
	marked := notInstalled(t, auditConfigContext(t), func(gate *AuditGateResult) { gate.Unanswered = true })
	if !slices.Contains(marked, "flagged") {
		t.Errorf("not installed = %v, want flagged", marked)
	}
}

func TestInstallFromConfig_DryRunLeavesRecords(t *testing.T) {
	ctx := auditConfigContext(t)
	store := NewMetadataStore()
	store.Set("flagged", &MetadataEntry{Source: ctx.skills[1].Source})
	if err := store.Save(ctx.dir); err != nil {
		t.Fatal(err)
	}
	if _, err := InstallFromConfig(ctx, InstallOptions{Quiet: true, DryRun: true}); err != nil {
		t.Fatal(err)
	}
	if LoadMetadataOrNew(ctx.dir).Get("flagged").NotInstalled {
		t.Error("a dry run marked a skill as not installed")
	}
}

// Declining a skill that failed before lets its record go.
func TestInstallFromConfig_DeclineClearsMark(t *testing.T) {
	ctx := auditConfigContext(t)
	ctx.skills = ctx.skills[1:] // flagged
	store := NewMetadataStore()
	store.Set("flagged", &MetadataEntry{Source: ctx.skills[0].Source, NotInstalled: true})
	if err := store.Save(ctx.dir); err != nil {
		t.Fatal(err)
	}
	if _, err := InstallFromConfig(ctx, InstallOptions{Quiet: true, AuditThreshold: audit.SeverityHigh, AuditConfirm: func(*AuditGateResult) (bool, error) {
		return false, nil
	}}); err != nil {
		t.Fatal(err)
	}
	if ctx.reconciled != 1 || LoadMetadataOrNew(ctx.dir).Get("flagged").NotInstalled {
		t.Errorf("reconciled %d times; want once, without a mark on flagged", ctx.reconciled)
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
