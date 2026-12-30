package config

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/install"
	"skillshare/internal/projectdir"
)

func TestReconcileProjectSkills_AddsNewSkill(t *testing.T) {
	root := t.TempDir()
	skillsDir := filepath.Join(root, ".skillshare", "skills")

	// Create a skill directory on disk
	skillPath := filepath.Join(skillsDir, "my-skill")
	if err := os.MkdirAll(skillPath, 0755); err != nil {
		t.Fatal(err)
	}

	cfg := &ProjectConfig{
		Targets: []ProjectTargetEntry{{Name: "claude"}},
	}
	// Pre-populate store with the entry (simulating post-install state)
	store := install.NewMetadataStore()
	store.Set("my-skill", &install.MetadataEntry{Source: "github.com/user/repo"})

	if err := ReconcileProjectSkills(root, cfg, store, skillsDir); err != nil {
		t.Fatalf("ReconcileProjectSkills failed: %v", err)
	}

	if !store.Has("my-skill") {
		t.Fatal("expected store to have 'my-skill'")
	}
	entry := store.Get("my-skill")
	if entry.Source != "github.com/user/repo" {
		t.Errorf("expected source 'github.com/user/repo', got %q", entry.Source)
	}
}

func TestReconcileProjectSkills_UpdatesExistingSource(t *testing.T) {
	root := t.TempDir()
	skillsDir := filepath.Join(root, ".skillshare", "skills")

	skillPath := filepath.Join(skillsDir, "my-skill")
	if err := os.MkdirAll(skillPath, 0755); err != nil {
		t.Fatal(err)
	}

	cfg := &ProjectConfig{
		Targets: []ProjectTargetEntry{{Name: "claude"}},
	}
	store := install.NewMetadataStore()
	store.Set("my-skill", &install.MetadataEntry{Source: "github.com/user/repo-v1"})

	if err := ReconcileProjectSkills(root, cfg, store, skillsDir); err != nil {
		t.Fatalf("ReconcileProjectSkills failed: %v", err)
	}

	entry := store.Get("my-skill")
	if entry == nil {
		t.Fatal("expected store to have 'my-skill'")
	}
	if entry.Source != "github.com/user/repo-v1" {
		t.Errorf("expected source 'github.com/user/repo-v1', got %q", entry.Source)
	}
}

func TestReconcileProjectSkills_SkipsNoMeta(t *testing.T) {
	root := t.TempDir()
	skillsDir := filepath.Join(root, ".skillshare", "skills")

	// Create a skill directory without metadata in the store
	skillPath := filepath.Join(skillsDir, "local-skill")
	if err := os.MkdirAll(skillPath, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillPath, "SKILL.md"), []byte("# Local skill"), 0644); err != nil {
		t.Fatal(err)
	}

	cfg := &ProjectConfig{
		Targets: []ProjectTargetEntry{{Name: "claude"}},
	}
	store := install.NewMetadataStore()

	if err := ReconcileProjectSkills(root, cfg, store, skillsDir); err != nil {
		t.Fatalf("ReconcileProjectSkills failed: %v", err)
	}

	if len(store.List()) != 0 {
		t.Errorf("expected 0 entries (no meta), got %d", len(store.List()))
	}
}

func TestReconcileProjectSkills_EmptyDir(t *testing.T) {
	root := t.TempDir()
	skillsDir := filepath.Join(root, ".skillshare", "skills")
	if err := os.MkdirAll(skillsDir, 0755); err != nil {
		t.Fatal(err)
	}

	cfg := &ProjectConfig{}
	store := install.NewMetadataStore()

	if err := ReconcileProjectSkills(root, cfg, store, skillsDir); err != nil {
		t.Fatalf("ReconcileProjectSkills failed: %v", err)
	}

	if len(store.List()) != 0 {
		t.Errorf("expected 0 entries, got %d", len(store.List()))
	}
}

func TestReconcileProjectSkills_MissingDir(t *testing.T) {
	root := t.TempDir()
	skillsDir := filepath.Join(root, ".skillshare", "skills") // does not exist

	cfg := &ProjectConfig{}
	store := install.NewMetadataStore()

	if err := ReconcileProjectSkills(root, cfg, store, skillsDir); err != nil {
		t.Fatalf("ReconcileProjectSkills should not fail for missing dir: %v", err)
	}
}

func TestReconcileProjectSkills_NestedSkillSetsGroup(t *testing.T) {
	root := t.TempDir()
	skillsDir := filepath.Join(root, ".skillshare", "skills")

	// Create a nested skill: tools/my-skill
	skillPath := filepath.Join(skillsDir, "tools", "my-skill")
	if err := os.MkdirAll(skillPath, 0755); err != nil {
		t.Fatal(err)
	}

	cfg := &ProjectConfig{
		Targets: []ProjectTargetEntry{{Name: "claude"}},
	}
	store := install.NewMetadataStore()
	store.Set("my-skill", &install.MetadataEntry{
		Source: "github.com/user/repo",
		Group:  "tools",
	})

	if err := ReconcileProjectSkills(root, cfg, store, skillsDir); err != nil {
		t.Fatalf("ReconcileProjectSkills failed: %v", err)
	}

	// After reconcile, nested skills use full-path keys (e.g. "tools/my-skill").
	entry := store.Get("tools/my-skill")
	if entry == nil {
		t.Fatal("expected store to have 'tools/my-skill'")
	}
	if entry.Group != "tools" {
		t.Errorf("expected group 'tools', got %q", entry.Group)
	}
	// Legacy basename key should be removed after migration.
	if store.Has("my-skill") {
		t.Error("expected legacy basename key 'my-skill' to be removed")
	}
}

