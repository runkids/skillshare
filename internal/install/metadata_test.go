package install

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMetadataStore_SetAndGet(t *testing.T) {
	s := NewMetadataStore()
	now := time.Now()
	entry := &MetadataEntry{
		Source:      "org/repo",
		Kind:        "skill",
		Type:        "github",
		Tracked:     true,
		Group:       "mygroup",
		Branch:      "main",
		Into:        "frontend",
		InstalledAt: now,
		RepoURL:     "https://github.com/org/repo.git",
		Subdir:      "skills/foo",
		Version:     "abc123",
		TreeHash:    "deadbeef",
		FileHashes:  map[string]string{"SKILL.md": "sha256:aabbcc"},
	}

	s.Set("foo", entry)
	got := s.Get("foo")

	if got == nil {
		t.Fatal("Get returned nil after Set")
	}
	if got.Source != entry.Source {
		t.Errorf("Source = %q, want %q", got.Source, entry.Source)
	}
	if got.Kind != entry.Kind {
		t.Errorf("Kind = %q, want %q", got.Kind, entry.Kind)
	}
	if got.Type != entry.Type {
		t.Errorf("Type = %q, want %q", got.Type, entry.Type)
	}
	if got.Tracked != entry.Tracked {
		t.Errorf("Tracked = %v, want %v", got.Tracked, entry.Tracked)
	}
	if got.Group != entry.Group {
		t.Errorf("Group = %q, want %q", got.Group, entry.Group)
	}
	if got.Branch != entry.Branch {
		t.Errorf("Branch = %q, want %q", got.Branch, entry.Branch)
	}
	if got.Into != entry.Into {
		t.Errorf("Into = %q, want %q", got.Into, entry.Into)
	}
	if !got.InstalledAt.Equal(entry.InstalledAt) {
		t.Errorf("InstalledAt = %v, want %v", got.InstalledAt, entry.InstalledAt)
	}
	if got.RepoURL != entry.RepoURL {
		t.Errorf("RepoURL = %q, want %q", got.RepoURL, entry.RepoURL)
	}
	if got.Subdir != entry.Subdir {
		t.Errorf("Subdir = %q, want %q", got.Subdir, entry.Subdir)
	}
	if got.Version != entry.Version {
		t.Errorf("Version = %q, want %q", got.Version, entry.Version)
	}
	if got.TreeHash != entry.TreeHash {
		t.Errorf("TreeHash = %q, want %q", got.TreeHash, entry.TreeHash)
	}
	if len(got.FileHashes) != 1 || got.FileHashes["SKILL.md"] != "sha256:aabbcc" {
		t.Errorf("FileHashes = %v, want map with one entry", got.FileHashes)
	}
}

func TestMetadataStore_GetMissing(t *testing.T) {
	s := NewMetadataStore()
	got := s.Get("nonexistent")
	if got != nil {
		t.Errorf("Get nonexistent = %v, want nil", got)
	}
}

func TestMetadataStore_GetByPath_RejectsUnrelatedRootEntry(t *testing.T) {
	s := NewMetadataStore()
	s.Set("guide", &MetadataEntry{Source: "vendor/guide"})

	if got := s.GetByPath("team/guide"); got != nil {
		t.Errorf("GetByPath(team/guide) borrowed the root entry: %v", got)
	}
}

func TestMetadataStore_GetByPath_NilStore(t *testing.T) {
	var s *MetadataStore // load failure can leave a nil store
	if got := s.GetByPath("any/skill"); got != nil {
		t.Errorf("GetByPath on nil store = %v, want nil (must not panic)", got)
	}
}

func TestMetadataStore_Has(t *testing.T) {
	s := NewMetadataStore()
	s.Set("present", &MetadataEntry{Source: "org/repo"})

	if !s.Has("present") {
		t.Error("Has(present) = false, want true")
	}
	if s.Has("absent") {
		t.Error("Has(absent) = true, want false")
	}
}

func TestMetadataStore_Remove(t *testing.T) {
	s := NewMetadataStore()
	s.Set("to-remove", &MetadataEntry{Source: "org/repo"})

	if !s.Has("to-remove") {
		t.Fatal("entry should exist before Remove")
	}

	s.Remove("to-remove")

	if s.Has("to-remove") {
		t.Error("entry still present after Remove")
	}
	if s.Get("to-remove") != nil {
		t.Error("Get after Remove should return nil")
	}
}

