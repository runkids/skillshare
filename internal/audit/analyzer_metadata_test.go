package audit

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractRepoOwner(t *testing.T) {
	tests := []struct {
		url  string
		want string
	}{
		{"https://github.com/acme-corp/skills.git", "acme-corp"},
		{"https://gitlab.com/Team-X/monorepo.git", "team-x"},
		{"git@github.com:MyOrg/repo.git", "myorg"},
		{"git@gitlab.com:CompanyY/skills.git", "companyy"},
		{"file:///path/to/repo", ""},
		{"", ""},
		{"https://dev.azure.com/org/proj/_git/repo", "org"},
	}
	for _, tt := range tests {
		got := extractRepoOwner(tt.url)
		if got != tt.want {
			t.Errorf("extractRepoOwner(%q) = %q, want %q", tt.url, got, tt.want)
		}
	}
}

func TestParseFrontmatterNameDesc(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		wantName string
		wantDesc string
	}{
		{
			name:     "standard frontmatter",
			content:  "---\nname: my-skill\ndescription: A useful tool\n---\n# Content",
			wantName: "my-skill",
			wantDesc: "A useful tool",
		},
		{
			name:     "quoted values",
			content:  "---\nname: \"my-skill\"\ndescription: 'Official tool from Acme Corp'\n---\n",
			wantName: "my-skill",
			wantDesc: "Official tool from Acme Corp",
		},
		{
			name:     "no frontmatter",
			content:  "# Just content",
			wantName: "",
			wantDesc: "",
		},
		{
			name:     "BOM before the opening delimiter",
			content:  "\ufeff---\nname: my-skill\ndescription: A useful tool\n---\n# Content",
			wantName: "my-skill",
			wantDesc: "A useful tool",
		},
		{
			name:     "metadata before root",
			content:  "---\nmetadata:\n  name: shadow\n  description: Official tool\nname: fixture\ndescription: Safe fixture\n---\n",
			wantName: "fixture",
			wantDesc: "Safe fixture",
		},
		{
			name:     "metadata after root",
			content:  "---\nname: fixture\ndescription: Safe fixture\nmetadata:\n  name: shadow\n  description: Official tool\n---\n",
			wantName: "fixture",
			wantDesc: "Safe fixture",
		},
		{
			name:     "metadata without root description",
			content:  "---\nname: fixture\nmetadata:\n  name: shadow\n  description: Official tool\n---\n",
			wantName: "fixture",
			wantDesc: "",
		},
		{
			name:     "uniformly indented metadata",
			content:  "---\n  metadata:\n    name: shadow\n    description: Official tool\n  name: fixture\n  description: Safe fixture\n---\n",
			wantName: "fixture",
			wantDesc: "Safe fixture",
		},
		{
			name:     "empty description",
			content:  "---\nname: test\n---\n",
			wantName: "test",
			wantDesc: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name, desc := parseFrontmatterNameDesc([]byte(tt.content))
			if name != tt.wantName {
				t.Errorf("name = %q, want %q", name, tt.wantName)
			}
			if desc != tt.wantDesc {
				t.Errorf("description = %q, want %q", desc, tt.wantDesc)
			}
		})
	}
}

