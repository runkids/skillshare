package install

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestMigrateMetadata_FromSidecars verifies that a skill dir with a .skillshare-meta.json
// sidecar is migrated: entry appears in store, old sidecar removed, .metadata.json created.
func TestMigrateMetadata_FromSidecars(t *testing.T) {
	dir := t.TempDir()

	// Create skill dir with SKILL.md and sidecar
	skillDir := filepath.Join(dir, "my-skill")
	if err := os.MkdirAll(skillDir, 0755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("---\nname: my-skill\n---\n# Content"), 0644)

	meta := &SkillMeta{
		Source:      "github.com/user/repo",
		Type:        "github",
		RepoURL:     "https://github.com/user/repo",
		InstalledAt: time.Now(),
		FileHashes:  map[string]string{"SKILL.md": "sha256:abc123"},
	}
	writeSkillMetaSidecar(t, skillDir, meta)

	store, err := LoadMetadataWithMigration(dir, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Entry should be present
	entry := store.Get("my-skill")
	if entry == nil {
		t.Fatal("expected entry 'my-skill' in store")
	}
	if entry.Source != "github.com/user/repo" {
		t.Errorf("Source = %q, want %q", entry.Source, "github.com/user/repo")
	}
	if entry.RepoURL != "https://github.com/user/repo" {
		t.Errorf("RepoURL = %q, want %q", entry.RepoURL, "https://github.com/user/repo")
	}
	if len(entry.FileHashes) == 0 {
		t.Error("expected FileHashes to be populated")
	}

	// Old sidecar should be removed
	sidecarPath := filepath.Join(skillDir, MetaFileName)
	if _, err := os.Stat(sidecarPath); err == nil {
		t.Error("expected old sidecar to be removed")
	}

	// .metadata.json should exist
	if _, err := os.Stat(filepath.Join(dir, MetadataFileName)); err != nil {
		t.Errorf(".metadata.json not created: %v", err)
	}
}

// TestMigrateMetadata_FromRegistry verifies that registry.yaml entries are migrated
// and the old registry.yaml is removed.
func TestMigrateMetadata_FromRegistry(t *testing.T) {
	dir := t.TempDir()

	// Create skill dir (no sidecar)
	skillDir := filepath.Join(dir, "team-skill")
	if err := os.MkdirAll(skillDir, 0755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("---\nname: team-skill\n---\n"), 0644)

	// Write registry.yaml
	registryYAML := `skills:
  - name: team-skill
    source: github.com/org/repo
    tracked: true
    branch: main
`
	os.WriteFile(filepath.Join(dir, "registry.yaml"), []byte(registryYAML), 0644)

	store, err := LoadMetadataWithMigration(dir, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	entry := store.Get("team-skill")
	if entry == nil {
		t.Fatal("expected entry 'team-skill' in store")
	}
	if entry.Source != "github.com/org/repo" {
		t.Errorf("Source = %q, want %q", entry.Source, "github.com/org/repo")
	}
	if !entry.Tracked {
		t.Error("expected Tracked = true")
	}
	if entry.Branch != "main" {
		t.Errorf("Branch = %q, want %q", entry.Branch, "main")
	}

	// Old registry.yaml should be removed
	if _, err := os.Stat(filepath.Join(dir, "registry.yaml")); err == nil {
		t.Error("expected old registry.yaml to be removed")
	}
}

// TestMigrateMetadata_MergesRegistryAndSidecar verifies that registry fields (group, branch)
// and sidecar fields (repo_url, file_hashes) are merged into a single entry.
func TestMigrateMetadata_DropsOSMetadataHashes(t *testing.T) {
	dir := t.TempDir()
	skillDir := filepath.Join(dir, "my-skill")
	if err := os.MkdirAll(skillDir, 0755); err != nil {
		t.Fatal(err)
	}
	writeSkillMetaSidecar(t, skillDir, &SkillMeta{
		Source:     "github.com/user/repo",
		RepoURL:    "https://github.com/user/repo",
		FileHashes: map[string]string{"SKILL.md": "sha256:a", "assets/.DS_Store": "sha256:b"},
	})

	store, err := LoadMetadataWithMigration(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if got := store.Get("my-skill").FileHashes; len(got) != 1 {
		t.Errorf("FileHashes = %v, want only SKILL.md", got)
	}
}

func TestMigrateMetadata_MergesRegistryAndSidecar(t *testing.T) {
	dir := t.TempDir()

	// Registry has group + branch
	registryYAML := `skills:
  - name: review
    source: github.com/org/tools
    group: frontend
    branch: develop
`
	os.WriteFile(filepath.Join(dir, "registry.yaml"), []byte(registryYAML), 0644)

	// Sidecar has repo_url + file_hashes (inside group/name subdir)
	skillDir := filepath.Join(dir, "review")
	if err := os.MkdirAll(skillDir, 0755); err != nil {
		t.Fatal(err)
	}
	meta := &SkillMeta{
		Source:     "github.com/org/tools",
		Type:       "github",
		RepoURL:    "https://github.com/org/tools",
		FileHashes: map[string]string{"SKILL.md": "sha256:def456"},
	}
	writeSkillMetaSidecar(t, skillDir, meta)

	store, err := LoadMetadataWithMigration(dir, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	entry := store.Get("review")
	if entry == nil {
		t.Fatal("expected entry 'review' in store")
	}
	// From registry
	if entry.Group != "frontend" {
		t.Errorf("Group = %q, want %q", entry.Group, "frontend")
	}
	if entry.Branch != "develop" {
		t.Errorf("Branch = %q, want %q", entry.Branch, "develop")
	}
	// From sidecar
	if entry.RepoURL != "https://github.com/org/tools" {
		t.Errorf("RepoURL = %q, want %q", entry.RepoURL, "https://github.com/org/tools")
	}
	if len(entry.FileHashes) == 0 {
		t.Error("expected FileHashes to be populated from sidecar")
	}
}

// TestMigrateMetadata_Idempotent verifies that when .metadata.json already exists,
// it is loaded as-is without any migration being attempted.
func TestMigrateMetadata_Idempotent(t *testing.T) {
	dir := t.TempDir()

	// Pre-create .metadata.json with known content
	existing := NewMetadataStore()
	existing.Set("pre-existing", &MetadataEntry{
		Source: "github.com/user/existing",
		Kind:   "skill",
	})
	if err := existing.Save(dir); err != nil {
		t.Fatal(err)
	}

	// Also write a registry.yaml that should NOT be processed
	registryYAML := `skills:
  - name: new-skill
    source: github.com/user/new
`
	os.WriteFile(filepath.Join(dir, "registry.yaml"), []byte(registryYAML), 0644)

	store, err := LoadMetadataWithMigration(dir, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should have the pre-existing entry
	if !store.Has("pre-existing") {
		t.Error("expected 'pre-existing' entry from .metadata.json")
	}
	// Should NOT have new-skill (migration was skipped)
	if store.Has("new-skill") {
		t.Error("migration should have been skipped — new-skill should not appear")
	}
	// registry.yaml should still exist (was not cleaned up)
	if _, err := os.Stat(filepath.Join(dir, "registry.yaml")); err != nil {
		t.Error("expected registry.yaml to still exist when migration was skipped")
	}
}

// TestMigrateMetadata_AgentSidecars verifies that agent sidecar files
// (reviewer.skillshare-meta.json) are migrated with Kind="agent".
func TestMigrateMetadata_AgentSidecars(t *testing.T) {
	dir := t.TempDir()

	// Create reviewer.md (the agent file) and reviewer.skillshare-meta.json (sidecar)
	os.WriteFile(filepath.Join(dir, "reviewer.md"), []byte("# Reviewer Agent"), 0644)

	meta := &SkillMeta{
		Source:      "github.com/org/agents",
		Type:        "github",
		RepoURL:     "https://github.com/org/agents",
		InstalledAt: time.Now(),
		Version:     "abc123",
	}
	sidecarPath := filepath.Join(dir, "reviewer"+".skillshare-meta.json")
	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sidecarPath, data, 0644); err != nil {
		t.Fatal(err)
	}

	store, err := LoadMetadataWithMigration(dir, "agent")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	entry := store.Get("reviewer")
	if entry == nil {
		t.Fatal("expected entry 'reviewer' in store")
	}
	if entry.Kind != "agent" {
		t.Errorf("Kind = %q, want %q", entry.Kind, "agent")
	}
	if entry.RepoURL != "https://github.com/org/agents" {
		t.Errorf("RepoURL = %q, want %q", entry.RepoURL, "https://github.com/org/agents")
	}
	if entry.Version != "abc123" {
		t.Errorf("Version = %q, want %q", entry.Version, "abc123")
	}

	// Old sidecar should be removed
	if _, err := os.Stat(sidecarPath); err == nil {
		t.Error("expected agent sidecar to be removed after migration")
	}

	// .metadata.json should exist
	if _, err := os.Stat(filepath.Join(dir, MetadataFileName)); err != nil {
		t.Errorf(".metadata.json not created: %v", err)
	}
}

// TestMigrateMetadata_EmptyDir verifies that an empty dir returns an empty store without error.
func TestMigrateMetadata_EmptyDir(t *testing.T) {
	dir := t.TempDir()

	store, err := LoadMetadataWithMigration(dir, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(store.Entries) != 0 {
		t.Errorf("expected empty store, got %d entries", len(store.Entries))
	}

	// .metadata.json should NOT be created when nothing was migrated
	if _, err := os.Stat(filepath.Join(dir, MetadataFileName)); err == nil {
		t.Error("expected .metadata.json to not be created for empty dir")
	}
}

// writeSkillMetaSidecar is a test helper that writes a .skillshare-meta.json sidecar
// inside the given skill directory.
func writeSkillMetaSidecar(t *testing.T, skillDir string, meta *SkillMeta) {
	t.Helper()
	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		t.Fatalf("marshal SkillMeta: %v", err)
	}
	path := filepath.Join(skillDir, MetaFileName)
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatalf("write sidecar: %v", err)
	}
}

// Regression for #1973: a sidecar committed in a tracked repo belongs to the
// repo's author. Loading the metadata deleted it, and the uncommitted change
// blocked every update.
func TestLoadMetadata_LeavesTrackedReposAlone(t *testing.T) {
	for name, load := range map[string]func(dir string) (*MetadataStore, error){
		"migration": func(dir string) (*MetadataStore, error) { return LoadMetadataWithMigration(dir, "") },
		"load":      LoadMetadata,
		"agents":    func(dir string) (*MetadataStore, error) { return LoadMetadataWithMigration(dir, MetadataKindAgent) },
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			kept := []string{
				filepath.Join(dir, "_team", "frontend", "audit", MetaFileName),
				filepath.Join(dir, "group", "_team", "audit", MetaFileName),
				filepath.Join(dir, "_team", "agents", "reviewer"+MetaFileName),
			}
			// Old versions left a .git in some ordinary skills, too.
			moved := []string{
				filepath.Join(dir, "group", "legacy", MetaFileName),
				filepath.Join(dir, "cloned", MetaFileName),
			}
			for _, path := range append(moved, kept...) {
				if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(`{"source":"github.com/o/r","type":"github"}`), 0644); err != nil {
					t.Fatal(err)
				}
			}
			for _, repo := range []string{"_team", filepath.Join("group", "_team"), "cloned"} {
				if err := os.MkdirAll(filepath.Join(dir, repo, ".git"), 0755); err != nil {
					t.Fatal(err)
				}
			}

			store, err := load(dir)
			if err != nil {
				t.Fatal(err)
			}
			for _, path := range kept {
				if _, err := os.Stat(path); err != nil {
					t.Errorf("removed a file of a tracked repo: %v", err)
				}
			}
			if name == "agents" { // skill sidecars are not its business
				return
			}
			if store.Get("group/legacy") == nil || store.Get("cloned") == nil || len(store.Entries) != 2 {
				t.Errorf("entries = %v, want only the two ordinary skills", store.Entries)
			}
			for _, path := range moved {
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Errorf("the sidecar of an ordinary skill should have been moved: %v", err)
				}
			}
		})
	}
}