func TestMetadataStore_Remove_Nonexistent(t *testing.T) {
	s := NewMetadataStore()
	// Should not panic
	s.Remove("nonexistent")
}

func TestMetadataStore_List(t *testing.T) {
	s := NewMetadataStore()
	s.Set("zebra", &MetadataEntry{})
	s.Set("alpha", &MetadataEntry{})
	s.Set("mango", &MetadataEntry{})

	names := s.List()

	if len(names) != 3 {
		t.Fatalf("List() = %v, want 3 entries", names)
	}
	want := []string{"alpha", "mango", "zebra"}
	for i, w := range want {
		if names[i] != w {
			t.Errorf("List()[%d] = %q, want %q", i, names[i], w)
		}
	}
}

func TestMetadataStore_List_Empty(t *testing.T) {
	s := NewMetadataStore()
	names := s.List()
	if len(names) != 0 {
		t.Errorf("List() on empty store = %v, want []", names)
	}
}

func TestMetadataEntry_EffectiveKind(t *testing.T) {
	tests := []struct {
		name string
		kind string
		want string
	}{
		{"empty kind defaults to skill", "", "skill"},
		{"explicit skill", "skill", "skill"},
		{"agent", "agent", "agent"},
		{"custom kind preserved", "custom", "custom"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := &MetadataEntry{Kind: tt.kind}
			got := e.EffectiveKind()
			if got != tt.want {
				t.Errorf("EffectiveKind() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNewMetadataStore_InitialState(t *testing.T) {
	s := NewMetadataStore()
	if s == nil {
		t.Fatal("NewMetadataStore returned nil")
	}
	if s.Version != 1 {
		t.Errorf("Version = %d, want 1", s.Version)
	}
	if s.Entries == nil {
		t.Error("Entries map is nil")
	}
	if len(s.Entries) != 0 {
		t.Errorf("Entries not empty on new store: %v", s.Entries)
	}
}

func TestMetadataStore_SaveAndLoad(t *testing.T) {
	dir := t.TempDir()
	store := NewMetadataStore()
	store.Set("my-skill", &MetadataEntry{
		Source:      "github.com/user/repo",
		Type:        "github",
		InstalledAt: time.Date(2026, 4, 1, 10, 0, 0, 0, time.UTC),
		FileHashes:  map[string]string{"SKILL.md": "sha256:abc123"},
	})

	if err := store.Save(dir); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// Verify file exists with repository-friendly permissions.
	metaPath := filepath.Join(dir, MetadataFileName)
	info, err := os.Stat(metaPath)
	if err != nil {
		t.Fatalf("metadata file not created: %v", err)
	}
	if got, want := info.Mode().Perm(), os.FileMode(0644); runtime.GOOS != "windows" && got != want { // no permission bits on Windows
		t.Fatalf("metadata file mode = %v, want %v", got, want)
	}

	// Load and verify round-trip
	loaded, err := LoadMetadata(dir)
	if err != nil {
		t.Fatalf("LoadMetadata failed: %v", err)
	}
	if loaded.Version != 1 {
		t.Errorf("version = %d, want 1", loaded.Version)
	}
	entry := loaded.Get("my-skill")
	if entry == nil {
		t.Fatal("expected entry, got nil")
	}
	if entry.Source != "github.com/user/repo" {
		t.Errorf("source = %q, want %q", entry.Source, "github.com/user/repo")
	}
	if entry.FileHashes["SKILL.md"] != "sha256:abc123" {
		t.Errorf("file hash mismatch")
	}
}

func TestLoadMetadata_EmptyDir(t *testing.T) {
	dir := t.TempDir()
	store, err := LoadMetadata(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if store.Version != 1 {
		t.Errorf("version = %d, want 1", store.Version)
	}
	if len(store.Entries) != 0 {
		t.Errorf("expected empty entries, got %d", len(store.Entries))
	}
}

func TestLoadMetadata_InvalidJSON(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, MetadataFileName), []byte("{invalid"), 0644)
	_, err := LoadMetadata(dir)
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestLoadMetadata_DropsRecordedDSStore(t *testing.T) {
	dir := t.TempDir()
	data := `{"version":1,"entries":{"s":{"file_hashes":{"SKILL.md":"sha256:a",".DS_Store":"sha256:b","assets/Thumbs.db":"sha256:c"}}}}`
	os.WriteFile(filepath.Join(dir, MetadataFileName), []byte(data), 0644)
	store, err := LoadMetadata(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := store.Get("s").FileHashes; len(got) != 1 || got["SKILL.md"] != "sha256:a" {
		t.Errorf("FileHashes = %v, want only SKILL.md", got)
	}
}

func TestMetadataStore_SaveAtomic_NoTempFiles(t *testing.T) {
	dir := t.TempDir()
	store := NewMetadataStore()
	store.Set("a", &MetadataEntry{Source: "s1"})
	if err := store.Save(dir); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if e.Name() != MetadataFileName {
			t.Errorf("unexpected file left behind: %s", e.Name())
		}
	}
}

func TestMetadataStore_SaveCreatesDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "dir")
	store := NewMetadataStore()
	store.Set("x", &MetadataEntry{Source: "s"})
	if err := store.Save(dir); err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, MetadataFileName)); err != nil {
		t.Fatalf("file should exist in nested dir: %v", err)
	}
}

