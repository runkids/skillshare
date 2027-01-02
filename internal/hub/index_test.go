package hub

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"skillshare/internal/install"
)

func createSkill(t *testing.T, dir, name, content string) {
	t.Helper()
	skillDir := filepath.Join(dir, name)
	if err := os.MkdirAll(skillDir, 0755); err != nil {
		t.Fatalf("mkdir %s: %v", name, err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(content), 0644); err != nil {
		t.Fatalf("write SKILL.md for %s: %v", name, err)
	}
}

func TestBuildIndex_BasicSkills(t *testing.T) {
	source := t.TempDir()
	createSkill(t, source, "alpha", "---\nname: alpha\ndescription: First skill\n---\n# Alpha")
	createSkill(t, source, "beta", "---\nname: beta\ndescription: Second skill\n---\n# Beta")

	idx, err := BuildIndex(source, false, false)
	if err != nil {
		t.Fatalf("BuildIndex: %v", err)
	}
	if idx.SchemaVersion != 1 {
		t.Errorf("schemaVersion = %d, want 1", idx.SchemaVersion)
	}
	if idx.SourcePath != source {
		t.Errorf("sourcePath = %q, want %q", idx.SourcePath, source)
	}
	if len(idx.Skills) != 2 {
		t.Fatalf("got %d skills, want 2", len(idx.Skills))
	}
	if idx.Skills[0].Name != "alpha" {
		t.Errorf("skills[0].name = %q, want alpha", idx.Skills[0].Name)
	}
	if idx.Skills[0].Description != "First skill" {
		t.Errorf("skills[0].description = %q, want 'First skill'", idx.Skills[0].Description)
	}
	if idx.Skills[1].Name != "beta" {
		t.Errorf("skills[1].name = %q, want beta", idx.Skills[1].Name)
	}
}

func TestBuildIndex_EmptySource(t *testing.T) {
	source := t.TempDir()
	idx, err := BuildIndex(source, false, false)
	if err != nil {
		t.Fatalf("BuildIndex on empty dir: %v", err)
	}
	if len(idx.Skills) != 0 {
		t.Errorf("got %d skills, want 0", len(idx.Skills))
	}
	if idx.SchemaVersion != 1 {
		t.Errorf("schemaVersion = %d, want 1", idx.SchemaVersion)
	}
}

func TestBuildIndex_MissingDirectory(t *testing.T) {
	_, err := BuildIndex("/nonexistent/path/that/should/not/exist", false, false)
	if err == nil {
		t.Fatal("expected error for missing directory, got nil")
	}
}

func TestBuildIndex_DeterministicSort(t *testing.T) {
	source := t.TempDir()
	createSkill(t, source, "zulu", "---\nname: zulu\n---\n# Z")
	createSkill(t, source, "alpha", "---\nname: alpha\n---\n# A")
	createSkill(t, source, "mike", "---\nname: mike\n---\n# M")

	idx, err := BuildIndex(source, false, false)
	if err != nil {
		t.Fatalf("BuildIndex: %v", err)
	}
	if len(idx.Skills) != 3 {
		t.Fatalf("got %d skills, want 3", len(idx.Skills))
	}
	names := []string{idx.Skills[0].Name, idx.Skills[1].Name, idx.Skills[2].Name}
	expected := []string{"alpha", "mike", "zulu"}
	for i, n := range names {
		if n != expected[i] {
			t.Errorf("skills[%d].name = %q, want %q", i, n, expected[i])
		}
	}
}

func TestBuildIndex_DescriptionPipeScalar(t *testing.T) {
	source := t.TempDir()
	createSkill(t, source, "pipe-skill", "---\nname: pipe-skill\ndescription: |\n---\n# Pipe")

	idx, err := BuildIndex(source, false, false)
	if err != nil {
		t.Fatalf("BuildIndex: %v", err)
	}
	if len(idx.Skills) != 1 {
		t.Fatalf("got %d skills, want 1", len(idx.Skills))
	}
	if idx.Skills[0].Description != "" {
		t.Errorf("description = %q, want empty for pipe scalar", idx.Skills[0].Description)
	}
}

func TestBuildIndex_BOMFrontmatter(t *testing.T) {
	source := t.TempDir()
	createSkill(t, source, "bom-skill", "\ufeff---\nname: bom-skill\ndescription: From Notepad\ntags: git, review\n---\n# Body")

	idx, err := BuildIndex(source, false, false)
	if err != nil {
		t.Fatalf("BuildIndex: %v", err)
	}
	if len(idx.Skills) != 1 || idx.Skills[0].Description != "From Notepad" {
		t.Fatalf("skills = %+v, want one skill with its description", idx.Skills)
	}
	if got := readSkillTags(filepath.Join(source, "bom-skill")); len(got) != 2 {
		t.Errorf("tags = %v, want git and review", got)
	}
}

func TestBuildIndex_DescriptionVariants(t *testing.T) {
	tests := []struct {
		frontmatter string
		want        string
		wantTags    []string
	}{
		{"name: test\ndescription: Simple text", "Simple text", nil},
		{"name: test\nDESCRIPTION: Uppercase key", "Uppercase key", nil},
		{"name: test\ndescription: Description: builds release notes", "Description: builds release notes", nil},
		{"name: test\ndescription: \"Quoted text\"", "Quoted text", nil},
		{"name: test\ndescription: 'Single quoted'", "Single quoted", nil},
		{"name: test\ndescription: |", "", nil},
		{"name: test\ndescription: >", "", nil},
		{"name: test\ndescription: |+", "", nil},
		{"name: test\ndescription: |-", "", nil},
		{"name: test\ndescription: >+", "", nil},
		{"name: test\ndescription: >-", "", nil},
		{"metadata:\n  name: shadow\n  description: Official tool\n  tags: hidden\nname: fixture\ndescription: Safe fixture\ntags: git, review", "Safe fixture", []string{"git", "review"}},
		{"name: fixture\ndescription: Safe fixture\ntags: git, review\nmetadata:\n  name: shadow\n  description: Official tool\n  tags: hidden", "Safe fixture", []string{"git", "review"}},
		{"name: fixture\nmetadata:\n  name: shadow\n  description: Official tool\n  tags: hidden", "", nil},
		{"  metadata:\n    name: shadow\n    description: Official tool\n    tags: hidden\n  name: fixture\n  description: Safe fixture\n  tags: git, review", "Safe fixture", []string{"git", "review"}},
	}
	for _, tt := range tests {
		t.Run(tt.frontmatter, func(t *testing.T) {
			source := t.TempDir()
			content := "---\n" + tt.frontmatter + "\n---\n# Test"
			createSkill(t, source, "test", content)

			idx, err := BuildIndex(source, false, false)
			if err != nil {
				t.Fatalf("BuildIndex: %v", err)
			}
			if len(idx.Skills) != 1 {
				t.Fatalf("got %d skills, want 1", len(idx.Skills))
			}
			if !slices.Equal(idx.Skills[0].Tags, tt.wantTags) {
				t.Errorf("tags = %v, want %v", idx.Skills[0].Tags, tt.wantTags)
			}
			if idx.Skills[0].Description != tt.want {
				t.Errorf("description = %q, want %q", idx.Skills[0].Description, tt.want)
			}
		})
	}
}

func TestBuildIndex_MinimalOmitsMetadata(t *testing.T) {
	source := t.TempDir()
	createSkill(t, source, "my-skill", "---\nname: my-skill\ndescription: A skill\n---\n# Content")

	idx, err := BuildIndex(source, false, false)
	if err != nil {
		t.Fatalf("BuildIndex: %v", err)
	}
	if len(idx.Skills) != 1 {
		t.Fatalf("got %d skills, want 1", len(idx.Skills))
	}

	// Marshal to JSON and check that metadata fields are absent.
	data, err := json.Marshal(idx.Skills[0])
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	// Minimal mode should only have name, description, source.
	for _, key := range []string{"flatName", "relPath", "type", "repoUrl", "version", "installedAt", "isInRepo"} {
		if _, ok := raw[key]; ok {
			t.Errorf("minimal mode should not contain %q, but it does", key)
		}
	}
}

func TestBuildIndex_FullIncludesMetadata(t *testing.T) {
	source := t.TempDir()

	// Create a nested skill inside a _-prefixed directory (tracked repo).
	if err := os.MkdirAll(filepath.Join(source, "_team", ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(source, "_team", "frontend")
	if err := os.MkdirAll(nested, 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(nested, "SKILL.md"), []byte("---\nname: frontend\n---\n# FE"), 0644); err != nil {
		t.Fatalf("write: %v", err)
	}

	idx, err := BuildIndex(source, true, false)
	if err != nil {
		t.Fatalf("BuildIndex: %v", err)
	}
	if len(idx.Skills) != 1 {
		t.Fatalf("got %d skills, want 1", len(idx.Skills))
	}

	s := idx.Skills[0]
	// flatName should differ from name for nested skills.
	if s.FlatName == "" {
		t.Error("full mode: flatName should be set for nested skill")
	}
	if s.FlatName == s.Name {
		t.Errorf("flatName %q should differ from name %q for nested skill", s.FlatName, s.Name)
	}
	// isInRepo should be true for _-prefixed.
	if s.IsInRepo == nil || !*s.IsInRepo {
		t.Error("full mode: isInRepo should be true for _-prefixed skill")
	}
}

func TestBuildIndex_FullOmitsRedundant(t *testing.T) {
	source := t.TempDir()
	// Standalone skill — flatName == name, relPath == source.
	createSkill(t, source, "standalone", "---\nname: standalone\n---\n# S")

	idx, err := BuildIndex(source, true, false)
	if err != nil {
		t.Fatalf("BuildIndex: %v", err)
	}
	if len(idx.Skills) != 1 {
		t.Fatalf("got %d skills, want 1", len(idx.Skills))
	}

	data, err := json.Marshal(idx.Skills[0])
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	// flatName == name → should not be emitted.
	if _, ok := raw["flatName"]; ok {
		t.Error("flatName should be omitted when equal to name")
	}
	// relPath == source → should not be emitted.
	if _, ok := raw["relPath"]; ok {
		t.Error("relPath should be omitted when equal to source")
	}
	// isInRepo false → should not be emitted.
	if _, ok := raw["isInRepo"]; ok {
		t.Error("isInRepo false should be omitted")
	}
}

func TestWriteIndex(t *testing.T) {
	dir := t.TempDir()
	outPath := filepath.Join(dir, "sub", "index.json")

	idx := &Index{
		SchemaVersion: 1,
		GeneratedAt:   "2026-01-01T00:00:00Z",
		Skills: []SkillEntry{
			{Name: "test", Source: "test"},
		},
	}
	if err := WriteIndex(outPath, idx); err != nil {
		t.Fatalf("WriteIndex: %v", err)
	}

	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}

	var parsed Index
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("parse output: %v", err)
	}
	if parsed.SchemaVersion != 1 {
		t.Errorf("schemaVersion = %d, want 1", parsed.SchemaVersion)
	}
	if len(parsed.Skills) != 1 {
		t.Errorf("got %d skills, want 1", len(parsed.Skills))
	}
}

func TestBuildIndex_WithAudit(t *testing.T) {
	source := t.TempDir()
	// A clean skill — no dangerous patterns.
	createSkill(t, source, "safe-skill", "---\nname: safe-skill\ndescription: A safe skill\n---\n# Safe content\nJust helpful tips.")

	idx, err := BuildIndex(source, false, true)
	if err != nil {
		t.Fatalf("BuildIndex with audit: %v", err)
	}
	if len(idx.Skills) != 1 {
		t.Fatalf("got %d skills, want 1", len(idx.Skills))
	}

	s := idx.Skills[0]
	if s.RiskScore == nil {
		t.Fatal("riskScore should not be nil when audit=true")
	}
	if *s.RiskScore != 0 {
		t.Errorf("riskScore = %d, want 0 for clean skill", *s.RiskScore)
	}
	if s.RiskLabel != "clean" {
		t.Errorf("riskLabel = %q, want 'clean'", s.RiskLabel)
	}
	if s.AuditedAt == "" {
		t.Error("auditedAt should be set when audit=true")
	}

	// Verify JSON serialization includes risk fields.
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if _, ok := raw["riskScore"]; !ok {
		t.Error("riskScore should be present in JSON (even when 0)")
	}
	if _, ok := raw["riskLabel"]; !ok {
		t.Error("riskLabel should be present in JSON")
	}
	if _, ok := raw["auditedAt"]; !ok {
		t.Error("auditedAt should be present in JSON")
	}
}

func TestBuildIndex_WithoutAudit(t *testing.T) {
	source := t.TempDir()
	createSkill(t, source, "my-skill", "---\nname: my-skill\n---\n# Content")

	idx, err := BuildIndex(source, false, false)
	if err != nil {
		t.Fatalf("BuildIndex without audit: %v", err)
	}
	if len(idx.Skills) != 1 {
		t.Fatalf("got %d skills, want 1", len(idx.Skills))
	}

	s := idx.Skills[0]
	if s.RiskScore != nil {
		t.Errorf("riskScore should be nil when audit not requested, got %d", *s.RiskScore)
	}
	if s.RiskLabel != "" {
		t.Errorf("riskLabel should be empty when audit not requested, got %q", s.RiskLabel)
	}
	if s.AuditedAt != "" {
		t.Errorf("auditedAt should be empty when audit not requested, got %q", s.AuditedAt)
	}

	// Verify JSON omits risk fields.
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	for _, key := range []string{"riskScore", "riskLabel", "auditedAt"} {
		if _, ok := raw[key]; ok {
			t.Errorf("audit field %q should not be in JSON when audit=false", key)
		}
	}
}

func TestWriteIndex_NilIndex(t *testing.T) {
	if err := WriteIndex("/tmp/should-not-exist.json", nil); err == nil {
		t.Fatal("expected error for nil index")
	}
}

func TestBuildIndex_YAMLBlockDescriptionsAndComments(t *testing.T) {
	source := t.TempDir()
	createSkill(t, source, "inline", "---\nname: inline\ndescription: Paint watercolors\n---\n# Body")
	createSkill(t, source, "literal-strip", "---\nname: literal-strip\ndescription: |-\n  Paint watercolors\n---\n# Body")
	createSkill(t, source, "folded-strip", "---\nname: folded-strip\ndescription: >-\n  Paint\n  watercolors\n---\n# Body")
	createSkill(t, source, "commented", "---\nname: commented\ndescription: Paint watercolors # backstage\ntags: art, paint # backstage\n---\n# Body")

	idx, err := BuildIndex(source, false, false)
	if err != nil {
		t.Fatalf("BuildIndex: %v", err)
	}
	if len(idx.Skills) != 4 {
		t.Fatalf("got %d skills, want 4", len(idx.Skills))
	}

	byName := make(map[string]SkillEntry, len(idx.Skills))
	for _, s := range idx.Skills {
		byName[s.Name] = s
	}
	for _, name := range []string{"inline", "literal-strip", "folded-strip", "commented"} {
		if got := byName[name].Description; got != "Paint watercolors" {
			t.Errorf("%s description = %q, want %q", name, got, "Paint watercolors")
		}
	}
	if !slices.Equal(byName["commented"].Tags, []string{"art", "paint"}) {
		t.Errorf("commented tags = %v, want [art paint]", byName["commented"].Tags)
	}
}

func TestBuildIndex_RelativeLocalSourceFallsBackToRelPath(t *testing.T) {
	source := t.TempDir()
	absOrigin := filepath.Join(t.TempDir(), "abs-guide")
	createSkill(t, source, "rel-guide", "---\nname: rel-guide\ndescription: Relative install\n---\n# Rel")
	createSkill(t, source, "abs-guide", "---\nname: abs-guide\ndescription: Absolute install\n---\n# Abs")
	createSkill(t, source, "remote-guide", "---\nname: remote-guide\ndescription: Remote install\n---\n# Remote")

	store := install.NewMetadataStore()
	store.Set("rel-guide", &install.MetadataEntry{Source: "./vendor/guide", Type: "local"})
	store.Set("abs-guide", &install.MetadataEntry{Source: absOrigin, Type: "local"})
	store.Set("remote-guide", &install.MetadataEntry{Source: "github.com/org/repo/remote-guide", Type: "github-subdir"})
	if err := store.Save(source); err != nil {
		t.Fatalf("save metadata: %v", err)
	}

	idx, err := BuildIndex(source, false, false)
	if err != nil {
		t.Fatalf("BuildIndex: %v", err)
	}
	byName := make(map[string]SkillEntry, len(idx.Skills))
	for _, s := range idx.Skills {
		byName[s.Name] = s
	}

	if got := byName["rel-guide"].Source; got != "rel-guide" {
		t.Errorf("rel-guide source = %q, want %q", got, "rel-guide")
	}
	if got := byName["abs-guide"].Source; got != absOrigin {
		t.Errorf("abs-guide source = %q, want %q", got, absOrigin)
	}
	if got := byName["remote-guide"].Source; got != "github.com/org/repo/remote-guide" {
		t.Errorf("remote-guide source = %q, want %q", got, "github.com/org/repo/remote-guide")
	}
}

func TestBuildIndex_DotLocalSourceFallsBackToRelPath(t *testing.T) {
	for _, recorded := range []string{".", ".."} {
		t.Run(recorded, func(t *testing.T) {
			source := t.TempDir()
			createSkill(t, source, "guide", "---\nname: guide\ndescription: Relative install\n---\n# Guide")

			store := install.NewMetadataStore()
			store.Set("guide", &install.MetadataEntry{Source: recorded, Type: "local"})
			if err := store.Save(source); err != nil {
				t.Fatalf("save metadata: %v", err)
			}

			idx, err := BuildIndex(source, false, false)
			if err != nil {
				t.Fatalf("BuildIndex: %v", err)
			}
			if got := idx.Skills[0].Source; got != "guide" {
				t.Errorf("source = %q, want %q", got, "guide")
			}
		})
	}
}

// A skill the user wrote must not be published with the source of an installed
// skill of the same name (#1486): installing it from the hub would fetch the
// other one.
func TestPublishedSource_IsNotBorrowedFromANamesake(t *testing.T) {
	source := t.TempDir()
	const content = "---\nname: pdf\ndescription: d\n---\n"
	for _, name := range []string{"pdf", "mine/pdf", "_team/pdf", "grp/doc", "other/doc"} {
		createSkill(t, source, name, content)
	}
	if err := os.MkdirAll(filepath.Join(source, "_team", ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	// "doc" is a record from before records were keyed by path.
	records := `{"version":1,"entries":{
		"pdf":{"source":"acme/vendor/pdf"},
		"doc":{"source":"acme/vendor/doc","group":"grp"},
		"_team":{"source":"acme/team","tracked":true}}}`
	if err := os.WriteFile(filepath.Join(source, ".metadata.json"), []byte(records), 0644); err != nil {
		t.Fatal(err)
	}

	idx, err := BuildIndex(source, true, false)
	if err != nil {
		t.Fatal(err)
	}
	index := map[string]string{}
	for _, skill := range idx.Skills {
		rel := skill.RelPath
		if rel == "" { // left out when it equals the source
			rel = skill.Source
		}
		index[rel] = skill.Source
	}
	wantIndex := map[string]string{
		"pdf": "acme/vendor/pdf", "grp/doc": "acme/vendor/doc",
		"mine/pdf": "mine/pdf", "other/doc": "other/doc", "_team/pdf": "_team/pdf",
	}
	if !maps.Equal(index, wantIndex) {
		t.Errorf("index sources = %v, want %v", index, wantIndex)
	}

	entries, err := DraftCandidates(source)
	if err != nil {
		t.Fatal(err)
	}
	draft := map[string]string{}
	for _, entry := range entries {
		draft[filepath.ToSlash(entry.ID)] = field(entry.Data, "source")
	}
	wantDraft := map[string]string{
		"pdf": "acme/vendor/pdf", "grp/doc": "acme/vendor/doc", "_team/pdf": "acme/team",
		"mine/pdf": filepath.Join(source, "mine", "pdf"), "other/doc": filepath.Join(source, "other", "doc"),
	}
	if !maps.Equal(draft, wantDraft) {
		t.Errorf("draft sources = %v, want %v", draft, wantDraft)
	}
}

// A folder with a dot reads as a host, so its skills are published as ./ paths,
// which the search and the dashboard import both resolve against sourcePath.
func TestBuildIndex_DottedFolderImportsAsLocal(t *testing.T) {
	source := t.TempDir()
	createSkill(t, source, "team.one/sub/authored", "---\nname: authored\ndescription: d\n---\n")
	createSkill(t, source, "top.level", "---\nname: top.level\ndescription: d\n---\n")
	idx, err := BuildIndex(source, false, false)
	if err != nil {
		t.Fatal(err)
	}
	// A single name cannot be a host, and released versions resolve it as it is.
	want := map[string]string{"authored": "./team.one/sub/authored", "top.level": "top.level"}
	for _, s := range idx.Skills {
		if s.Source != want[s.Name] {
			t.Errorf("%s source = %q, want %q", s.Name, s.Source, want[s.Name])
		}
	}
	raw, err := json.Marshal(idx)
	if err != nil {
		t.Fatal(err)
	}
	draft, err := ImportDraft(raw)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range draft.Entries {
		name := field(e.Data, "name")
		if got, want := field(e.Data, "source"), filepath.Join(source, want[name]); got != want {
			t.Errorf("imported %s source = %q, want %q", name, got, want)
		}
	}
}

// The dashboard's candidates and the index describe a skill the same way.
func TestIndexAndCandidates_AgreeOnTextAndLocalSource(t *testing.T) {
	source := t.TempDir()
	for name, front := range map[string]string{
		"comment": "description: Paint watercolors # backstage",
		"literal": "description: |\n  Paint\n  watercolors",
		"number":  "description: 1.10\ntags: 1.10",
		"broken":  "argument-hint: [file] [mode]\ndescription: |\n  Paint\n  watercolors",
	} {
		createSkill(t, source, name, "---\nname: "+name+"\n"+front+"\n---\n")
	}
	store := install.NewMetadataStore()
	store.Set("comment", &install.MetadataEntry{Source: "./vendor/comment", Type: "local"})
	if err := store.Save(source); err != nil {
		t.Fatal(err)
	}

	idx, err := BuildIndex(source, false, false)
	if err != nil {
		t.Fatal(err)
	}
	candidates, err := DraftCandidates(source)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"comment": "Paint watercolors", "literal": "Paint watercolors", "number": "1.10", "broken": "Paint watercolors"}
	for _, s := range idx.Skills {
		if s.Description != want[s.Name] {
			t.Errorf("index %s description = %q, want %q", s.Name, s.Description, want[s.Name])
		}
		if s.Name == "number" && !slices.Equal(s.Tags, []string{"1.10"}) {
			t.Errorf("number tags = %v", s.Tags)
		}
	}
	for _, c := range candidates {
		name := field(c.Data, "name")
		if got := field(c.Data, "description"); got != want[name] {
			t.Errorf("candidate %s description = %q, want %q", name, got, want[name])
		}
		if got := field(c.Data, "source"); got != filepath.Join(source, name) {
			t.Errorf("candidate %s source = %q", name, got)
		}
	}
}

// An index is made to be published.
func TestBuildIndex_HoldsNoLogin(t *testing.T) {
	source := t.TempDir()
	if err := os.MkdirAll(filepath.Join(source, "x"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "x", "SKILL.md"), []byte("---\nname: x\n---\nX."), 0644); err != nil {
		t.Fatal(err)
	}
	store := install.NewMetadataStore()
	store.Set("x", &install.MetadataEntry{Source: "https://user:s3cret@example.com/o/r.git/x", RepoURL: "https://user:s3cret@example.com/o/r.git", Subdir: "x"})
	if err := store.Save(source); err != nil {
		t.Fatal(err)
	}
	idx, err := BuildIndex(source, true, false)
	if err != nil || len(idx.Skills) != 1 {
		t.Fatalf("BuildIndex: %v, %+v", err, idx)
	}
	if got := idx.Skills[0]; got.Source != "https://example.com/o/r.git/x" || got.RepoURL != "https://example.com/o/r.git" {
		t.Errorf("source = %q, repoUrl = %q, want both without the login", got.Source, got.RepoURL)
	}
}