// Issue #157: reconcile should add newly installed skill to ProjectConfig.Skills
func TestReconcileProjectSkills_AddsToConfigSkills(t *testing.T) {
	root := t.TempDir()
	skillsDir := filepath.Join(root, ".skillshare", "skills")

	skillPath := filepath.Join(skillsDir, "new-skill")
	if err := os.MkdirAll(skillPath, 0755); err != nil {
		t.Fatal(err)
	}

	cfg := &ProjectConfig{
		Targets: []ProjectTargetEntry{{Name: "claude"}},
	}
	// Write initial config.yaml
	if err := cfg.Save(root); err != nil {
		t.Fatal(err)
	}

	store := install.NewMetadataStore()
	store.Set("new-skill", &install.MetadataEntry{Source: "github.com/user/repo"})

	if err := ReconcileProjectInstall(root, cfg, nil, store, skillsDir); err != nil {
		t.Fatalf("ReconcileProjectSkills failed: %v", err)
	}

	if len(cfg.Skills) != 1 {
		t.Fatalf("expected 1 config skill, got %d", len(cfg.Skills))
	}
	if cfg.Skills[0].Name != "new-skill" {
		t.Errorf("skill name = %q, want %q", cfg.Skills[0].Name, "new-skill")
	}
	if cfg.Skills[0].Source != "github.com/user/repo" {
		t.Errorf("skill source = %q, want %q", cfg.Skills[0].Source, "github.com/user/repo")
	}

	// Verify config.yaml on disk has the skill
	loaded, err := LoadProject(root)
	if err != nil {
		t.Fatalf("LoadProject failed: %v", err)
	}
	if len(loaded.Skills) != 1 {
		t.Fatalf("expected 1 skill in loaded config, got %d", len(loaded.Skills))
	}
}

// A skill an unpacked plugin bundle wrote is declared by the bundles: entry,
// not as a plain skill a teammate's install -p would fetch without its bundle.
func TestReconcileProjectSkills_SkipsBundleSkills(t *testing.T) {
	root := t.TempDir()
	skillsDir := filepath.Join(root, ".skillshare", "skills")
	if err := os.MkdirAll(filepath.Join(skillsDir, "aws-cdk"), 0755); err != nil {
		t.Fatal(err)
	}
	cfg := &ProjectConfig{Targets: []ProjectTargetEntry{{Name: "claude"}}}
	if err := cfg.Save(root); err != nil {
		t.Fatal(err)
	}
	store := install.NewMetadataStore()
	store.Set("aws-cdk", &install.MetadataEntry{Source: "github.com/aws/toolkit/plugins/aws-core/skills/aws-cdk", Bundle: "aws-core"})

	if err := ReconcileProjectSkills(root, cfg, store, skillsDir); err != nil {
		t.Fatalf("ReconcileProjectSkills failed: %v", err)
	}
	if len(cfg.Skills) != 0 {
		t.Fatalf("bundle skill declared in config skills: %+v", cfg.Skills)
	}
}

// Issue #157: reconcile should remove config skills whose folder was deleted
// after this machine installed them.
func TestReconcileProjectSkills_PrunesConfigSkills(t *testing.T) {
	root := t.TempDir()
	skillsDir := filepath.Join(root, ".skillshare", "skills")

	// Only "alive" exists on disk
	if err := os.MkdirAll(filepath.Join(skillsDir, "alive"), 0755); err != nil {
		t.Fatal(err)
	}

	cfg := &ProjectConfig{
		Targets: []ProjectTargetEntry{{Name: "claude"}},
		Skills: []SkillEntry{
			{Name: "alive", Source: "github.com/user/alive"},
			{Name: "gone", Source: "github.com/user/gone"},
		},
	}
	if err := cfg.Save(root); err != nil {
		t.Fatal(err)
	}

	store := install.NewMetadataStore()
	store.Set("alive", &install.MetadataEntry{Source: "github.com/user/alive"})
	store.Set("gone", &install.MetadataEntry{Source: "github.com/user/gone"})

	if err := ReconcileProjectSkills(root, cfg, store, skillsDir); err != nil {
		t.Fatalf("ReconcileProjectSkills failed: %v", err)
	}

	if len(cfg.Skills) != 1 {
		t.Fatalf("expected 1 config skill after prune, got %d", len(cfg.Skills))
	}
	if cfg.Skills[0].Name != "alive" {
		t.Errorf("remaining skill = %q, want %q", cfg.Skills[0].Name, "alive")
	}
}

func TestReconcileProjectSkills_PrunesStaleEntries(t *testing.T) {
	root := t.TempDir()
	skillsDir := filepath.Join(root, ".skillshare", "skills")

	// Create only one skill on disk
	skillPath := filepath.Join(skillsDir, "alive-skill")
	if err := os.MkdirAll(skillPath, 0755); err != nil {
		t.Fatal(err)
	}

	cfg := &ProjectConfig{
		Targets: []ProjectTargetEntry{{Name: "claude"}},
	}
	store := install.NewMetadataStore()
	store.Set("alive-skill", &install.MetadataEntry{Source: "github.com/user/alive"})
	store.Set("deleted-skill", &install.MetadataEntry{Source: "github.com/user/deleted"})

	if err := ReconcileProjectSkills(root, cfg, store, skillsDir); err != nil {
		t.Fatalf("ReconcileProjectSkills failed: %v", err)
	}

	names := store.List()
	if len(names) != 1 {
		t.Fatalf("expected 1 entry after prune, got %d: %v", len(names), names)
	}
	if !store.Has("alive-skill") {
		t.Error("expected alive-skill to survive prune")
	}
	if store.Has("deleted-skill") {
		t.Error("expected deleted-skill to be pruned")
	}
}