func TestMetadataPath(t *testing.T) {
	got := MetadataPath("/some/dir")
	want := filepath.Join("/some/dir", MetadataFileName)
	if got != want {
		t.Errorf("MetadataPath = %q, want %q", got, want)
	}
}

func TestMetadataStore_SetFromSource(t *testing.T) {
	store := NewMetadataStore()
	source := &Source{
		Raw:      "github.com/user/repo",
		CloneURL: "https://github.com/user/repo.git",
		Branch:   "dev",
		Subdir:   "skills\\review",
	}
	source.Type = SourceTypeGitHub

	entry := store.SetFromSource("review", source)
	if entry.Source != "github.com/user/repo" {
		t.Errorf("source = %q", entry.Source)
	}
	if entry.RepoURL != "https://github.com/user/repo.git" {
		t.Errorf("repo_url = %q", entry.RepoURL)
	}
	if entry.Branch != "dev" {
		t.Errorf("branch = %q", entry.Branch)
	}
	if entry.Subdir != "skills/review" {
		t.Errorf("subdir = %q, want forward slashes", entry.Subdir)
	}
	if entry.InstalledAt.IsZero() {
		t.Error("installed_at should be set")
	}
	if !store.Has("review") {
		t.Error("entry not stored")
	}
}

// SetSource drops every baseline of the old source and keeps the installed copy's.
func TestMetadataEntry_SetSource(t *testing.T) {
	const zip = "https://host/pack.zip#skill=brief"
	installed := time.Unix(100, 0).UTC()
	for _, to := range []string{zip, "https://host/new.zip#skill=brief", "https://github.com/team/repo/brief", t.TempDir()} {
		e := &MetadataEntry{Source: zip, Type: "archive-subdir", Subdir: "brief", ContentHash: "old-content",
			RepoURL: "https://old/repo.git", Version: "abcdef0", Commit: "abcdef0123456789abcdef0123456789abcdef01",
			TreeHash: "old-tree", Branch: "main", Layout: LayoutDirectory, InstalledAt: installed,
			FileHashes: map[string]string{"SKILL.md": "sha256:1"}}
		before := *e
		target, err := ParseSource(to)
		if err != nil {
			t.Fatal(err)
		}
		e.SetSource(target)
		if to == zip {
			if !reflect.DeepEqual(*e, before) {
				t.Errorf("same source changed the entry: %+v", e)
			}
			continue
		}
		wantRepo := ""
		if target.IsGit() {
			wantRepo = target.CloneURL
		}
		if e.Source != to || e.Type != target.MetaType() || e.RepoURL != wantRepo || e.Subdir != target.Subdir || e.ContentHash != "" ||
			e.Version != "" || e.TreeHash != "" || e.Commit != target.Commit || e.Branch != target.Branch || e.Layout != "" {
			t.Errorf("%s: kept the old source's provenance: %+v", to, e)
		}
		if !e.InstalledAt.Equal(installed) || !reflect.DeepEqual(e.FileHashes, before.FileHashes) {
			t.Errorf("%s: reset the installed baseline", to)
		}
	}
}