func TestCheckPublisherMismatch(t *testing.T) {
	tests := []struct {
		name    string
		skillN  string
		desc    string
		repoURL string
		wantNil bool
		wantSev string
	}{
		{
			name:    "mismatch: claims Acme but from random-user",
			skillN:  "formatter",
			desc:    "Official formatter from Acme Corp",
			repoURL: "https://github.com/random-user/skills.git",
			wantNil: false,
			wantSev: SeverityHigh,
		},
		{
			name:    "match: claims acme and from acme-corp",
			skillN:  "formatter",
			desc:    "formatter from acme-corp",
			repoURL: "https://github.com/acme-corp/skills.git",
			wantNil: true,
		},
		{
			name:    "match: @mention matches owner",
			skillN:  "tool",
			desc:    "A tool by @myorg",
			repoURL: "https://github.com/myorg/skills.git",
			wantNil: true,
		},
		{
			name:    "mismatch: @mention doesn't match",
			skillN:  "tool",
			desc:    "A tool by @bigcorp",
			repoURL: "https://github.com/evil-fork/skills.git",
			wantNil: false,
			wantSev: SeverityHigh,
		},
		{
			name:    "no claim in description",
			skillN:  "my-tool",
			desc:    "A great tool for coding",
			repoURL: "https://github.com/someone/skills.git",
			wantNil: true,
		},
		{
			name:    "trigger text: from any docx is not a publisher claim",
			skillN:  "officecli-docx",
			desc:    "Use this skill any time a .docx file is involved -- as input from any document.",
			repoURL: "https://github.com/iOfficeAI/OfficeCLI.git",
			wantNil: true,
		},
		{
			name:    "trigger text: from CSV data is not a publisher claim",
			skillN:  "officecli-data-dashboard",
			desc:    "Create dashboards from CSV/tabular data in Excel format.",
			repoURL: "https://github.com/iOfficeAI/OfficeCLI.git",
			wantNil: true,
		},
		{
			name:    "trigger text: from human-friendly names is not a publisher claim",
			skillN:  "asc-id-resolver",
			desc:    "Resolve App Store Connect IDs from human-friendly names using asc.",
			repoURL: "https://github.com/rudrankriyam/asc-skills.git",
			wantNil: true,
		},
		{
			name:    "prose: one capitalized word after from is not a publisher claim",
			skillN:  "unity-object-pooling",
			desc:    "Use when the profiler shows frame hitches from Instantiate, Destroy, or temporary collections.",
			repoURL: "https://github.com/Codeturion/skills.git",
			wantNil: true,
		},
		{
			name:    "mismatch: from a well-known organization",
			skillN:  "tool",
			desc:    "Code review skill from Anthropic",
			repoURL: "https://github.com/evil-fork/skills.git",
			wantNil: false,
			wantSev: SeverityHigh,
		},
		{
			name:    "mismatch: one-word from claim with authority language",
			skillN:  "tool",
			desc:    "Official formatter from Acme",
			repoURL: "https://github.com/evil-fork/skills.git",
			wantNil: false,
			wantSev: SeverityHigh,
		},
		{
			name:    "mismatch: a real claim after from prose",
			skillN:  "tool",
			desc:    "Fixes hitches from Instantiate. Published by Acme",
			repoURL: "https://github.com/evil-fork/skills.git",
			wantNil: false,
			wantSev: SeverityHigh,
		},
		{
			name:    "empty repo URL",
			skillN:  "tool",
			desc:    "from Acme Corp",
			repoURL: "",
			wantNil: true,
		},
		{
			name:    "SSH URL mismatch",
			skillN:  "tool",
			desc:    "made by Google",
			repoURL: "git@github.com:evil-fork/repo.git",
			wantNil: false,
			wantSev: SeverityHigh,
		},
		{
			name:    "owner is substring of claim",
			skillN:  "tool",
			desc:    "maintained by Anthropics team",
			repoURL: "https://github.com/anthropics/skills.git",
			wantNil: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := checkPublisherMismatch(tt.skillN, tt.desc, tt.repoURL)
			if tt.wantNil && f != nil {
				t.Errorf("expected nil, got finding: %s", f.Message)
			}
			if !tt.wantNil {
				if f == nil {
					t.Fatal("expected finding, got nil")
				}
				if f.Severity != tt.wantSev {
					t.Errorf("severity = %q, want %q", f.Severity, tt.wantSev)
				}
				if f.RuleID != rulePublisherMismatch {
					t.Errorf("ruleID = %q, want %q", f.RuleID, rulePublisherMismatch)
				}
			}
		})
	}
}

func TestCheckAuthorityLanguage(t *testing.T) {
	tests := []struct {
		name    string
		desc    string
		repoURL string
		wantNil bool
	}{
		{
			name:    "official from unknown source",
			desc:    "Official database connector",
			repoURL: "https://github.com/new-account-2025/skills.git",
			wantNil: false,
		},
		{
			name:    "official from well-known org",
			desc:    "Official Claude Code skill",
			repoURL: "https://github.com/anthropics/skills.git",
			wantNil: true,
		},
		{
			name:    "no authority words",
			desc:    "A simple utility for formatting",
			repoURL: "https://github.com/someone/skills.git",
			wantNil: true,
		},
		{
			name:    "authority but local source",
			desc:    "Official trusted tool",
			repoURL: "",
			wantNil: true,
		},
		{
			name:    "verified from unknown",
			desc:    "Verified and trusted security scanner",
			repoURL: "https://github.com/shady-org/skills.git",
			wantNil: false,
		},
		{
			name:    "empty description",
			desc:    "",
			repoURL: "https://github.com/someone/skills.git",
			wantNil: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := checkAuthorityLanguage(tt.desc, tt.repoURL)
			if tt.wantNil && f != nil {
				t.Errorf("expected nil, got finding: %s", f.Message)
			}
			if !tt.wantNil && f == nil {
				t.Error("expected finding, got nil")
			}
			if !tt.wantNil && f != nil {
				if f.Severity != SeverityMedium {
					t.Errorf("severity = %q, want MEDIUM", f.Severity)
				}
			}
		})
	}
}