// TestReconcileProjectSkills_KeepsChangedDeclarationOnMove verifies that a
// gone record whose declaration now names another source is not moved to a
// copy of the old source, which would replace the user's declaration.
func TestReconcileProjectSkills_KeepsChangedDeclarationOnMove(t *testing.T) {
	root := t.TempDir()
	skillsDir := filepath.Join(root, ".skillshare", "skills")
	copyDir := filepath.Join(skillsDir, "new", "demo")
	if err := os.MkdirAll(copyDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(copyDir, "SKILL.md"), []byte("---\nname: demo\n---\n"), 0644); err != nil {
		t.Fatal(err)
	}
	hashes, err := install.ComputeFileHashes(copyDir)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &ProjectConfig{
		Targets: []ProjectTargetEntry{{Name: "claude"}},
		Skills:  []SkillEntry{{Name: "demo", Group: "old", Source: "github.com/user/b/demo"}},
	}
	store := install.NewMetadataStore()
	store.Set("old/demo", &install.MetadataEntry{Source: "github.com/user/a/demo", Group: "old", FileHashes: hashes})

	if err := ReconcileProjectSkills(root, cfg, store, skillsDir); err != nil {
		t.Fatal(err)
	}

	if got := store.Get("new/demo"); got != nil {
		t.Errorf("old source's record moved to the copy: %+v", got)
	}
}

// TestReconcileProjectSkills_FollowsMovedSkill verifies that a declared skill
// moved to another folder keeps its record in project mode.
func TestReconcileProjectSkills_FollowsMovedSkill(t *testing.T) {
	root := t.TempDir()
	skillsDir := filepath.Join(root, ".skillshare", "skills")
	moved := filepath.Join(skillsDir, "new", "demo")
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
	cfg := &ProjectConfig{
		Targets: []ProjectTargetEntry{{Name: "claude"}},
		Skills:  []SkillEntry{{Name: "demo", Group: "old", Source: "github.com/user/repo/demo"}},
	}
	store := install.NewMetadataStore()
	store.Set("old/demo", &install.MetadataEntry{Source: "github.com/user/repo/demo", Group: "old", FileHashes: hashes})
	store.SetInstalledTargets("old/demo", []string{"claude"})

	if err := ReconcileProjectSkills(root, cfg, store, skillsDir); err != nil {
		t.Fatal(err)
	}

	if got := store.Get("new/demo"); got == nil || got.Source != "github.com/user/repo/demo" {
		t.Errorf("moved skill entry = %+v, want the record under new/demo", got)
	}
	if got := store.InstalledTargets["new/demo"]; len(got) != 1 || got[0] != "claude" {
		t.Errorf("moved target override = %v, want [claude]", got)
	}
	if _, ok := store.InstalledTargets["old/demo"]; ok {
		t.Error("target override left at the old path")
	}
}

// TestReconcileProjectSkills_MovesGitignoreRule verifies that a moved skill's
// managed ignore rule moves with it, so the old path is not ignored forever.
// With a config.yaml that is not shared, nothing else would ignore the new path.
func TestReconcileProjectSkills_MovesGitignoreRule(t *testing.T) {
	root := t.TempDir()
	skillsDir := filepath.Join(root, ".skillshare", "skills")
	moved := filepath.Join(skillsDir, "new", "demo")
	if err := os.MkdirAll(moved, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(moved, "SKILL.md"), []byte("---\nname: demo\n---\n"), 0644); err != nil {
		t.Fatal(err)
	}
	gitignore := filepath.Join(root, ".skillshare", ".gitignore")
	if err := os.WriteFile(gitignore, []byte("# BEGIN SKILLSHARE MANAGED - DO NOT EDIT\n/config.yaml\nskills/old/demo/\n# END SKILLSHARE MANAGED\n"), 0644); err != nil {
		t.Fatal(err)
	}
	hashes, err := install.ComputeFileHashes(moved)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &ProjectConfig{
		Targets: []ProjectTargetEntry{{Name: "claude"}},
		Skills:  []SkillEntry{{Name: "demo", Group: "old", Source: "github.com/user/repo/demo"}},
	}
	store := install.NewMetadataStore()
	store.Set("old/demo", &install.MetadataEntry{Source: "github.com/user/repo/demo", Group: "old", FileHashes: hashes})

	if err := ReconcileProjectSkills(root, cfg, store, skillsDir); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(gitignore)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "skills/old/demo") || !strings.Contains(string(data), "skills/new/demo/") {
		t.Errorf(".gitignore = %q, want the rule moved from skills/old/demo to skills/new/demo", data)
	}
}