func TestMetadataEntry_ComputeEntryHashes(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("# Test"), 0644)
	os.MkdirAll(filepath.Join(dir, ".git"), 0755)

	entry := &MetadataEntry{}
	if err := entry.ComputeEntryHashes(dir); err != nil {
		t.Fatalf("ComputeEntryHashes failed: %v", err)
	}
	if _, ok := entry.FileHashes["SKILL.md"]; !ok {
		t.Error("expected SKILL.md in file hashes")
	}
	if len(entry.FileHashes) != 1 {
		t.Errorf("expected 1 hash (SKILL.md only), got %d: %v", len(entry.FileHashes), entry.FileHashes)
	}
}

func TestMetadataStore_RefreshHashes(t *testing.T) {
	dir := t.TempDir()
	skillDir := filepath.Join(dir, "my-skill")
	os.MkdirAll(skillDir, 0755)
	os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("# V1"), 0644)

	store := NewMetadataStore()
	entry := &MetadataEntry{
		Source:     "test",
		FileHashes: map[string]string{"SKILL.md": "sha256:old"},
	}
	store.Set("my-skill", entry)

	store.RefreshHashes("my-skill", skillDir)

	refreshed := store.Get("my-skill")
	if refreshed.FileHashes["SKILL.md"] == "sha256:old" {
		t.Error("hashes should have been refreshed")
	}
	if refreshed.FileHashes["SKILL.md"] == "" {
		t.Error("hash should not be empty after refresh")
	}
}

func TestMetadataStore_RefreshHashes_NoOp(t *testing.T) {
	store := NewMetadataStore()
	// No entry — should not panic
	store.RefreshHashes("nonexistent", "/tmp")

	// Entry without FileHashes — should not compute
	store.Set("x", &MetadataEntry{Source: "s"})
	store.RefreshHashes("x", "/tmp")
	if store.Get("x").FileHashes != nil {
		t.Error("should not compute hashes when FileHashes is nil")
	}
}

// Repair must not convert an untracked root install into a tracked repo.
func TestRefreshTrackedRepoMetadata_LeavesBasenameSiblingAlone(t *testing.T) {
	src := t.TempDir()
	repo := filepath.Join(src, "org", "_team")
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	store := NewMetadataStore()
	store.Set("_team", &MetadataEntry{Source: "github.com/example/team", Type: "github", Version: "v1"})
	if err := store.Save(src); err != nil {
		t.Fatal(err)
	}

	if _, err := RefreshTrackedRepoMetadata(src, "org/_team", repo); err != nil {
		t.Fatal(err)
	}
	got, err := LoadMetadata(src)
	if err != nil {
		t.Fatal(err)
	}
	if e := got.Get("_team"); e == nil || e.Tracked || e.Version != "v1" {
		t.Errorf("sibling entry was rewritten: %+v", e)
	}
}

// An --into repo with no entry of its own must not refresh the root-skill
// hashes of a top-level repo that shares its basename.
func TestRefreshTrackedRepoMetadata_NestedRepoWithoutEntry(t *testing.T) {
	src := t.TempDir()
	repo := filepath.Join(src, "org", "_team")
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "SKILL.md"), []byte("---\nname: team\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	store := NewMetadataStore()
	store.Set("_team", &MetadataEntry{Source: "github.com/example/team", Tracked: true, FileHashes: map[string]string{"SKILL.md": "sha256:top"}})
	if err := store.Save(src); err != nil {
		t.Fatal(err)
	}

	if _, err := RefreshTrackedRepoMetadata(src, "org/_team", repo); err != nil {
		t.Fatal(err)
	}
	got, err := LoadMetadata(src)
	if err != nil {
		t.Fatal(err)
	}
	if h := got.Get("_team").FileHashes["SKILL.md"]; h != "sha256:top" {
		t.Errorf("top-level _team hashes were overwritten: %q", h)
	}
}