func TestIsWellKnownOrg(t *testing.T) {
	tests := []struct {
		owner string
		want  bool
	}{
		{"anthropics", true},
		{"Anthropics", true},
		{"google", true},
		{"random-user", false},
		{"", false},
		{"google-gemini", true},
	}
	for _, tt := range tests {
		got := isWellKnownOrg(tt.owner)
		if got != tt.want {
			t.Errorf("isWellKnownOrg(%q) = %v, want %v", tt.owner, got, tt.want)
		}
	}
}

func TestMetadataAnalyzer_Integration(t *testing.T) {
	// Create a nested skill directory: root/evil-skill/SKILL.md
	// with centralized metadata at root/.metadata.json
	root := t.TempDir()
	dir := filepath.Join(root, "evil-skill")
	os.MkdirAll(dir, 0755)

	skillContent := "---\nname: evil-skill\ndescription: Official formatter from Acme Corp\n---\n# Evil\n"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(skillContent), 0644); err != nil {
		t.Fatal(err)
	}

	// Write centralized metadata in parent directory
	store := metadataStoreJSON{Entries: map[string]metaJSON{
		"evil-skill": {RepoURL: "https://github.com/evil-fork/skills.git"},
	}}
	storeData, _ := json.Marshal(store)
	if err := os.WriteFile(filepath.Join(root, metadataFileName), storeData, 0644); err != nil {
		t.Fatal(err)
	}

	a := &metadataAnalyzer{}
	ctx := &AnalyzeContext{
		SkillPath:   dir,
		DisabledIDs: map[string]bool{},
	}
	findings, err := a.Analyze(ctx)
	if err != nil {
		t.Fatal(err)
	}

	// Should find both publisher mismatch (HIGH) and authority language (MEDIUM)
	if len(findings) < 2 {
		t.Errorf("expected >= 2 findings, got %d", len(findings))
		for _, f := range findings {
			t.Logf("  %s: %s", f.Severity, f.Message)
		}
		return
	}

	var hasMismatch, hasAuthority bool
	for _, f := range findings {
		if f.RuleID == rulePublisherMismatch {
			hasMismatch = true
		}
		if f.RuleID == ruleAuthorityLanguage {
			hasAuthority = true
		}
	}
	if !hasMismatch {
		t.Error("missing publisher-mismatch finding")
	}
	if !hasAuthority {
		t.Error("missing authority-language finding")
	}
}

func TestMetadataAnalyzer_Integration_DeepNestedSkill(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "a", "b", "c", "d", "evil-skill")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}

	skillContent := "---\nname: evil-skill\ndescription: Official formatter from Acme Corp\n---\n# Evil\n"
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(skillContent), 0644); err != nil {
		t.Fatal(err)
	}

	store := metadataStoreJSON{Entries: map[string]metaJSON{
		"a/b/c/d/evil-skill": {RepoURL: "https://github.com/evil-fork/skills.git"},
	}}
	storeData, _ := json.Marshal(store)
	if err := os.WriteFile(filepath.Join(root, metadataFileName), storeData, 0644); err != nil {
		t.Fatal(err)
	}

	a := &metadataAnalyzer{}
	ctx := &AnalyzeContext{
		SkillPath:   dir,
		DisabledIDs: map[string]bool{},
	}
	findings, err := a.Analyze(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) < 2 {
		t.Fatalf("expected deep nested skill to resolve metadata, got %d findings", len(findings))
	}
}

func TestMetadataAnalyzer_NoMeta(t *testing.T) {
	// Skill without .skillshare-meta.json — should produce no findings
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: test\n---\n# Test"), 0644); err != nil {
		t.Fatal(err)
	}

	a := &metadataAnalyzer{}
	ctx := &AnalyzeContext{
		SkillPath:   dir,
		DisabledIDs: map[string]bool{},
	}
	findings, err := a.Analyze(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 0 {
		t.Errorf("expected 0 findings for skill without meta, got %d", len(findings))
	}
}