func TestReconcileProjectSkills_GroupedLegacyRepoWithoutGit(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".skillshare")
	skills := filepath.Join(dir, "skills")
	const name = "team/_repo"
	const source = "github.com/example/repo"
	if err := os.MkdirAll(filepath.Join(skills, name), 0755); err != nil {
		t.Fatal(err)
	}
	cfg := &ProjectConfig{
		Targets: []ProjectTargetEntry{{Name: "claude"}},
		Skills:  []SkillEntry{{Name: "_repo", Group: "team", Source: source, Tracked: true}},
	}
	if err := cfg.Save(root); err != nil {
		t.Fatal(err)
	}
	pin := strings.Repeat("a", 40)
	lock := &install.Lock{Skills: map[string]install.LockEntry{name: {Source: source, Commit: pin}}}
	if err := lock.Save(dir); err != nil {
		t.Fatal(err)
	}
	store := install.NewMetadataStore()
	// Migrated registry entries can still use a basename and a separate group.
	store.Set("_repo", &install.MetadataEntry{Group: "team", Source: source, Tracked: true})
	if err := store.Save(skills); err != nil {
		t.Fatal(err)
	}
	if err := ReconcileProjectSkills(root, cfg, store, skills); err != nil {
		t.Fatal(err)
	}
	saved, err := install.LoadMetadata(skills)
	if err != nil {
		t.Fatal(err)
	}
	if entry := saved.Get(name); entry == nil || !entry.Tracked || entry.Source != source || saved.Has("_repo") {
		t.Errorf("expected a tracked record under the full key, got %+v", saved.Entries)
	}
	loaded, err := LoadProject(root)
	if err != nil {
		t.Fatal(err)
	}
	// The legacy key and full path describe one declaration, not two.
	if len(loaded.Skills) != 1 {
		t.Errorf("expected exactly one declaration for %s, got %d: %+v", name, len(loaded.Skills), loaded.Skills)
	} else if skill := loaded.Skills[0]; skill.FullName() != name || skill.Source != source || !skill.Tracked {
		t.Errorf("unexpected grouped declaration: %+v", skill)
	}
	pins, err := install.LoadLock(dir)
	if err != nil {
		t.Fatal(err)
	}
	if pins.Skills[name].Commit != pin {
		t.Errorf("lost pin: %+v", pins.Skills)
	}
}

// TestReconcileProjectSkills_MovedSkillKeepsGroupAndPin follows a move made by
// skillmove: the record and the lock pin are re-keyed, then reconcile runs. The
// config entry must take the new group and the pin must keep the older commit.
func TestReconcileProjectSkills_MovedSkillKeepsGroupAndPin(t *testing.T) {
	root := t.TempDir()
	skillsDir := filepath.Join(root, ".skillshare", "skills")
	moved := filepath.Join(skillsDir, "grp", "demo")
	if err := os.MkdirAll(moved, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(moved, "SKILL.md"), []byte("---\nname: demo\n---\n"), 0644); err != nil {
		t.Fatal(err)
	}
	pinned := strings.Repeat("a", 40)
	installed := strings.Repeat("b", 40)
	dir := filepath.Join(root, ".skillshare")
	lock := &install.Lock{Skills: map[string]install.LockEntry{"demo": {Source: "github.com/user/repo/demo", Commit: pinned}}}
	if err := lock.Save(dir); err != nil {
		t.Fatal(err)
	}
	if err := install.MoveLockPins(dir, map[string]string{"demo": "grp/demo"}); err != nil {
		t.Fatal(err)
	}
	cfg := &ProjectConfig{
		Targets: []ProjectTargetEntry{{Name: "claude"}},
		Skills:  []SkillEntry{{Name: "demo", Source: "github.com/user/repo/demo"}},
	}
	store := install.NewMetadataStore()
	store.Set("demo", &install.MetadataEntry{Source: "github.com/user/repo/demo", Commit: installed})
	store.MovePath("demo", "grp/demo")

	if err := ReconcileProjectMove(root, cfg, store, skillsDir, map[string]string{"demo": "grp/demo"}); err != nil {
		t.Fatal(err)
	}

	if len(cfg.Skills) != 1 || cfg.Skills[0].Group != "grp" || cfg.Skills[0].Name != "demo" {
		t.Errorf("config skills = %+v, want one entry demo in group grp", cfg.Skills)
	}
	got, err := install.LoadLock(dir)
	if err != nil {
		t.Fatal(err)
	}
	if pin := got.Skills["grp/demo"]; pin.Commit != pinned {
		t.Errorf("pin = %+v, want the deliberately older commit kept", pin)
	}
	if _, stale := got.Skills["demo"]; stale {
		t.Error("the pin of the old path was left behind")
	}
}

// TestReconcileProjectSkills_HandMovedSkillKeepsPin verifies that adopting a
// copy moved with mv re-keys the lock pin instead of pinning the local commit.
func TestReconcileProjectSkills_HandMovedSkillKeepsPin(t *testing.T) {
	root := t.TempDir()
	skillsDir := filepath.Join(root, ".skillshare", "skills")
	moved := filepath.Join(skillsDir, "grp", "demo")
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
	pinned := strings.Repeat("a", 40)
	installed := strings.Repeat("b", 40)
	dir := filepath.Join(root, ".skillshare")
	lock := &install.Lock{Skills: map[string]install.LockEntry{"demo": {Source: "github.com/user/repo/demo", Commit: pinned}}}
	if err := lock.Save(dir); err != nil {
		t.Fatal(err)
	}
	cfg := &ProjectConfig{
		Targets: []ProjectTargetEntry{{Name: "claude"}},
		Skills:  []SkillEntry{{Name: "demo", Source: "github.com/user/repo/demo"}},
	}
	store := install.NewMetadataStore()
	store.Set("demo", &install.MetadataEntry{Source: "github.com/user/repo/demo", Commit: installed, FileHashes: hashes})

	if err := AdoptMovedProjectSkills(root, cfg, store, skillsDir); err != nil {
		t.Fatal(err)
	}

	got, err := install.LoadLock(dir)
	if err != nil {
		t.Fatal(err)
	}
	if pin := got.Skills["grp/demo"]; pin.Commit != pinned {
		t.Errorf("pin = %+v, want the shared commit kept under grp/demo", pin)
	}
	if _, stale := got.Skills["demo"]; stale {
		t.Error("the pin of the old path was left behind")
	}
}

