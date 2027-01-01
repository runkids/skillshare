package config

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"

	"skillshare/internal/install"
	"skillshare/internal/testutil"

	"gopkg.in/yaml.v3"
)

func TestReconcileGlobalSkills_KeepsTrackedRecordWithoutClone(t *testing.T) {
	root := t.TempDir()
	sourceDir := filepath.Join(root, "skills")
	t.Setenv("HOME", root)
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))
	sb := &testutil.Sandbox{T: t, Home: root, SourcePath: sourceDir}
	for key, value := range sb.MachineEnv() {
		t.Setenv(key, value)
	}
	sb.CreateSkill("_team/child", map[string]string{"SKILL.md": "# child"})
	remote := testutil.SetupBareRemoteRepo(t, root)
	testutil.SeedRemoteBranch(t, root, remote, "main", map[string]string{"README.md": "# team"})
	testutil.RunGit(t, "", "clone", remote, filepath.Join(sourceDir, "org", "_team"))
	store := install.NewMetadataStore()
	want := map[string]*install.MetadataEntry{
		"_synced":       {Source: remote, Tracked: true},
		"_team":         {Source: remote, Tracked: true, Branch: "other", FileHashes: map[string]string{"SKILL.md": "hash"}},
		"frontend/_web": {Source: "https://example.com/web.git", Tracked: true, Group: "frontend"},
		"_api":          {Source: "https://example.com/api.git", Tracked: true, Group: "backend"},
	}
	for key, entry := range want {
		copy := *entry
		if entry.FileHashes != nil {
			copy.FileHashes = make(map[string]string, len(entry.FileHashes))
			for path, hash := range entry.FileHashes {
				copy.FileHashes[path] = hash
			}
		}
		store.Set(key, &copy)
	}
	if err := os.Mkdir(filepath.Join(sourceDir, "_synced"), 0755); err != nil {
		t.Fatal(err)
	}
	store.Set("_nosrc", &install.MetadataEntry{Tracked: true})
	store.Set("team-legacy", &install.MetadataEntry{Source: "https://example.com/legacy.git", Tracked: true, Group: "team"})
	store.AuditAccepted = map[string][]string{"_team": {"accepted-finding"}, "team-legacy": {"legacy-accepted"}, "_nosrc": {"source-less-accepted"}}
	if err := store.Save(sourceDir); err != nil {
		t.Fatal(err)
	}
	if err := ReconcileGlobalSkills(&Config{Source: sourceDir}, store); err != nil {
		t.Fatal(err)
	}
	if entry := store.Get("_synced"); entry == nil || !entry.Tracked {
		t.Fatal("reconcile cleared tracking for _synced")
	}
	loaded, err := install.LoadMetadata(sourceDir)
	if err != nil {
		t.Fatal(err)
	}
	for key, entry := range want {
		if !reflect.DeepEqual(loaded.Get(key), entry) {
			t.Errorf("%s = %+v, want %+v", key, loaded.Get(key), entry)
		}
	}
	if !reflect.DeepEqual(loaded.AuditAccepted["_team"], []string{"accepted-finding"}) {
		t.Errorf("tracked acceptance = %v", loaded.AuditAccepted["_team"])
	}
	for _, key := range []string{"_nosrc", "team-legacy"} {
		if loaded.Has(key) || len(loaded.AuditAccepted[key]) != 0 {
			t.Errorf("non-declaration record or acceptance survived: %s", key)
		}
	}
	if live := loaded.Get("org/_team"); live == nil || !live.Tracked || live.Source != remote {
		t.Errorf("live alias = %+v", live)
	}
}