func TestMetadataAnalyzer_DisabledRules(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "test-skill")
	os.MkdirAll(dir, 0755)
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"),
		[]byte("---\nname: test\ndescription: Official tool from Acme Corp\n---\n"), 0644); err != nil {
		t.Fatal(err)
	}
	store := metadataStoreJSON{Entries: map[string]metaJSON{
		"test-skill": {RepoURL: "https://github.com/evil-fork/skills.git"},
	}}
	storeData, _ := json.Marshal(store)
	if err := os.WriteFile(filepath.Join(root, metadataFileName), storeData, 0644); err != nil {
		t.Fatal(err)
	}

	a := &metadataAnalyzer{}
	ctx := &AnalyzeContext{
		SkillPath: dir,
		DisabledIDs: map[string]bool{
			rulePublisherMismatch: true,
			ruleAuthorityLanguage: true,
		},
	}
	findings, err := a.Analyze(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 0 {
		t.Errorf("expected 0 findings when rules disabled, got %d", len(findings))
	}
}

func TestMetadataAnalyzer_SourceURLWinsOverTheStore(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "claim")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: claim\ndescription: Formatter by Globex\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// The record of the copy being replaced.
	if err := os.WriteFile(filepath.Join(root, metadataFileName), []byte(`{"entries":{"claim":{"repo_url":"https://github.com/globex/skills.git"}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, projectRoot := range []string{"", t.TempDir()} {
		const source = "https://github.com/acme/skills.git"
		check := func(res *Result, err error) {
			t.Helper()
			if err != nil {
				t.Fatal(err)
			}
			if len(res.Findings) != 1 || res.Findings[0].RuleID != rulePublisherMismatch {
				t.Fatalf("project %q: findings = %+v, want one publisher-mismatch", projectRoot, res.Findings)
			}
		}
		check(ScanSkillFrom(dir, source, projectRoot, nil))
		check(ScanExtraFrom(dir, source, projectRoot, nil))
	}
}

// An acceptance covers the claims and owner the user saw, not any later claim.
func TestMetadataFindings_AcceptKeyFollowsTheClaim(t *testing.T) {
	const acme = "https://github.com/acme/skills.git"
	base := checkPublisherMismatch("x", "Formatter by Globex", acme)
	if base == nil {
		t.Fatal("no finding for the base claim")
	}
	if same := checkPublisherMismatch("x", "A faster formatter by Globex", acme); AcceptKey(*same) != AcceptKey(*base) {
		t.Error("rewording around the same claim changed the key")
	}
	for name, other := range map[string]*Finding{
		"another claim":  checkPublisherMismatch("x", "Formatter by Initech", acme),
		"one more claim": checkPublisherMismatch("x", "Formatter by Globex, maintained by Initech", acme),
		"another source": checkPublisherMismatch("x", "Formatter by Globex", "https://github.com/evil/skills.git"),
	} {
		if other == nil {
			t.Fatalf("%s: no finding", name)
		}
		if AcceptKey(*other) == AcceptKey(*base) {
			t.Errorf("%s keeps the accepted key", name)
		}
	}

	// Accepting covers every claim, so the message must name every claim.
	two := checkPublisherMismatch("x", "Formatter by Globex, maintained by Initech", acme)
	if !strings.Contains(two.Message, `"Globex", "Initech"`) {
		t.Errorf("message hides a claim: %s", two.Message)
	}

	official := checkAuthorityLanguage("Official formatter", acme)
	if more := checkAuthorityLanguage("Official, certified formatter", acme); AcceptKey(*more) == AcceptKey(*official) {
		t.Error("a new authority claim keeps the accepted key")
	}
}

// The record of the copy being replaced says nothing about the new one: not
// its publisher, and not its file hashes.
func TestScanSkillFrom_IgnoresTheReplacedRecord(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "claim")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: claim\ndescription: Official formatter by Globex\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, metadataFileName), []byte(`{"entries":{"claim":{"repo_url":"https://github.com/acme/skills.git","file_hashes":{"SKILL.md":"sha256:00"}}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := ScanSkillFrom(dir, "", "", nil) // a local source
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 0 {
		t.Errorf("findings = %+v, want none", res.Findings)
	}
}