func TestAdoptMovedProjectSkills_KeepsDestinationDeclaration(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, ".skillshare", "skills")
	dest := filepath.Join(source, "new", "demo")
	if err := os.MkdirAll(dest, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dest, "SKILL.md"), []byte("---\nname: demo\n---\n"), 0644); err != nil {
		t.Fatal(err)
	}
	hashes, err := install.ComputeFileHashes(dest)
	if err != nil {
		t.Fatal(err)
	}
	sourceURL := "github.com/user/repo/demo"
	declared := SkillEntry{Name: "demo", Source: sourceURL, Group: "new", Branch: "next"}
	cfg := &ProjectConfig{
		Targets: []ProjectTargetEntry{{Name: "claude"}},
		Skills:  []SkillEntry{{Name: "demo", Source: sourceURL, Group: "old"}, declared},
	}
	store := install.NewMetadataStore()
	store.Set("old/demo", &install.MetadataEntry{Source: sourceURL, Group: "old", FileHashes: hashes})

	if err := AdoptMovedProjectSkills(root, cfg, store, source); err != nil {
		t.Fatal(err)
	}
	if len(cfg.Skills) != 1 || cfg.Skills[0] != declared {
		t.Errorf("skills = %+v, want only the existing destination declaration %+v", cfg.Skills, declared)
	}
}

// TestReconcileProjectSkills_IgnoresMetadataFiles verifies that both install
// metadata files are kept out of Git, also in projects whose .gitignore
// predates the rule (#759).
func TestReconcileProjectSkills_IgnoresMetadataFiles(t *testing.T) {
	root := t.TempDir()
	skillshareDir := filepath.Join(root, ".skillshare")
	skillsDir := filepath.Join(skillshareDir, "skills")
	for _, dir := range []string{skillsDir, filepath.Join(skillshareDir, "agents")} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}

	if err := ReconcileProjectSkills(root, &ProjectConfig{}, install.NewMetadataStore(), skillsDir); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filepath.Join(skillshareDir, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	for _, rule := range []string{"skills/.metadata.json", "agents/.metadata.json"} {
		if !strings.Contains(string(data), rule+"\n") {
			t.Errorf(".gitignore = %q, want rule %q", data, rule)
		}
	}
}

// TestReconcileProjectSkills_IgnoresCustomSourceMetadata verifies that the
// metadata rule follows a skills source configured outside .skillshare/.
func TestReconcileProjectSkills_IgnoresCustomSourceMetadata(t *testing.T) {
	root := t.TempDir()
	skillsDir := filepath.Join(root, "vendor", "skills")
	if err := os.MkdirAll(skillsDir, 0755); err != nil {
		t.Fatal(err)
	}
	cfg := &ProjectConfig{Sources: ProjectSources{Skills: "vendor/skills"}}

	if err := ReconcileProjectSkills(root, cfg, install.NewMetadataStore(), skillsDir); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filepath.Join(root, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "vendor/skills/.metadata.json\n") {
		t.Errorf("project .gitignore = %q, want rule vendor/skills/.metadata.json", data)
	}
}

// Issue #858: a skill installed again from another source must not leave the
// old source in the committed config.
func TestReconcileProjectInstall_ConfigFollowsReinstalledSource(t *testing.T) {
	root := t.TempDir()
	skillsDir := filepath.Join(root, ".skillshare", "skills")
	if err := os.MkdirAll(filepath.Join(skillsDir, "my-skill"), 0755); err != nil {
		t.Fatal(err)
	}
	cfg := &ProjectConfig{
		Targets: []ProjectTargetEntry{{Name: "claude"}},
		Skills:  []SkillEntry{{Name: "my-skill", Source: "old.example.com/team/skills/my-skill"}},
	}
	before := install.NewMetadataStore()
	before.Set("my-skill", &install.MetadataEntry{Source: "old.example.com/team/skills/my-skill"})
	store := install.NewMetadataStore()
	store.Set("my-skill", &install.MetadataEntry{Source: "new.example.com/team/skills/my-skill", Branch: "main"})

	if err := ReconcileProjectInstall(root, cfg, before, store, skillsDir); err != nil {
		t.Fatalf("ReconcileProjectInstall failed: %v", err)
	}

	loaded, err := LoadProject(root)
	if err != nil {
		t.Fatal(err)
	}
	want := SkillEntry{Name: "my-skill", Source: "new.example.com/team/skills/my-skill", Branch: "main"}
	if len(loaded.Skills) != 1 || loaded.Skills[0] != want {
		t.Errorf("config skills = %+v, want [%+v]", loaded.Skills, want)
	}
}