// TestMovedEntryKey_IgnoresRecordUnderUnavailableLink verifies that a record
// below a source link that cannot be read is not treated as moved: the skill
// may still be there once the link returns.
func TestMovedEntryKey_IgnoresRecordUnderUnavailableLink(t *testing.T) {
	sourceDir := t.TempDir()
	if err := os.Symlink(filepath.Join(t.TempDir(), "gone"), filepath.Join(sourceDir, "linked")); err != nil {
		t.Skipf("symlink: %v", err)
	}
	copyDir := filepath.Join(sourceDir, "other", "demo")
	if err := os.MkdirAll(copyDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(copyDir, "SKILL.md"), []byte("---\nname: demo\n---\n"), 0644); err != nil {
		t.Fatal(err)
	}
	hashes, err := ComputeFileHashes(copyDir)
	if err != nil {
		t.Fatal(err)
	}
	store := NewMetadataStore()
	store.Set("linked/demo", &MetadataEntry{Source: "github.com/user/repo/demo", Group: "linked", FileHashes: hashes})

	if key, _ := store.MovedEntryKey(sourceDir, "other/demo", copyDir, nil); key != "" {
		t.Errorf("MovedEntryKey() = %q, want no match below an unavailable link", key)
	}
}

// TestMoveEntry_DropsLegacyPathAuditAcceptance verifies that findings accepted
// for a legacy basename key's path do not stay behind for whatever later
// occupies that path.
func TestMoveEntry_DropsLegacyPathAuditAcceptance(t *testing.T) {
	store := NewMetadataStore()
	store.Set("demo", &MetadataEntry{Source: "github.com/user/repo/demo", Group: "old"})
	store.AuditAccepted = map[string][]string{"old/demo": {"accepted-key"}}

	store.MoveEntry("demo", "new/demo")

	if got, ok := store.AuditAccepted["old/demo"]; ok {
		t.Errorf("accepted findings left at the old path: %v", got)
	}
}

// TestMoveEntry_ClearsStaleAuditAcceptanceAtDestination verifies that a moved
// skill does not inherit findings accepted for whatever held its new path.
func TestMoveEntry_ClearsStaleAuditAcceptanceAtDestination(t *testing.T) {
	store := NewMetadataStore()
	store.Set("old/demo", &MetadataEntry{Source: "github.com/user/repo/demo", Group: "old"})
	store.AuditAccepted = map[string][]string{"new/demo": {"stale-key"}}

	store.MoveEntry("old/demo", "new/demo")

	if got, ok := store.AuditAccepted["new/demo"]; ok {
		t.Errorf("moved skill inherited accepted findings: %v", got)
	}
}

// TestMovedEntryKey_ReportsHashFailure verifies that a candidate that cannot
// be hashed is reported, so the search counts as incomplete: it may be a
// second copy that would make the move ambiguous.
func TestMovedEntryKey_ReportsHashFailure(t *testing.T) {
	if os.Geteuid() == 0 || runtime.GOOS == "windows" {
		t.Skip("root, and Windows, read files regardless of mode")
	}
	sourceDir := t.TempDir()
	copyDir := filepath.Join(sourceDir, "other", "demo")
	if err := os.MkdirAll(copyDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(copyDir, "SKILL.md"), []byte("---\nname: demo\n---\n"), 0); err != nil {
		t.Fatal(err)
	}
	store := NewMetadataStore()
	store.Set("demo", &MetadataEntry{Source: "github.com/user/repo/demo", FileHashes: map[string]string{"SKILL.md": "sha256:x"}})

	if _, err := store.MovedEntryKey(sourceDir, "other/demo", copyDir, nil); err == nil {
		t.Error("MovedEntryKey() hid a candidate it could not hash")
	}
}