func TestReconcileGlobalSkills_PrunesNonPrefixedMigratedTrackedMembers(t *testing.T) {
	root := t.TempDir()
	sourceDir := filepath.Join(root, "skills")
	t.Setenv("HOME", root)
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))
	for key, value := range (&testutil.Sandbox{Home: root}).MachineEnv() {
		t.Setenv(key, value)
	}
	if err := os.MkdirAll(sourceDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(filepath.Join(sourceDir, "_team", "skill", install.MetaFileName)), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sourceDir, "_team", "skill", install.MetaFileName), []byte(`{"source":"https://example.com/team.git","branch":"main"}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(filepath.Join(sourceDir, "registry.yaml")), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sourceDir, "registry.yaml"), []byte("skills:\n  - name: legacy\n    source: https://example.com/legacy.git\n    tracked: true\n    group: _team\n"), 0644); err != nil {
		t.Fatal(err)
	}
	store, err := install.LoadMetadataWithMigration(sourceDir, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"_team/skill", "legacy"} {
		entry := store.Get(key)
		if entry == nil || !entry.Tracked || entry.Source == "" || entry.Group != "_team" {
			t.Fatalf("migration %s = %+v", key, entry)
		}
	}
	store.AuditAccepted = map[string][]string{"_team/skill": {"member-accepted"}, "legacy": {"legacy-accepted"}}
	if err := store.Save(sourceDir); err != nil {
		t.Fatal(err)
	}
	// Simulate pulling the metadata without the ignored checkout.
	if err := os.RemoveAll(filepath.Join(sourceDir, "_team")); err != nil {
		t.Fatal(err)
	}
	if err := ReconcileGlobalSkills(&Config{Source: sourceDir}, store); err != nil {
		t.Fatal(err)
	}
	loaded, err := install.LoadMetadata(sourceDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"_team/skill", "legacy"} {
		if loaded.Has(key) || len(loaded.AuditAccepted[key]) != 0 {
			t.Errorf("migrated member or acceptance survived: %s", key)
		}
	}
}

func TestReconcileGlobalSkills_MigratedUnderscoreMemberWithRecordedAncestor(t *testing.T) {
	for _, tc := range []struct {
		name, member, parentKey, parentGroup string
		prune                                bool
	}{
		{"recorded root", "_team/_member", "_team", "", true},
		{"recorded grouped legacy key", "_org/_team/_member", "_team", "_org", true},
		{"plain groups", "_team/_member", "", "", false},
		{"same basename in another group", "_team/_member", "_team", "other", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			sourceDir := filepath.Join(root, "skills")
			t.Setenv("HOME", root)
			t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))
			for key, value := range (&testutil.Sandbox{Home: root}).MachineEnv() {
				t.Setenv(key, value)
			}
			if err := os.MkdirAll(filepath.Dir(filepath.Join(sourceDir, filepath.FromSlash(tc.member), install.MetaFileName)), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(sourceDir, filepath.FromSlash(tc.member), install.MetaFileName), []byte(`{"source":"https://example.com/member.git","branch":"main"}`), 0644); err != nil {
				t.Fatal(err)
			}
			store, err := install.LoadMetadataWithMigration(sourceDir, "")
			if err != nil {
				t.Fatal(err)
			}
			if entry := store.Get(tc.member); entry == nil || !entry.Tracked || entry.Source == "" {
				t.Fatalf("migrated member = %+v", entry)
			}
			if tc.parentKey != "" {
				store.Set(tc.parentKey, &install.MetadataEntry{Source: "https://example.com/team.git", Tracked: true, Group: tc.parentGroup})
			}
			store.AuditAccepted = map[string][]string{tc.member: {"member-accepted"}}
			if err := store.Save(sourceDir); err != nil {
				t.Fatal(err)
			}
			if err := os.RemoveAll(filepath.Join(sourceDir, "_team")); err != nil {
				t.Fatal(err)
			}
			if err := os.RemoveAll(filepath.Join(sourceDir, "_org")); err != nil {
				t.Fatal(err)
			}
			if err := ReconcileGlobalSkills(&Config{Source: sourceDir}, store); err != nil {
				t.Fatal(err)
			}
			loaded, err := install.LoadMetadata(sourceDir)
			if err != nil {
				t.Fatal(err)
			}
			if loaded.Has(tc.member) == tc.prune || (len(loaded.AuditAccepted[tc.member]) == 0) != tc.prune {
				t.Errorf("member = %+v, acceptance = %v, prune = %v", loaded.Get(tc.member), loaded.AuditAccepted[tc.member], tc.prune)
			}
			if tc.parentKey != "" && !loaded.Has(tc.parentKey) {
				t.Errorf("repository declaration %s was pruned", tc.parentKey)
			}
		})
	}
}

func TestReconcileGlobalSkills_NestedTrackedRepoWithoutEntry(t *testing.T) {
	root := t.TempDir()
	sourceDir := filepath.Join(root, "skills")
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))
	remotes := map[string]string{}
	for _, name := range []string{"_team", "org/_team"} {
		repoRoot := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(repoRoot, 0755); err != nil {
			t.Fatal(err)
		}
		remote := testutil.SetupBareRemoteRepo(t, repoRoot)
		testutil.SeedRemoteBranch(t, repoRoot, remote, "main", map[string]string{"README.md": name})
		testutil.RunGit(t, "", "clone", remote, filepath.Join(sourceDir, filepath.FromSlash(name)))
		remotes[name] = remote
	}
	// A login from this machine's insteadOf rule does not reach the record.
	remotes["org/_team"] = "https://host.example/team.git"
	nested := filepath.Join(sourceDir, "org", "_team")
	testutil.RunGit(t, nested, "remote", "set-url", "origin", remotes["org/_team"])
	testutil.RunGit(t, nested, "config", "url.https://user:s3cret@host.example/.insteadOf", "https://host.example/")

	top := install.MetadataEntry{Source: remotes["_team"], Tracked: true, Branch: "main", FileHashes: map[string]string{"README.md": "unchanged"}}
	store := install.NewMetadataStore()
	store.Set("_team", &top)
	wantTop := top
	cfg := &Config{Source: sourceDir}
	for pass := 1; pass <= 2; pass++ {
		if err := ReconcileGlobalSkills(cfg, store); err != nil {
			t.Fatal(err)
		}
		store = install.LoadMetadataOrNew(sourceDir)
		if got := store.Get("_team"); !reflect.DeepEqual(got, &wantTop) {
			t.Errorf("pass %d: top-level entry = %+v, want %+v", pass, got, wantTop)
		}
		if got := store.Get("org/_team"); got == nil || got.Source != remotes["org/_team"] || !got.Tracked || got.Group != "org" || got.Branch != "main" {
			t.Errorf("pass %d: nested entry = %+v, want source %q, tracked, group org, branch main", pass, got, remotes["org/_team"])
		}
	}
}

func TestReconcileGlobalSkills_NestedTrackedRepoLegacyEntry(t *testing.T) {
	root := t.TempDir()
	sourceDir := filepath.Join(root, "skills")
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))
	remote := testutil.SetupBareRemoteRepo(t, root)
	testutil.SeedRemoteBranch(t, root, remote, "main", map[string]string{"README.md": "# team"})
	testutil.RunGit(t, "", "clone", remote, filepath.Join(sourceDir, "org", "_team"))
	store := install.NewMetadataStore()
	want := install.MetadataEntry{Source: "github.com/example/team/custom", Tracked: true, Group: "org", Branch: "custom", FileHashes: map[string]string{"README.md": "unchanged"}}
	entry := want
	store.Set("_team", &entry)
	if err := ReconcileGlobalSkills(&Config{Source: sourceDir}, store); err != nil {
		t.Fatal(err)
	}
	store = install.LoadMetadataOrNew(sourceDir)
	if got := store.Get("org/_team"); !reflect.DeepEqual(got, &want) {
		t.Errorf("migrated entry = %+v, want %+v", got, want)
	}
	if store.Has("_team") {
		t.Error("legacy key was not migrated")
	}
}

func TestReconcileGlobalSkills_AddsNewSkill(t *testing.T) {
	root := t.TempDir()
	sourceDir := filepath.Join(root, "skills")
	configPath := filepath.Join(root, "config.yaml")

	// Create a skill directory on disk
	skillPath := filepath.Join(sourceDir, "my-skill")
	if err := os.MkdirAll(skillPath, 0755); err != nil {
		t.Fatal(err)
	}

	cfgData, _ := yaml.Marshal(&Config{Source: sourceDir})
	if err := os.WriteFile(configPath, cfgData, 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SKILLSHARE_CONFIG", configPath)

	cfg := &Config{Source: sourceDir}
	// Pre-populate store with the entry (simulating post-install state)
	store := install.NewMetadataStore()
	store.Set("my-skill", &install.MetadataEntry{Source: "github.com/user/repo"})

	if err := ReconcileGlobalSkills(cfg, store); err != nil {
		t.Fatalf("ReconcileGlobalSkills failed: %v", err)
	}

	if !store.Has("my-skill") {
		t.Fatal("expected store to have 'my-skill'")
	}
	entry := store.Get("my-skill")
	if entry.Source != "github.com/user/repo" {
		t.Errorf("expected source 'github.com/user/repo', got %q", entry.Source)
	}
}

func TestReconcileGlobalSkills_UpdatesExistingSource(t *testing.T) {
	root := t.TempDir()
	sourceDir := filepath.Join(root, "skills")
	configPath := filepath.Join(root, "config.yaml")

	skillPath := filepath.Join(sourceDir, "my-skill")
	if err := os.MkdirAll(skillPath, 0755); err != nil {
		t.Fatal(err)
	}

	cfgData, _ := yaml.Marshal(&Config{Source: sourceDir})
	if err := os.WriteFile(configPath, cfgData, 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SKILLSHARE_CONFIG", configPath)

	cfg := &Config{Source: sourceDir}
	store := install.NewMetadataStore()
	store.Set("my-skill", &install.MetadataEntry{Source: "github.com/user/repo-v1"})

	if err := ReconcileGlobalSkills(cfg, store); err != nil {
		t.Fatalf("ReconcileGlobalSkills failed: %v", err)
	}

	entry := store.Get("my-skill")
	if entry == nil {
		t.Fatal("expected store to have 'my-skill'")
	}
	// Source should remain as-is since reconcile reads from the existing store entry
	if entry.Source != "github.com/user/repo-v1" {
		t.Errorf("expected source 'github.com/user/repo-v1', got %q", entry.Source)
	}
}

func TestReconcileGlobalSkills_SkipsNoMeta(t *testing.T) {
	root := t.TempDir()
	sourceDir := filepath.Join(root, "skills")
	configPath := filepath.Join(root, "config.yaml")

	// Create a skill directory without metadata in the store
	skillPath := filepath.Join(sourceDir, "local-skill")
	if err := os.MkdirAll(skillPath, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillPath, "SKILL.md"), []byte("# Local skill"), 0644); err != nil {
		t.Fatal(err)
	}

	cfgData, _ := yaml.Marshal(&Config{Source: sourceDir})
	if err := os.WriteFile(configPath, cfgData, 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SKILLSHARE_CONFIG", configPath)

	cfg := &Config{Source: sourceDir}
	store := install.NewMetadataStore()

	if err := ReconcileGlobalSkills(cfg, store); err != nil {
		t.Fatalf("ReconcileGlobalSkills failed: %v", err)
	}

	if len(store.List()) != 0 {
		t.Errorf("expected 0 entries (no meta), got %d", len(store.List()))
	}
}

func TestReconcileGlobalSkills_EmptyDir(t *testing.T) {
	root := t.TempDir()
	sourceDir := filepath.Join(root, "skills")
	if err := os.MkdirAll(sourceDir, 0755); err != nil {
		t.Fatal(err)
	}

	cfg := &Config{Source: sourceDir}
	store := install.NewMetadataStore()

	if err := ReconcileGlobalSkills(cfg, store); err != nil {
		t.Fatalf("ReconcileGlobalSkills failed: %v", err)
	}

	if len(store.List()) != 0 {
		t.Errorf("expected 0 entries, got %d", len(store.List()))
	}
}

func TestReconcileGlobalSkills_MissingDir(t *testing.T) {
	root := t.TempDir()
	sourceDir := filepath.Join(root, "skills") // does not exist

	cfg := &Config{Source: sourceDir}
	store := install.NewMetadataStore()

	if err := ReconcileGlobalSkills(cfg, store); err != nil {
		t.Fatalf("ReconcileGlobalSkills should not fail for missing dir: %v", err)
	}
}

func TestReconcileGlobalSkills_NestedSkillSetsGroup(t *testing.T) {
	root := t.TempDir()
	sourceDir := filepath.Join(root, "skills")
	configPath := filepath.Join(root, "config.yaml")

	// Create a nested skill: frontend/pdf
	skillPath := filepath.Join(sourceDir, "frontend", "pdf")
	if err := os.MkdirAll(skillPath, 0755); err != nil {
		t.Fatal(err)
	}

	cfgData, _ := yaml.Marshal(&Config{Source: sourceDir})
	if err := os.WriteFile(configPath, cfgData, 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SKILLSHARE_CONFIG", configPath)

	cfg := &Config{Source: sourceDir}
	store := install.NewMetadataStore()
	store.Set("pdf", &install.MetadataEntry{
		Source: "anthropics/skills/skills/pdf",
		Group:  "frontend",
	})

	if err := ReconcileGlobalSkills(cfg, store); err != nil {
		t.Fatalf("ReconcileGlobalSkills failed: %v", err)
	}

	// After reconcile, nested skills use full-path keys (e.g. "frontend/pdf").
	entry := store.Get("frontend/pdf")
	if entry == nil {
		t.Fatal("expected store to have 'frontend/pdf'")
	}
	if entry.Group != "frontend" {
		t.Errorf("expected group 'frontend', got %q", entry.Group)
	}
	// Legacy basename key should be removed after migration.
	if store.Has("pdf") {
		t.Error("expected legacy basename key 'pdf' to be removed")
	}
}

func TestReconcileGlobalSkills_PrunesStaleEntries(t *testing.T) {
	root := t.TempDir()
	sourceDir := filepath.Join(root, "skills")
	configPath := filepath.Join(root, "config.yaml")

	// Create only one skill on disk
	skillPath := filepath.Join(sourceDir, "alive-skill")
	if err := os.MkdirAll(skillPath, 0755); err != nil {
		t.Fatal(err)
	}

	cfgData, _ := yaml.Marshal(&Config{Source: sourceDir})
	if err := os.WriteFile(configPath, cfgData, 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SKILLSHARE_CONFIG", configPath)

	cfg := &Config{Source: sourceDir}
	store := install.NewMetadataStore()
	store.Set("alive-skill", &install.MetadataEntry{Source: "github.com/user/alive"})
	store.Set("deleted-skill", &install.MetadataEntry{Source: "github.com/user/deleted"})
	store.Set("frontend/gone-skill", &install.MetadataEntry{Source: "github.com/user/gone", Group: "frontend"})

	if err := ReconcileGlobalSkills(cfg, store); err != nil {
		t.Fatalf("ReconcileGlobalSkills failed: %v", err)
	}

	names := store.List()
	if len(names) != 1 {
		t.Fatalf("expected 1 entry after prune, got %d: %v", len(names), names)
	}
	if !store.Has("alive-skill") {
		t.Errorf("expected surviving entry 'alive-skill'")
	}
}

// TestReconcileGlobalSkills_FollowsMovedSkill verifies that an installed skill
// moved to another folder keeps its install record (issue #510).
func TestReconcileGlobalSkills_FollowsMovedSkill(t *testing.T) {
	root := t.TempDir()
	sourceDir := filepath.Join(root, "skills")
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))
	moved := filepath.Join(sourceDir, "new", "demo")
	if err := os.MkdirAll(moved, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(moved, "SKILL.md"), []byte("---\nname: demo\n---\n"), 0644); err != nil {
		t.Fatal(err)
	}
	hashes, err := install.ComputeFileHashes(moved)
	if err != nil {
		t.Fatal(err)
	}
	store := install.NewMetadataStore()
	store.Set("old/demo", &install.MetadataEntry{Source: "github.com/user/repo/demo", Group: "old", FileHashes: hashes})
	store.AuditAccepted = map[string][]string{"old/demo": {"accepted-key"}}

	if err := ReconcileGlobalSkills(&Config{Source: sourceDir}, store); err != nil {
		t.Fatal(err)
	}

	if got := store.Get("new/demo"); got == nil || got.Source != "github.com/user/repo/demo" || got.Group != "new" {
		t.Errorf("moved skill entry = %+v, want the old record under new/demo", got)
	}
	if got := store.AuditAccepted["new/demo"]; !reflect.DeepEqual(got, []string{"accepted-key"}) {
		t.Errorf("accepted audit findings = %v, want them moved to new/demo", got)
	}
}

// TestReconcileGlobalSkills_IgnoresSameNameSkillWithOtherFiles verifies that a
// different skill sharing the name never takes a gone skill's record, so a
// later update cannot overwrite it from that source.
func TestReconcileGlobalSkills_IgnoresSameNameSkillWithOtherFiles(t *testing.T) {
	root := t.TempDir()
	sourceDir := filepath.Join(root, "skills")
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))
	own := filepath.Join(sourceDir, "new", "demo")
	if err := os.MkdirAll(own, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(own, "SKILL.md"), []byte("---\nname: demo\n---\nmine\n"), 0644); err != nil {
		t.Fatal(err)
	}
	store := install.NewMetadataStore()
	store.Set("old/demo", &install.MetadataEntry{Source: "github.com/user/repo/demo", Group: "old", FileHashes: map[string]string{"SKILL.md": "sha256:other"}})

	if err := ReconcileGlobalSkills(&Config{Source: sourceDir}, store); err != nil {
		t.Fatal(err)
	}

	if got := store.Get("new/demo"); got != nil {
		t.Errorf("unrelated skill took the record: %+v", got)
	}
}

// TestReconcileGlobalSkills_LeavesAmbiguousMove verifies that a gone record
// with two identical copies is given to neither of them.
func TestReconcileGlobalSkills_LeavesAmbiguousMove(t *testing.T) {
	root := t.TempDir()
	sourceDir := filepath.Join(root, "skills")
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))
	var hashes map[string]string
	for _, group := range []string{"a", "b"} {
		dir := filepath.Join(sourceDir, group, "demo")
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: demo\n---\n"), 0644); err != nil {
			t.Fatal(err)
		}
		var err error
		if hashes, err = install.ComputeFileHashes(dir); err != nil {
			t.Fatal(err)
		}
	}
	store := install.NewMetadataStore()
	store.Set("old/demo", &install.MetadataEntry{Source: "github.com/user/repo/demo", Group: "old", FileHashes: hashes})

	if err := ReconcileGlobalSkills(&Config{Source: sourceDir}, store); err != nil {
		t.Fatal(err)
	}

	if a, b := store.Get("a/demo"), store.Get("b/demo"); a != nil || b != nil {
		t.Errorf("record given to a copy: a/demo=%+v b/demo=%+v", a, b)
	}
}

// TestReconcileGlobalSkills_DefersMoveWhileSourceLinkUnavailable verifies that
// a move is not inferred while an unreadable source link may hide another copy.
func TestReconcileGlobalSkills_DefersMoveWhileSourceLinkUnavailable(t *testing.T) {
	root := t.TempDir()
	sourceDir := filepath.Join(root, "skills")
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))
	moved := filepath.Join(sourceDir, "new", "demo")
	if err := os.MkdirAll(moved, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(moved, "SKILL.md"), []byte("---\nname: demo\n---\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "unmounted"), filepath.Join(sourceDir, "_dev-skills")); err != nil {
		t.Fatal(err)
	}
	hashes, err := install.ComputeFileHashes(moved)
	if err != nil {
		t.Fatal(err)
	}
	store := install.NewMetadataStore()
	store.Set("old/demo", &install.MetadataEntry{Source: "github.com/user/repo/demo", Group: "old", FileHashes: hashes})

	if err := ReconcileGlobalSkills(&Config{Source: sourceDir, FollowSourceLinks: true}, store); err != nil {
		t.Fatal(err)
	}

	if got := store.Get("new/demo"); got != nil {
		t.Errorf("move inferred from an incomplete walk: %+v", got)
	}
}

// TestReconcileGlobalSkills_DefersMoveWhenWalkFails verifies that a move is
// not inferred while an unreadable directory may hide another copy, and that
// the record waits instead of being pruned.
func TestReconcileGlobalSkills_DefersMoveWhenWalkFails(t *testing.T) {
	if os.Geteuid() == 0 || runtime.GOOS == "windows" {
		t.Skip("root, and Windows, read directories regardless of mode")
	}
	root := t.TempDir()
	sourceDir := filepath.Join(root, "skills")
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))
	moved := filepath.Join(sourceDir, "new", "demo")
	if err := os.MkdirAll(moved, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(moved, "SKILL.md"), []byte("---\nname: demo\n---\n"), 0644); err != nil {
		t.Fatal(err)
	}
	locked := filepath.Join(sourceDir, "locked")
	if err := os.MkdirAll(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(locked, 0755) })
	hashes, err := install.ComputeFileHashes(moved)
	if err != nil {
		t.Fatal(err)
	}
	store := install.NewMetadataStore()
	store.Set("old/demo", &install.MetadataEntry{Source: "github.com/user/repo/demo", Group: "old", FileHashes: hashes})

	if err := ReconcileGlobalSkills(&Config{Source: sourceDir}, store); err != nil {
		t.Fatal(err)
	}

	if got := store.Get("new/demo"); got != nil {
		t.Errorf("move inferred from a failed walk: %+v", got)
	}
	if !store.Has("old/demo") {
		t.Error("deferred record was pruned, so it can no longer follow the copy")
	}
}

func TestReconcileGlobalSkills_KeepsMetadataOfUnavailableSourceLink(t *testing.T) {
	root := t.TempDir()
	sourceDir := filepath.Join(root, "skills")
	if err := os.MkdirAll(sourceDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "unmounted"), filepath.Join(sourceDir, "_dev-skills")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))

	for _, follow := range []bool{true, false} {
		store := install.NewMetadataStore()
		store.Set("_dev-skills", &install.MetadataEntry{Source: "github.com/user/dev-skills", Tracked: true})
		cfg := &Config{Source: sourceDir, FollowSourceLinks: follow}
		if err := ReconcileGlobalSkills(cfg, store); err != nil {
			t.Fatalf("ReconcileGlobalSkills: %v", err)
		}
		// A sourced tracked declaration survives whether or not the walk
		// follows the unavailable link.
		if !store.Has("_dev-skills") {
			t.Errorf("follow=%v: tracked entry was pruned", follow)
		}
	}
}

func TestReconcileSkills_FollowedNonCheckoutNormalizesTrackedFlag(t *testing.T) {
	for _, project := range []bool{false, true} {
		t.Run(map[bool]string{false: "global", true: "project"}[project], func(t *testing.T) {
			root := t.TempDir()
			sourceDir := filepath.Join(root, "skills")
			t.Setenv("HOME", root)
			t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))
			for key, value := range (&testutil.Sandbox{Home: root}).MachineEnv() {
				t.Setenv(key, value)
			}
			target := filepath.Join(root, "linked")
			if err := os.MkdirAll(filepath.Dir(filepath.Join(target, "child", "SKILL.md")), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(target, "child", "SKILL.md"), []byte("# child\n"), 0644); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Dir(filepath.Join(sourceDir, "_team")), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, filepath.Join(sourceDir, "_team")); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Dir(filepath.Join(sourceDir, "legacy", "SKILL.md")), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(sourceDir, "legacy", "SKILL.md"), []byte("# legacy\n"), 0644); err != nil {
				t.Fatal(err)
			}
			// The link itself is not a checkout, but a real child may be
			// waiting for Git data after a file sync.
			group := filepath.Join(root, "group")
			if err := os.MkdirAll(filepath.Join(group, "_repo"), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(group, filepath.Join(sourceDir, "team")); err != nil {
				t.Fatal(err)
			}
			store := install.NewMetadataStore()
			store.Set("team/_repo", &install.MetadataEntry{Source: "https://example.com/repo.git", Tracked: true})
			store.Set("_team", &install.MetadataEntry{Source: "https://example.com/team.git", Tracked: true, Branch: "main", FileHashes: map[string]string{"SKILL.md": "old"}})
			store.Set("legacy", &install.MetadataEntry{Source: "https://example.com/legacy.git", Tracked: true})
			store.AuditAccepted = map[string][]string{"_team": {"accepted-finding"}}
			var err error
			if project {
				err = ReconcileProjectSkills(root, &ProjectConfig{FollowSourceLinks: true}, store, sourceDir)
			} else {
				err = ReconcileGlobalSkills(&Config{Source: sourceDir, FollowSourceLinks: true}, store)
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := store.Get("team/_repo"); got == nil || !got.Tracked {
				t.Errorf("tracked repo under the link lost its flag: %+v", got)
			}
			if got := store.Get("_team"); got == nil || got.Tracked || got.Source != "https://example.com/team.git" || got.Branch != "main" || !reflect.DeepEqual(got.FileHashes, map[string]string{"SKILL.md": "old"}) {
				t.Errorf("team = %+v; project=%v", got, project)
			}
			if got := store.Get("legacy"); got == nil || got.Tracked {
				t.Errorf("legacy = %+v, want untracked", got)
			}
			if got := store.AuditAccepted["_team"]; !reflect.DeepEqual(got, []string{"accepted-finding"}) {
				t.Errorf("acceptance = %v", got)
			}
		})
	}
}

// Only a _-prefixed checkout is a tracked repo; an unprefixed one stays a
// regular entry, and a tracked flag an older reconcile wrote on it is cleared
// without dropping the entry (#476).
func TestReconcileGlobalSkills_TracksOnlyPrefixedCheckouts(t *testing.T) {
	root := t.TempDir()
	sourceDir := filepath.Join(root, "skills")
	configPath := filepath.Join(root, "config.yaml")
	cfgData, _ := yaml.Marshal(&Config{Source: sourceDir})
	if err := os.WriteFile(configPath, cfgData, 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SKILLSHARE_CONFIG", configPath)

	remote := testutil.SetupBareRemoteRepo(t, root)
	testutil.SeedRemoteBranch(t, root, remote, "main", map[string]string{"SKILL.md": "# skill"})
	for _, name := range []string{"_team", "org/_infra", "solo", "org/side"} {
		testutil.RunGit(t, "", "clone", remote, filepath.Join(sourceDir, filepath.FromSlash(name)))
	}

	store := install.NewMetadataStore()
	store.Set("solo", &install.MetadataEntry{Source: remote, Tracked: true})
	if err := ReconcileGlobalSkills(&Config{Source: sourceDir}, store); err != nil {
		t.Fatalf("ReconcileGlobalSkills failed: %v", err)
	}

	for name, want := range map[string]bool{"_team": true, "org/_infra": true, "solo": false} {
		entry := store.GetByPath(name)
		if entry == nil {
			t.Errorf("%s: entry dropped", name)
		} else if entry.Tracked != want {
			t.Errorf("%s: Tracked = %v, want %v", name, entry.Tracked, want)
		}
	}
	if store.Has("org/side") {
		t.Error("org/side: an unprefixed checkout without an entry must not be registered")
	}
}

// nestedRecordFixture installs "foo" with a nested skill "foo/sub" that has a
// record of its own, as a move leaves them. The walk stops at foo, so the
// nested record is only live through its installed parent.
func nestedRecordFixture(t *testing.T) (*Config, *install.MetadataStore, string) {
	t.Helper()
	root := t.TempDir()
	sourceDir := filepath.Join(root, "skills")
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))
	nested := filepath.Join(sourceDir, "grp", "foo", "sub")
	if err := errors.Join(os.MkdirAll(nested, 0755), os.WriteFile(filepath.Join(filepath.Dir(nested), "SKILL.md"), []byte("# foo"), 0644)); err != nil {
		t.Fatal(err)
	}
	store := install.NewMetadataStore()
	store.Set("grp/foo", &install.MetadataEntry{Source: "github.com/user/repo/foo", Group: "grp"})
	store.Set("grp/foo/sub", &install.MetadataEntry{Source: "github.com/user/repo/sub", Group: "grp/foo"})
	store.AuditAccepted = map[string][]string{"grp/foo/sub": {"accepted-key"}}
	return &Config{Source: sourceDir}, store, nested
}

func TestReconcileGlobalSkills_KeepsNestedRecordBelowInstalledParent(t *testing.T) {
	cfg, store, _ := nestedRecordFixture(t)

	if err := ReconcileGlobalSkills(cfg, store); err != nil {
		t.Fatal(err)
	}

	if !store.Has("grp/foo/sub") {
		t.Fatal("nested record was pruned although its directory exists below the installed parent")
	}
	if got := store.AuditAccepted["grp/foo/sub"]; !reflect.DeepEqual(got, []string{"accepted-key"}) {
		t.Errorf("accepted audit findings = %v, want them kept", got)
	}
}

// TestReconcileGlobalSkills_PrunesDeletedNestedRecord is the inverse: a nested
// record whose directory is gone is still pruned, so the keep rule cannot pin
// records of deleted skills for as long as their parent lives.
func TestReconcileGlobalSkills_KeepsReleasedRecordWhileItsFolderExists(t *testing.T) {
	root := t.TempDir()
	sourceDir := filepath.Join(root, "skills")
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))
	for _, name := range []string{"notes", "unrecorded"} {
		dir := filepath.Join(sourceDir, "tools", name)
		if err := errors.Join(os.MkdirAll(dir, 0755), os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("# "+name), 0644)); err != nil {
			t.Fatal(err)
		}
	}
	store := install.NewMetadataStore()
	store.Set("tools/notes", &install.MetadataEntry{Group: "tools"})
	store.Set("tools/gone", &install.MetadataEntry{Group: "tools"})
	store.Set("tools/unrecorded", &install.MetadataEntry{Group: "tools", Type: "local"})

	if err := ReconcileGlobalSkills(&Config{Source: sourceDir}, store); err != nil {
		t.Fatal(err)
	}
	if !store.Has("tools/notes") || store.Has("tools/gone") || store.Has("tools/unrecorded") {
		t.Errorf("records = %v, want only tools/notes", store.List())
	}
}

func TestReconcileGlobalSkills_PrunesDeletedNestedRecord(t *testing.T) {
	cfg, store, nested := nestedRecordFixture(t)
	if err := os.RemoveAll(nested); err != nil {
		t.Fatal(err)
	}

	if err := ReconcileGlobalSkills(cfg, store); err != nil {
		t.Fatal(err)
	}

	if store.Has("grp/foo/sub") {
		t.Error("record of a deleted nested skill survived reconcile")
	}
	if !store.Has("grp/foo") {
		t.Error("the installed parent's record must stay")
	}
}

// TestAdoptMovedGlobalSkills_FollowsMoveButKeepsGoneRecord verifies the sync
// variant: a moved copy takes its record, a record without a copy survives.
func TestAdoptMovedGlobalSkills_FollowsMoveButKeepsGoneRecord(t *testing.T) {
	root := t.TempDir()
	sourceDir := filepath.Join(root, "skills")
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))
	moved := filepath.Join(sourceDir, "new", "demo")
	if err := os.MkdirAll(moved, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(moved, "SKILL.md"), []byte("---\nname: demo\n---\n"), 0644); err != nil {
		t.Fatal(err)
	}
	hashes, err := install.ComputeFileHashes(moved)
	if err != nil {
		t.Fatal(err)
	}
	store := install.NewMetadataStore()
	store.Set("old/demo", &install.MetadataEntry{Source: "github.com/user/repo/demo", Group: "old", FileHashes: hashes})
	store.Set("gone", &install.MetadataEntry{Source: "github.com/user/gone"})

	if err := AdoptMovedGlobalSkills(&Config{Source: sourceDir}, store); err != nil {
		t.Fatal(err)
	}

	if !store.Has("new/demo") || store.Has("old/demo") {
		t.Errorf("entries = %v, want old/demo moved to new/demo", store.List())
	}
	if !store.Has("gone") {
		t.Errorf("entries = %v, want the gone record kept", store.List())
	}
}

// TestAdoptMovedGlobalSkills_NestedSameNameLeavesLiveRecord verifies that a
// nested skill sharing a top-level record's name does not take that record
// while the top-level directory still exists.
func TestAdoptMovedGlobalSkills_NestedSameNameLeavesLiveRecord(t *testing.T) {
	root := t.TempDir()
	sourceDir := filepath.Join(root, "skills")
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))
	for _, dir := range []string{"demo", "grp/demo"} {
		p := filepath.Join(sourceDir, filepath.FromSlash(dir))
		if err := os.MkdirAll(p, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(p, "SKILL.md"), []byte("---\nname: demo\n---\n"+dir), 0644); err != nil {
			t.Fatal(err)
		}
	}
	hashes, err := install.ComputeFileHashes(filepath.Join(sourceDir, "demo"))
	if err != nil {
		t.Fatal(err)
	}
	store := install.NewMetadataStore()
	store.Set("demo", &install.MetadataEntry{Source: "github.com/user/repo/demo", FileHashes: hashes})

	if err := AdoptMovedGlobalSkills(&Config{Source: sourceDir}, store); err != nil {
		t.Fatal(err)
	}

	if !store.Has("demo") || store.Has("grp/demo") {
		t.Errorf("entries = %v, want only the live top-level record", store.List())
	}
}

// Git exports GIT_DIR to hooks; install's reconcile must record the tracked
// repo's origin, not the caller's (#852).
func TestOriginToRecord_IgnoresCallerGitDir(t *testing.T) {
	root := t.TempDir()
	repo := filepath.Join(root, "repo")
	caller := filepath.Join(root, "caller")
	testutil.RunGit(t, "", "init", "-q", repo)
	testutil.RunGit(t, repo, "remote", "add", "origin", "https://example.com/repo.git")
	testutil.RunGit(t, "", "init", "-q", caller)
	testutil.RunGit(t, caller, "remote", "add", "origin", "https://example.com/caller.git")

	t.Setenv("GIT_DIR", filepath.Join(caller, ".git"))
	if got := install.OriginToRecord(repo); got != "https://example.com/repo.git" {
		t.Errorf("OriginToRecord() = %q, want the repo's origin", got)
	}
}

// Reconcile records the branch by its full ref, so a tag of the same name does not
// make it write "heads/main", which update would read as another branch (#1172).
func TestGitCurrentBranch_SameNameTag(t *testing.T) {
	repo := t.TempDir()
	testutil.RunGit(t, "", "init", "-q", "-b", "main", repo)
	testutil.RunGit(t, repo, "-c", "user.email=t@t", "-c", "user.name=t", "commit", "-q", "--allow-empty", "-m", "v1")
	testutil.RunGit(t, repo, "tag", "main")
	got := []string{gitCurrentBranch(repo)}
	testutil.RunGit(t, repo, "switch", "-q", "--detach")
	got = append(got, gitCurrentBranch(repo))
	if want := []string{"main", "HEAD"}; !reflect.DeepEqual(got, want) {
		t.Errorf("branches = %q; want %q", got, want)
	}
}

// The mark keeps a record without a folder, and goes once the skill has one.
// A command that does not prune also drops the mark of a skill that is back or
// was moved, so that deleting its folder later counts as removing it.
func TestAdoptMovedGlobalSkills_ClearsNotInstalled(t *testing.T) {
	source := t.TempDir()
	for _, dir := range []string{"back", "web/moved"} {
		if err := os.MkdirAll(filepath.Join(source, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(source, "web/moved/SKILL.md"), []byte("# moved\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	hashes, err := install.ComputeFileHashes(filepath.Join(source, "web/moved"), nil)
	if err != nil {
		t.Fatal(err)
	}
	store := install.NewMetadataStore()
	store.Set("back", &install.MetadataEntry{Source: "https://example.com/back", NotInstalled: true})
	store.Set("moved", &install.MetadataEntry{Source: "https://example.com/moved", FileHashes: hashes, NotInstalled: true})

	if err := AdoptMovedGlobalSkills(&Config{Source: source}, store); err != nil {
		t.Fatal(err)
	}

	saved := install.LoadMetadataOrNew(source)
	for _, name := range []string{"back", "web/moved"} {
		if entry := saved.Get(name); entry == nil || entry.NotInstalled {
			t.Errorf("%s = %+v, want a record without a mark", name, entry)
		}
	}
}

func TestReconcileGlobalSkills_NotInstalled(t *testing.T) {
	sourceDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(sourceDir, "back"), 0o755); err != nil {
		t.Fatal(err)
	}
	store := install.NewMetadataStore()
	store.Set("offline", &install.MetadataEntry{Source: "https://example.com/offline", NotInstalled: true})
	store.Set("back", &install.MetadataEntry{Source: "https://example.com/back", NotInstalled: true})
	store.Set("removed", &install.MetadataEntry{Source: "https://example.com/removed"})

	if err := ReconcileGlobalSkills(&Config{Source: sourceDir}, store); err != nil {
		t.Fatal(err)
	}

	saved := install.LoadMetadataOrNew(sourceDir)
	if got := saved.List(); !slices.Equal(got, []string{"back", "offline"}) {
		t.Fatalf("records = %v, want back and offline", got)
	}
	if saved.Get("back").NotInstalled || !saved.Get("offline").NotInstalled {
		t.Errorf("marks: back=%v offline=%v, want only offline", saved.Get("back").NotInstalled, saved.Get("offline").NotInstalled)
	}
}