// The committed files get no login, whether the skill is new, comes from
// another source now, or was installed again with another login. An entry that
// an older release wrote with one stays: teammates may install with it.
func TestReconcileProjectInstall_WritesNoLogin(t *testing.T) {
	const clean, login, renewed = "https://example.com/o/r.git/x", "https://user:s3cret@example.com/o/r.git/x", "https://user:renewed@example.com/o/r.git/x"
	const sha = "8f14e45fceea167a5a36dedd4bea2543ce848564"
	for name, tt := range map[string]struct{ declared, was, now, want string }{
		"new":                {now: login, want: clean},
		"from elsewhere":     {declared: "https://example.com/o/old.git/x", was: "https://example.com/o/old.git/x", now: login, want: clean},
		"another login":      {declared: login, was: login, now: renewed, want: clean},
		"written before":     {declared: login, was: login, now: login, want: login},
		"on a fresh clone":   {declared: login, now: login, want: login},
		"taken out by hand":  {declared: clean, was: login, now: login, want: clean},
		"login added to one": {declared: clean, was: clean, now: login, want: clean},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			skillsDir := filepath.Join(root, ".skillshare", "skills")
			if err := os.MkdirAll(filepath.Join(skillsDir, "x"), 0755); err != nil {
				t.Fatal(err)
			}
			cfg := &ProjectConfig{Targets: []ProjectTargetEntry{{Name: "claude"}}}
			before := install.NewMetadataStore()
			if tt.declared != "" {
				cfg.Skills = []SkillEntry{{Name: "x", Source: tt.declared}}
				if tt.was != "" {
					before.Set("x", &install.MetadataEntry{Source: tt.was, Commit: sha})
				}
				old := install.Lock{Skills: map[string]install.LockEntry{"x": {Source: cmp.Or(tt.was, tt.declared), Commit: sha}}}
				if err := old.Save(filepath.Join(root, ".skillshare")); err != nil {
					t.Fatal(err)
				}
			}
			if err := cfg.Save(root); err != nil {
				t.Fatal(err)
			}
			store := install.NewMetadataStore()
			store.Set("x", &install.MetadataEntry{Source: tt.now, Commit: sha})

			for range 2 { // the second run must not change it back
				if err := ReconcileProjectInstall(root, cfg, before, store, skillsDir, "x"); err != nil {
					t.Fatal(err)
				}
				before = store
			}
			loaded, err := LoadProject(root)
			if err != nil {
				t.Fatal(err)
			}
			if len(loaded.Skills) != 1 || loaded.Skills[0].Source != tt.want {
				t.Errorf("config skills = %+v, want one from %q", loaded.Skills, tt.want)
			}
			lock, err := install.LoadLock(filepath.Join(root, ".skillshare"))
			if err != nil {
				t.Fatal(err)
			}
			if got, want := lock.Skills["x"], (install.LockEntry{Source: tt.want, Commit: sha}); got != want {
				t.Errorf("pin = %+v, want %+v", got, want)
			}
			if got := store.GetExact("x").Source; got != tt.now {
				t.Errorf("recorded source = %q, want it as typed: updates need the login", got)
			}
		})
	}
}

// Taking the login out of config.yaml by hand does not lose the pin of a
// teammate who is ahead of this copy.
func TestReconcileProjectInstall_KeepsNewerPinWithoutItsLogin(t *testing.T) {
	const clean, login = "https://example.com/o/r.git/x", "https://user:s3cret@example.com/o/r.git/x"
	here, ahead := strings.Repeat("a", 40), strings.Repeat("b", 40)
	root := t.TempDir()
	projDir := filepath.Join(root, ".skillshare")
	skillsDir := filepath.Join(projDir, "skills")
	if err := os.MkdirAll(filepath.Join(skillsDir, "x"), 0755); err != nil {
		t.Fatal(err)
	}
	cfg := &ProjectConfig{Targets: []ProjectTargetEntry{{Name: "claude"}}, Skills: []SkillEntry{{Name: "x", Source: clean}}}
	if err := cfg.Save(root); err != nil {
		t.Fatal(err)
	}
	old := install.Lock{Skills: map[string]install.LockEntry{"x": {Source: login, Commit: ahead}}}
	if err := old.Save(projDir); err != nil {
		t.Fatal(err)
	}
	store := install.NewMetadataStore()
	store.Set("x", &install.MetadataEntry{Source: login, Commit: here})

	if err := ReconcileProjectInstall(root, cfg, store, store, skillsDir); err != nil {
		t.Fatal(err)
	}
	lock, err := install.LoadLock(projDir)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := lock.Skills["x"], (install.LockEntry{Source: clean, Commit: ahead}); got != want {
		t.Errorf("pin = %+v, want %+v", got, want)
	}
}

// Regression for #862: when an update rewrites a record whose source did not
// parse back, the config entry that declared that source follows it. A
// declaration a teammate changed, and a record that only changed its spelling,
// stay as they are.
func TestFollowRepairedSources(t *testing.T) {
	const old, repaired = "file:///srv/skills/x", "file:///srv/skills//x"
	for _, tt := range []struct {
		name     string
		declared string
		was      install.MetadataEntry
		now      string
		want     string
	}{
		{"declares the old record", old, install.MetadataEntry{Source: old, RepoURL: "file:///srv/skills", Subdir: "x"}, repaired, repaired},
		{"declares it without the login", "https://gitlab.com/o/r/x", install.MetadataEntry{Source: "https://u:s3cret@gitlab.com/o/r/x", RepoURL: "https://u:s3cret@gitlab.com/o/r.git", Subdir: "x"}, "https://u:s3cret@gitlab.com/o/r.git/x", "https://gitlab.com/o/r.git/x"},
		{"changed by a teammate", "other/repo/x", install.MetadataEntry{Source: old, RepoURL: "file:///srv/skills", Subdir: "x"}, repaired, "other/repo/x"},
		{"record respelled by a batch update", "org/skills/x", install.MetadataEntry{Source: "org/skills/x", RepoURL: "https://github.com/org/skills.git", Subdir: "x"}, "https://github.com/org/skills.git/x", "org/skills/x"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			cfg := &ProjectConfig{
				Targets: []ProjectTargetEntry{{Name: "claude"}},
				Skills:  []SkillEntry{{Name: "x", Source: tt.declared}},
			}
			before := install.NewMetadataStore()
			before.Set("x", &tt.was)
			store := install.NewMetadataStore()
			store.Set("x", &install.MetadataEntry{Source: tt.now, RepoURL: tt.was.RepoURL, Subdir: "x"})

			if err := FollowRepairedSources(root, cfg, before, store, install.ParseOptions{}); err != nil {
				t.Fatalf("FollowRepairedSources: %v", err)
			}
			if got := cfg.Skills[0].Source; got != tt.want {
				t.Errorf("config source = %q, want %q", got, tt.want)
			}
		})
	}
}