// TestMetadataStore_MovePath re-keys a folder's records whether they are keyed
// by full path or by a legacy basename with a Group, and carries the findings
// accepted for them, with or without an entry of their own.
func TestMetadataStore_MovePath(t *testing.T) {
	store := NewMetadataStore()
	store.Set("frontend/full", &MetadataEntry{Source: "s/full", Group: "frontend"})
	store.Set("legacy", &MetadataEntry{Source: "s/legacy", Group: "frontend/deep"})
	store.Set("frontend", &MetadataEntry{Source: "s/folder-skill"})
	store.Set("frontend-other", &MetadataEntry{Source: "s/other"})
	store.AuditAccepted = map[string][]string{
		"frontend/full":        {"a"},
		"frontend/deep/legacy": {"b"},
		"frontend/local":       {"c"}, // accepted for a skill with no entry
	}

	if got := store.MovePath("frontend", "archive/frontend"); got != 3 {
		t.Fatalf("MovePath moved %d entries, want 3", got)
	}

	for _, key := range []string{"archive/frontend/full", "archive/frontend/deep/legacy", "archive/frontend"} {
		if !store.Has(key) {
			t.Errorf("missing entry %q; keys = %v", key, store.List())
		}
	}
	if got := store.Get("archive/frontend/deep/legacy"); got.Group != "archive/frontend/deep" {
		t.Errorf("legacy entry group = %q, want archive/frontend/deep", got.Group)
	}
	if got := store.Get("archive/frontend"); got.Group != "archive" {
		t.Errorf("folder skill group = %q, want archive", got.Group)
	}
	if !store.Has("frontend-other") {
		t.Error("a sibling that only shares the prefix moved too")
	}
	for _, key := range []string{"archive/frontend/full", "archive/frontend/deep/legacy", "archive/frontend/local"} {
		if len(store.AuditAccepted[key]) != 1 {
			t.Errorf("accepted findings for %q = %v, want them carried", key, store.AuditAccepted[key])
		}
	}
	if len(store.AuditAccepted) != 3 {
		t.Errorf("accepted findings left at old paths: %v", store.AuditAccepted)
	}
}