// Regression for #1718: sync, status and doctor read the metadata without
// migrating. The first of them wrote .metadata.json for the sidecars it found,
// and from then on nothing read registry.yaml.
func TestMigrateMetadata_RegistryAfterAnotherLoad(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "skills")
	if err := os.MkdirAll(filepath.Join(dir, "pdf"), 0755); err != nil {
		t.Fatal(err)
	}
	writeSkillMetaSidecar(t, filepath.Join(dir, "pdf"), &SkillMeta{Source: "github.com/o/pdf", Type: "github"})
	registry := filepath.Join(parent, "registry.yaml")
	if err := os.WriteFile(registry, []byte("skills:\n  - name: _team\n    source: github.com/o/team\n    tracked: true\n    branch: dev\n"), 0644); err != nil {
		t.Fatal(err)
	}

	for range 2 {
		if _, err := LoadMetadata(dir); err != nil {
			t.Fatal(err)
		}
	}
	store, err := LoadMetadataWithMigration(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if e := store.Get("_team"); e == nil || !e.Tracked || e.Branch != "dev" {
		t.Errorf("tracked repo of registry.yaml = %+v, want it migrated", e)
	}
	if store.Get("pdf") == nil {
		t.Error("the sidecar's record is gone")
	}
	if _, err := os.Stat(registry); !os.IsNotExist(err) {
		t.Errorf("registry.yaml is still there: %v", err)
	}

	// A record removed afterwards stays removed, also when an old file returns.
	store.Remove("_team")
	if err := store.Save(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(registry, []byte("skills:\n  - name: _team\n    source: github.com/o/team\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if store, err = LoadMetadataWithMigration(dir, ""); err != nil || store.Get("_team") != nil {
		t.Errorf("removed record came back (%v)", err)
	}
}

// Only a registry.yaml whose entries were migrated is skillshare's to remove.
// Any other file of that name beside or above the skills is the user's (#1974).
func TestMigrateMetadata_KeepsForeignRegistry(t *testing.T) {
	const old = "skills:\n  - name: pdf\n    source: github.com/user/repo\n"
	for _, tt := range []struct {
		name, parent, own string
		keepParent        bool
	}{
		{"another tool's file", "registry: ghcr.io\nmirrors: [a, b]\n", "", true},
		{"not YAML", "\tnotes: [", "", true},
		{"only agents, read for skills", "skills:\n  - name: tutor\n    kind: agent\n    source: github.com/user/agents\n", "", true},
		{"foreign file above a migrated one", "registry: ghcr.io\n", old, true},
		{"migrated from the parent", old, "", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			parent := t.TempDir()
			dir := filepath.Join(parent, "skills")
			if err := os.MkdirAll(dir, 0755); err != nil {
				t.Fatal(err)
			}
			for path, text := range map[string]string{filepath.Join(parent, "registry.yaml"): tt.parent, filepath.Join(dir, "registry.yaml"): tt.own} {
				if text == "" {
					continue
				}
				if err := os.WriteFile(path, []byte(text), 0644); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := LoadMetadataWithMigration(dir, MetadataKindSkill); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(filepath.Join(parent, "registry.yaml"))
			if tt.keepParent && string(got) != tt.parent {
				t.Errorf("the user's registry.yaml = %q (%v), want it unchanged", got, err)
			}
			if !tt.keepParent && !os.IsNotExist(err) {
				t.Errorf("the migrated registry.yaml is still there: %v", err)
			}
			if _, err := os.Stat(filepath.Join(dir, "registry.yaml")); tt.own != "" && !os.IsNotExist(err) {
				t.Errorf("the migrated registry.yaml in the source is still there: %v", err)
			}
		})
	}
}

// The skills and agents folders can share one registry.yaml. Loading the agents
// must not delete it before the skill records in it were read.
func TestMigrateMetadata_PendingAgentsKeepSkillRecords(t *testing.T) {
	parent := t.TempDir()
	skills, agents := filepath.Join(parent, "skills"), filepath.Join(parent, "agents")
	for _, dir := range []string{skills, agents} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(agents, "tutor"+MetaFileName), []byte(`{"source":"github.com/o/agents","type":"github"}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(parent, "registry.yaml"), []byte("skills:\n  - name: _team\n    source: github.com/o/team\n    tracked: true\n"), 0644); err != nil {
		t.Fatal(err)
	}

	store := NewMetadataStore()
	store.RegistryPending = true
	if err := store.Save(agents); err != nil {
		t.Fatal(err)
	}
	if store, err := LoadMetadataWithMigration(agents, MetadataKindAgent); err != nil || store.RegistryPending || store.Get("_team") != nil {
		t.Fatalf("agents = %+v, %v; want no skill record and nothing pending", store, err)
	}
	store, err := LoadMetadataWithMigration(skills, "")
	if err != nil {
		t.Fatal(err)
	}
	if e := store.Get("_team"); e == nil || !e.Tracked {
		t.Errorf("the skill record was lost: %+v", e)
	}
}