// A teammate's change to config.yaml must survive an install of another skill
// on a machine whose copy still comes from the old source.
func TestReconcileProjectInstall_KeepsDeclarationOfUntouchedSkill(t *testing.T) {
	root := t.TempDir()
	skillsDir := filepath.Join(root, ".skillshare", "skills")
	if err := os.MkdirAll(filepath.Join(skillsDir, "my-skill"), 0755); err != nil {
		t.Fatal(err)
	}
	cfg := &ProjectConfig{
		Targets: []ProjectTargetEntry{{Name: "claude"}},
		Skills:  []SkillEntry{{Name: "my-skill", Source: "new.example.com/team/skills/my-skill"}},
	}
	store := install.NewMetadataStore()
	store.Set("my-skill", &install.MetadataEntry{Source: "old.example.com/team/skills/my-skill"})

	if err := ReconcileProjectInstall(root, cfg, store, store, skillsDir); err != nil {
		t.Fatalf("ReconcileProjectInstall failed: %v", err)
	}

	if got := cfg.Skills[0].Source; got != "new.example.com/team/skills/my-skill" {
		t.Errorf("config source = %q, want the declared one kept", got)
	}
}

// An uninstalled skill must leave the config and the lockfile, or the next
// `install -p` brings it back; a group folder covers the skills below it.
func TestForgetProjectSkills_DropsEntriesAndPins(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".skillshare")
	cfg := &ProjectConfig{
		Targets: []ProjectTargetEntry{{Name: "claude"}},
		Skills: []SkillEntry{
			{Name: "gone", Source: "example.com/r/gone"},
			{Name: "gone-too", Source: "example.com/r/gone-too"},
			{Name: "a", Group: "grp", Source: "example.com/r/a"},
			{Name: "gone", Kind: "agent", Source: "example.com/r/agents/gone.md"},
		},
	}
	if err := cfg.Save(root); err != nil {
		t.Fatal(err)
	}
	lock := &install.Lock{Skills: map[string]install.LockEntry{
		"gone":     {Source: "example.com/r/gone", Commit: "c1"},
		"gone-too": {Source: "example.com/r/gone-too", Commit: "c2"},
		"grp/a":    {Source: "example.com/r/a", Commit: "c3"},
	}}
	if err := lock.Save(dir); err != nil {
		t.Fatal(err)
	}

	if err := ForgetProjectSkills(root, cfg, []string{"gone", "grp"}, nil); err != nil {
		t.Fatalf("ForgetProjectSkills failed: %v", err)
	}

	loaded, err := LoadProject(root)
	if err != nil {
		t.Fatal(err)
	}
	var kept []string
	for _, s := range loaded.Skills {
		kept = append(kept, s.EffectiveKind()+":"+s.FullName())
	}
	if got, want := strings.Join(kept, " "), "skill:gone-too agent:gone"; got != want {
		t.Errorf("config skills = %q, want %q", got, want)
	}
	pins, err := install.LoadLock(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := pins.Skills["gone-too"]; !ok || len(pins.Skills) != 1 {
		t.Errorf("lock pins = %v, want only gone-too", pins.Skills)
	}
}

// On a fresh clone the config declares skills this machine has not installed
// yet. Reconciling after another install must keep them for `install -p`.
func TestReconcileProjectSkills_KeepsDeclaredSkillsNotInstalledHere(t *testing.T) {
	root := t.TempDir()
	skillsDir := filepath.Join(root, ".skillshare", "skills")
	if err := os.MkdirAll(filepath.Join(skillsDir, "added"), 0755); err != nil {
		t.Fatal(err)
	}
	cfg := &ProjectConfig{
		Targets: []ProjectTargetEntry{{Name: "claude"}},
		Skills:  []SkillEntry{{Name: "pending", Source: "github.com/user/pending"}},
	}
	store := install.NewMetadataStore()
	store.Set("added", &install.MetadataEntry{Source: "github.com/user/added"})

	if err := ReconcileProjectInstall(root, cfg, nil, store, skillsDir); err != nil {
		t.Fatalf("ReconcileProjectSkills failed: %v", err)
	}

	if len(cfg.Skills) != 2 || cfg.Skills[0].Name != "pending" {
		t.Errorf("config skills = %+v, want pending kept and added appended", cfg.Skills)
	}
}

// Another command can pin a skill while this one runs, such as a move of a copy
// that is behind its pin. That pin is not this command's to change.
func TestTrackProjectLock_KeepsAPinWrittenMeanwhile(t *testing.T) {
	root, source := t.TempDir(), t.TempDir()
	lockDir := projectdir.Resolve(root)
	if err := os.MkdirAll(lockDir, 0o755); err != nil {
		t.Fatal(err)
	}
	store := install.NewMetadataStore()
	store.Set("grp/behind", &install.MetadataEntry{Source: "github.com/a/b/behind", Commit: "v1"})
	if err := store.Save(source); err != nil {
		t.Fatal(err)
	}
	done := TrackProjectLock(root, &ProjectConfig{}, source)
	pin := install.LockEntry{Source: "github.com/a/b/behind", Commit: "v2"}
	if err := (&install.Lock{Skills: map[string]install.LockEntry{"grp/behind": pin}}).Save(lockDir); err != nil {
		t.Fatal(err)
	}
	if err := done(&ProjectConfig{Skills: []SkillEntry{{Name: "behind", Group: "grp", Source: pin.Source}}}); err != nil {
		t.Fatal(err)
	}
	if lock, err := install.LoadLock(lockDir); err != nil || lock.Skills["grp/behind"] != pin {
		t.Errorf("lock = %+v (%v), want %+v", lock, err, pin)
	}
}