func TestMetadataEntry_AgentLocallyModified(t *testing.T) {
	file := filepath.Join(t.TempDir(), "tutor.md")
	if err := os.WriteFile(file, []byte("# v1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	hash, err := computeSingleFileHash(file)
	if err != nil {
		t.Fatal(err)
	}
	installed := &MetadataEntry{FileHashes: map[string]string{"tutor.md": hash}}

	if installed.AgentLocallyModified(file) {
		t.Fatal("unchanged agent reported as modified")
	}
	if err := os.WriteFile(file, []byte("# mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !installed.AgentLocallyModified(file) {
		t.Fatal("edited agent not reported as modified")
	}
	if (&MetadataEntry{}).AgentLocallyModified(file) {
		t.Fatal("agent without a recorded hash reported as modified")
	}
	if installed.AgentLocallyModified(filepath.Join(filepath.Dir(file), "missing", "tutor.md")) {
		t.Fatal("missing agent file reported as modified")
	}
}

func TestMetadataEntry_LocallyModified(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("# v1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	hashes, err := ComputeFileHashes(dir)
	if err != nil {
		t.Fatal(err)
	}
	remote := &MetadataEntry{RepoURL: "https://github.com/org/repo.git", FileHashes: hashes}

	if remote.LocallyModified(dir) {
		t.Fatal("unchanged skill reported as modified")
	}
	if err := os.WriteFile(filepath.Join(dir, "notes.md"), []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !remote.LocallyModified(dir) {
		t.Fatal("added file not reported as modified")
	}
	if remote.LocallyModified(filepath.Join(dir, "missing")) {
		t.Fatal("missing skill directory reported as modified")
	}
	// A file that cannot be hashed must not let update overwrite the skill.
	if err := os.Symlink(filepath.Join(dir, "gone"), filepath.Join(dir, "dangling.md")); err != nil {
		t.Fatal(err)
	}
	if !remote.LocallyModified(dir) {
		t.Fatal("unhashable skill not reported as modified")
	}
	for name, e := range map[string]*MetadataEntry{
		"tracked":   {RepoURL: remote.RepoURL, Tracked: true, FileHashes: hashes},
		"local":     {FileHashes: hashes},
		"no hashes": {RepoURL: remote.RepoURL},
	} {
		if e.LocallyModified(dir) {
			t.Errorf("%s entry reported as modified", name)
		}
	}
}

// Reinstalling the same files from a subdir keeps the recorded entry, so a
// source under version control stays clean (#1041). An install from a
// repository root has no subdir tree hash for check to compare, and an entry
// without a commit lacks the project lock pin, so both record the new commit.
func TestWriteMetaToStore_SameFiles(t *testing.T) {
	for _, tc := range []struct {
		name, subdir, commit, wantVersion string
	}{
		{"subdir keeps the entry", "skills/a", "c1", "v1"},
		{"repository root records the new commit", "", "c1", "v2"},
		{"entry without a commit records one", "skills/a", "", "v2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sourceDir := t.TempDir()
			dest := filepath.Join(sourceDir, "a")
			first := &SkillMeta{
				Source: "example.com/r", RepoURL: "https://example.com/r.git", Subdir: tc.subdir,
				Version: "v1", Commit: tc.commit, TreeHash: "tree", InstalledAt: time.Unix(1, 0).UTC(),
				FileHashes: map[string]string{"SKILL.md": "sha256:1"},
			}
			if err := WriteMetaToStore(sourceDir, dest, first); err != nil {
				t.Fatal(err)
			}
			second := *first
			second.Version, second.Commit, second.InstalledAt = "v2", "c2", time.Unix(2, 0).UTC()
			if err := WriteMetaToStore(sourceDir, dest, &second); err != nil {
				t.Fatal(err)
			}
			store, err := LoadMetadata(sourceDir)
			if err != nil {
				t.Fatal(err)
			}
			if got := store.Get("a").Version; got != tc.wantVersion {
				t.Fatalf("version = %q, want %q", got, tc.wantVersion)
			}
		})
	}
}

func TestMetadataStore_MovePath_TargetOverridesAndOverlap(t *testing.T) {
	store := NewMetadataStore()
	store.Set("frontend/skill-a", &MetadataEntry{Source: "github.com/org/repo", Group: "frontend"})
	store.SetTargetOverride("frontend/skill-a", []string{"claude"})
	store.SetTargetOverride("frontend/skill-b", []string{})
	store.SetTargetOverride("frontend-other/skill-c", []string{"cursor"})

	store.MovePath("frontend", "archive/frontend")

	gotA, okA := store.TargetOverrides["archive/frontend/skill-a"]
	if !okA || len(gotA) != 1 || gotA[0] != "claude" {
		t.Fatalf("archive/frontend/skill-a override = %v (ok=%v), want [claude]", gotA, okA)
	}
	gotB, okB := store.TargetOverrides["archive/frontend/skill-b"]
	if !okB || gotB == nil || len(gotB) != 0 {
		t.Fatalf("archive/frontend/skill-b override = %#v (ok=%v), want non-nil empty slice", gotB, okB)
	}
	if _, stale := store.TargetOverrides["frontend/skill-a"]; stale {
		t.Fatal("old override frontend/skill-a was not removed")
	}
	if gotC := store.TargetOverrides["frontend-other/skill-c"]; len(gotC) != 1 || gotC[0] != "cursor" {
		t.Fatalf("unrelated override modified: %v", gotC)
	}

	// Self-move must be a no-op rather than deleting AuditAccepted/TargetOverrides.
	self := NewMetadataStore()
	self.AuditAccepted = map[string][]string{"a/sub": {"rule-1"}}
	self.SetTargetOverride("a/sub", []string{"claude"})
	self.MovePath("a/sub", "a/sub")
	if len(self.AuditAccepted["a/sub"]) != 1 || len(self.TargetOverrides["a/sub"]) != 1 {
		t.Fatalf("self-move dropped records: audit=%v overrides=%v", self.AuditAccepted, self.TargetOverrides)
	}

	// Overlapping prefix move must preserve nested entries deterministically.
	for range 50 {
		ov := NewMetadataStore()
		ov.AuditAccepted = map[string][]string{
			"a/sub":     {"r1"},
			"a/sub/sub": {"r2"},
		}
		ov.SetTargetOverride("a/sub", []string{"t1"})
		ov.SetTargetOverride("a/sub/sub", []string{"t2"})
		ov.MovePath("a/sub", "a")
		if got := ov.AuditAccepted["a"]; len(got) != 1 || got[0] != "r1" {
			t.Fatalf("overlap audit[a] = %v, want [r1]", got)
		}
		if got := ov.AuditAccepted["a/sub"]; len(got) != 1 || got[0] != "r2" {
			t.Fatalf("overlap audit[a/sub] = %v, want [r2]", got)
		}
		if got := ov.TargetOverrides["a"]; len(got) != 1 || got[0] != "t1" {
			t.Fatalf("overlap override[a] = %v, want [t1]", got)
		}
		if got := ov.TargetOverrides["a/sub"]; len(got) != 1 || got[0] != "t2" {
			t.Fatalf("overlap override[a/sub] = %v, want [t2]", got)
		}
	}
}

// An earlier version left the plugin's source on a skill it let go, so update overwrote the edits.
func TestLoadMetadata_FinishesOlderReleases(t *testing.T) {
	dir := t.TempDir()
	hashes := map[string]string{"SKILL.md": "sha256:0"}
	store := NewMetadataStore()
	store.Set("tools/notes", &MetadataEntry{Source: "./pack", Type: "local", Subdir: "skills/notes", Group: "tools", Into: "tools", FileHashes: hashes})
	store.Set("owned", &MetadataEntry{Source: "./pack", Type: "local", Subdir: "skills/owned", Bundle: "pack", FileHashes: hashes})
	store.Set("subdir", &MetadataEntry{Source: "./pack/one", Type: "local-subdir", Subdir: "one", FileHashes: hashes})
	store.Set("remote", &MetadataEntry{Source: "o/r/x", Type: "github", RepoURL: "https://github.com/o/r", Subdir: "x", FileHashes: hashes})
	if err := store.Save(dir); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadMetadata(dir)
	if err != nil {
		t.Fatal(err)
	}
	if e := loaded.Get("tools/notes"); e == nil || !reflect.DeepEqual(*e, MetadataEntry{Group: "tools", Into: "tools"}) {
		t.Errorf("released skill = %+v, want only its place", e)
	}
	for _, name := range []string{"owned", "subdir", "remote"} {
		if e := loaded.Get(name); e == nil || e.Source == "" || len(e.FileHashes) == 0 {
			t.Errorf("%s lost its source: %+v", name, e)
		}
	}
}

// Every writer goes through Save, so none can replace records it could not read.
func TestMetadataStore_SaveKeepsUnreadableFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, MetadataFileName)
	const broken = "<<<<<<< HEAD\n{}"
	if err := os.WriteFile(path, []byte(broken), 0644); err != nil {
		t.Fatal(err)
	}
	err := NewMetadataStore().Save(dir)
	if err == nil || !strings.Contains(err.Error(), path) {
		t.Errorf("Save error = %v, want one naming %s", err, path)
	}
	if got, _ := os.ReadFile(path); string(got) != broken {
		t.Errorf("Save replaced the file with %q", got)
	}
}

// Older versions stored a grouped skill under its name alone.
func TestMetadataStore_ForgetSkillWithoutFolder_LegacyKey(t *testing.T) {
	store := NewMetadataStore()
	store.Set("kid", &MetadataEntry{Source: "a", Group: "web"})
	store.AuditAccepted = map[string][]string{"web/kid": {"x"}, "web/other": {"y"}}

	if !store.ForgetSkillWithoutFolder(t.TempDir(), "web/kid") || len(store.Entries) != 0 || len(store.AuditAccepted) != 1 {
		t.Errorf("entries = %v, accepted = %v; want none and only web/other", store.List(), store.AuditAccepted)
	}
}

func TestLocalSkillBaselineUsesRecordedRoot(t *testing.T) {
	dir := t.TempDir()
	entry := &MetadataEntry{Type: "local", Source: "./notes"}
	for _, name := range []string{"SKILL.md", "skill.md"} {
		entry.FileHashes = map[string]string{name: "sha256:original"}
		if !entry.LocallyModified(dir) {
			t.Errorf("deleting %s should count as a local edit", name)
		}
	}
	entry.FileHashes = map[string]string{"child/SKILL.md": "sha256:original"}
	if entry.LocallyModified(dir) {
		t.Error("a collection should keep its folder update rules")
	}
}

func TestMetadataStore_GetExactLegacyGroup(t *testing.T) {
	store := NewMetadataStore()
	entry := &MetadataEntry{Group: "team", Source: "github.com/example/notes"}
	store.Set("notes", entry)

	if got := store.GetExact("notes"); got != nil {
		t.Errorf("root notes resolved to team/notes: %+v", got)
	}
	if got := store.GetExact("team/notes"); got != entry {
		t.Errorf("team/notes = %+v, want legacy entry", got)
	}
}