// A skill that the config does not declare stays out of it when a command moves
// or removes another one. The command's own skill keeps its entry.
func TestReconcileProject_LeavesUndeclaredSkillsOut(t *testing.T) {
	for name, tt := range map[string]struct {
		run  func(root string, cfg *ProjectConfig, store *install.MetadataStore, dir string) error
		want []string
	}{
		"uninstall": {func(root string, cfg *ProjectConfig, store *install.MetadataStore, dir string) error {
			return ReconcileProjectSkills(root, cfg, store, dir)
		}, []string{"declared"}},
		"restore": {func(root string, cfg *ProjectConfig, store *install.MetadataStore, dir string) error {
			return ReconcileProjectSkills(root, cfg, store, dir, "tools")
		}, []string{"declared", "tools/left"}},
		"move declared": {func(root string, cfg *ProjectConfig, store *install.MetadataStore, dir string) error {
			return moveInProject(t, root, cfg, store, dir, "declared", "new/declared")
		}, []string{"new/declared"}},
		"move undeclared": {func(root string, cfg *ProjectConfig, store *install.MetadataStore, dir string) error {
			return moveInProject(t, root, cfg, store, dir, "tools/left", "new/left")
		}, []string{"declared"}},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			dir := filepath.Join(root, ".skillshare", "skills")
			store := install.NewMetadataStore()
			for _, path := range []string{"declared", "tools/left"} {
				if err := os.MkdirAll(filepath.Join(dir, path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, path, "SKILL.md"), []byte("# x"), 0o644); err != nil {
					t.Fatal(err)
				}
				entry := &install.MetadataEntry{Source: "github.com/acme/" + path}
				if d := filepath.Dir(path); d != "." {
					entry.Group = d
				}
				store.Set(path, entry)
			}
			cfg := &ProjectConfig{Skills: []SkillEntry{{Name: "declared", Source: "github.com/acme/declared"}}}
			if err := tt.run(root, cfg, store, dir); err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, s := range cfg.Skills {
				got = append(got, s.FullName())
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("declared = %v, want %v", got, tt.want)
			}
		})
	}
}

func moveInProject(t *testing.T, root string, cfg *ProjectConfig, store *install.MetadataStore, dir, from, to string) error {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, to)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(dir, from), filepath.Join(dir, to)); err != nil {
		t.Fatal(err)
	}
	entry := store.Get(from)
	store.Remove(from)
	entry.Group = filepath.Dir(to)
	store.Set(to, entry)
	return ReconcileProjectMove(root, cfg, store, dir, map[string]string{from: to})
}

func TestUndeclaredProjectSkills_OnlyInstalledOnes(t *testing.T) {
	dir := t.TempDir()
	store := install.NewMetadataStore()
	store.Set("here", &install.MetadataEntry{Source: "github.com/acme/here"})
	store.Set("gone", &install.MetadataEntry{Source: "github.com/acme/gone"})
	if err := os.Mkdir(filepath.Join(dir, "here"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := UndeclaredProjectSkills(dir, &ProjectConfig{}, store, dir); !slices.Equal(got, []string{"here"}) {
		t.Errorf("undeclared = %v, want only the skill that is there", got)
	}
}

// A teammate may take a skill out of the config that this machine never managed
// to install; its record must not put it back.
func TestReconcileProjectSkills_NotInstalled(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, ".skillshare", "skills")
	if err := os.MkdirAll(source, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := &ProjectConfig{Skills: []SkillEntry{{Name: "offline", Source: "https://example.com/offline"}}}
	store := install.NewMetadataStore()
	for _, name := range []string{"offline", "dropped"} {
		store.Set(name, &install.MetadataEntry{Source: "https://example.com/" + name, NotInstalled: true})
	}

	if err := ReconcileProjectSkills(root, cfg, store, source); err != nil {
		t.Fatal(err)
	}

	if len(cfg.Skills) != 1 || cfg.Skills[0].Name != "offline" || !slices.Equal(store.List(), []string{"offline"}) {
		t.Errorf("config = %+v, records = %v; want only offline", cfg.Skills, store.List())
	}
}

func TestAdoptMovedProjectSkills_ClearsNotInstalled(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, ".skillshare", "skills")
	if err := os.MkdirAll(filepath.Join(source, "back"), 0o755); err != nil {
		t.Fatal(err)
	}
	store := install.NewMetadataStore()
	store.Set("back", &install.MetadataEntry{Source: "https://example.com/back", NotInstalled: true})

	if err := AdoptMovedProjectSkills(root, &ProjectConfig{}, store, source); err != nil {
		t.Fatal(err)
	}

	if entry := install.LoadMetadataOrNew(source).Get("back"); entry == nil || entry.NotInstalled {
		t.Errorf("back = %+v, want a record without a mark", entry)
	}
}

func TestForgetProjectSkills_RecordLeavesSkillsBelow(t *testing.T) {
	root := t.TempDir()
	cfg := &ProjectConfig{Skills: []SkillEntry{
		{Name: "web", Source: "example.com/r/web"},
		{Name: "kid", Group: "web", Source: "example.com/r/kid"},
	}}
	if err := ForgetProjectSkills(root, cfg, nil, []string{"web"}); err != nil {
		t.Fatal(err)
	}
	if len(cfg.Skills) != 1 || cfg.Skills[0].FullName() != "web/kid" {
		t.Errorf("config = %+v, want web/kid", cfg.Skills)
	}
}
