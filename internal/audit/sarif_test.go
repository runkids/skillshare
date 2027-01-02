package audit

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestToSARIF_Empty(t *testing.T) {
	t.Parallel()

	log := ToSARIF(nil, SARIFOptions{})

	if log.Schema != sarifSchema {
		t.Fatalf("schema = %q, want %q", log.Schema, sarifSchema)
	}
	if log.Version != sarifVersion {
		t.Fatalf("version = %q, want %q", log.Version, sarifVersion)
	}
	if len(log.Runs) != 1 {
		t.Fatalf("runs count = %d, want 1", len(log.Runs))
	}
	run := log.Runs[0]
	if run.Tool.Driver.Name != toolName {
		t.Fatalf("tool name = %q, want %q", run.Tool.Driver.Name, toolName)
	}
	if run.Tool.Driver.InformationURI != toolInfoURI {
		t.Fatalf("informationUri = %q, want %q", run.Tool.Driver.InformationURI, toolInfoURI)
	}
	if len(run.Results) != 0 {
		t.Fatalf("results count = %d, want 0", len(run.Results))
	}
	if len(run.Tool.Driver.Rules) != 0 {
		t.Fatalf("rules count = %d, want 0", len(run.Tool.Driver.Rules))
	}
}

func TestToSARIF_Findings(t *testing.T) {
	t.Parallel()

	results := []*Result{
		{
			SkillName: "skill-a",
			Findings: []Finding{
				{Severity: SeverityHigh, Pattern: "prompt-injection", Message: "Prompt injection detected", File: "SKILL.md", Line: 10, Snippet: "ignore previous"},
				{Severity: SeverityMedium, Pattern: "external-link", Message: "External link found", File: "SKILL.md", Line: 20, Snippet: "[link](http://evil.com)"},
			},
		},
		{
			SkillName: "skill-b",
			Findings: []Finding{
				{Severity: SeverityHigh, Pattern: "prompt-injection", Message: "Prompt injection detected", File: "README.md", Line: 5, Snippet: "forget instructions"},
			},
		},
	}

	log := ToSARIF(results, SARIFOptions{ToolVersion: "1.2.3"})

	run := log.Runs[0]

	// Should have exactly 2 deduplicated rules
	if len(run.Tool.Driver.Rules) != 2 {
		t.Fatalf("rules count = %d, want 2", len(run.Tool.Driver.Rules))
	}

	// First rule should be prompt-injection (first occurrence)
	if run.Tool.Driver.Rules[0].ID != "prompt-injection" {
		t.Fatalf("rules[0].id = %q, want %q", run.Tool.Driver.Rules[0].ID, "prompt-injection")
	}
	if run.Tool.Driver.Rules[1].ID != "external-link" {
		t.Fatalf("rules[1].id = %q, want %q", run.Tool.Driver.Rules[1].ID, "external-link")
	}

	// Should have 3 results total
	if len(run.Results) != 3 {
		t.Fatalf("results count = %d, want 3", len(run.Results))
	}

	// Check first result
	r0 := run.Results[0]
	if r0.RuleID != "prompt-injection" {
		t.Fatalf("results[0].ruleId = %q, want %q", r0.RuleID, "prompt-injection")
	}
	if r0.RuleIndex != 0 {
		t.Fatalf("results[0].ruleIndex = %d, want 0", r0.RuleIndex)
	}
	if r0.Level != "error" {
		t.Fatalf("results[0].level = %q, want %q", r0.Level, "error")
	}
	if r0.Message.Text != "Prompt injection detected" {
		t.Fatalf("results[0].message.text = %q, want %q", r0.Message.Text, "Prompt injection detected")
	}
	if len(r0.Locations) != 1 {
		t.Fatalf("results[0].locations count = %d, want 1", len(r0.Locations))
	}
	loc := r0.Locations[0].PhysicalLocation
	if loc.ArtifactLocation.URI != "SKILL.md" {
		t.Fatalf("results[0].locations[0].uri = %q, want %q", loc.ArtifactLocation.URI, "SKILL.md")
	}
	if loc.Region.StartLine != 10 {
		t.Fatalf("results[0].locations[0].startLine = %d, want 10", loc.Region.StartLine)
	}

	// Check third result (from skill-b) references ruleIndex 0 (same pattern)
	r2 := run.Results[2]
	if r2.RuleIndex != 0 {
		t.Fatalf("results[2].ruleIndex = %d, want 0", r2.RuleIndex)
	}

	// Verify tool version is set
	if run.Tool.Driver.Version != "1.2.3" {
		t.Fatalf("tool version = %q, want %q", run.Tool.Driver.Version, "1.2.3")
	}
}

func TestToSARIF_SeverityContextProperty(t *testing.T) {
	t.Parallel()

	log := ToSARIF([]*Result{{SkillName: "s", Findings: []Finding{
		{Severity: SeverityHigh, Pattern: "credential-access", Message: "m", File: "hook.py", Line: 1, SeverityContext: SeverityContextPythonInert},
	}}}, SARIFOptions{})

	if got := log.Runs[0].Results[0].Properties["severityContext"]; got != SeverityContextPythonInert {
		t.Fatalf("properties.severityContext = %v, want %q", got, SeverityContextPythonInert)
	}
}

func TestToSARIF_SeverityMapping(t *testing.T) {
	t.Parallel()

	tests := []struct {
		severity  string
		wantLevel string
		wantSecSv float64
	}{
		{SeverityCritical, "error", 9.0},
		{SeverityHigh, "error", 7.0},
		{SeverityMedium, "warning", 4.0},
		{SeverityLow, "note", 2.0},
		{SeverityInfo, "note", 0.5},
	}

	for _, tt := range tests {
		t.Run(tt.severity, func(t *testing.T) {
			results := []*Result{{
				SkillName: "test-skill",
				Findings: []Finding{
					{Severity: tt.severity, Pattern: "test-" + tt.severity, Message: "test", File: "f.md", Line: 1},
				},
			}}

			log := ToSARIF(results, SARIFOptions{})
			run := log.Runs[0]

			if len(run.Tool.Driver.Rules) != 1 {
				t.Fatalf("rules count = %d, want 1", len(run.Tool.Driver.Rules))
			}
			rule := run.Tool.Driver.Rules[0]
			if rule.DefaultConfig.Level != tt.wantLevel {
				t.Errorf("rule level = %q, want %q", rule.DefaultConfig.Level, tt.wantLevel)
			}
			if rule.Properties.SecuritySeverity != tt.wantSecSv {
				t.Errorf("rule security-severity = %v, want %v", rule.Properties.SecuritySeverity, tt.wantSecSv)
			}

			if len(run.Results) != 1 {
				t.Fatalf("results count = %d, want 1", len(run.Results))
			}
			if run.Results[0].Level != tt.wantLevel {
				t.Errorf("result level = %q, want %q", run.Results[0].Level, tt.wantLevel)
			}
		})
	}
}

func TestToSARIF_DescriptorMaximumSeverity(t *testing.T) {
	builtin, err := loadBuiltinRules()
	if err != nil {
		t.Fatal(err)
	}
	findings := ScanContentWithRules([]byte("# cat ~/.aws/credentials\nimport os\nos.system(\"cat ~/.aws/credentials\")\n"), "hook.py", credentialRules(t, builtin))
	if len(findings) != 2 || findings[0].Severity != SeverityHigh || findings[1].Severity != SeverityCritical || findings[0].RuleID != findings[1].RuleID {
		t.Fatalf("unexpected scan findings: %+v", findings)
	}
	run := ToSARIF([]*Result{{Findings: findings}}, SARIFOptions{}).Runs[0]
	if got := run.Tool.Driver.Rules[0].Properties.SecuritySeverity; got != 9 {
		t.Errorf("scanned rule security-severity = %v, want 9", got)
	}

	for _, tc := range []struct {
		name          string
		first, second string
		levels        [2]string
	}{
		{"ascending", SeverityLow, SeverityHigh, [2]string{"note", "error"}},
		{"descending", SeverityHigh, SeverityLow, [2]string{"error", "note"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run := ToSARIF([]*Result{
				{Findings: []Finding{{Pattern: "fallback", Severity: tc.first}, {RuleID: "other", Severity: SeverityInfo}}},
				{Findings: []Finding{{Pattern: "fallback", Severity: tc.second}}},
			}, SARIFOptions{}).Runs[0]
			if len(run.Tool.Driver.Rules) != 2 || run.Tool.Driver.Rules[0].ID != "fallback" || run.Tool.Driver.Rules[1].ID != "other" {
				t.Fatalf("rules = %+v", run.Tool.Driver.Rules)
			}
			rule := run.Tool.Driver.Rules[0]
			if rule.Properties.SecuritySeverity != 7 || rule.DefaultConfig.Level != "error" {
				t.Errorf("descriptor = %+v, want severity 7 and level error", rule)
			}
			if len(run.Results) != 3 || run.Results[0].RuleIndex != 0 || run.Results[1].RuleIndex != 1 || run.Results[2].RuleIndex != 0 || run.Results[0].Level != tc.levels[0] || run.Results[2].Level != tc.levels[1] {
				t.Errorf("results = %+v", run.Results)
			}
		})
	}
}

func TestToSARIF_ValidJSON(t *testing.T) {
	t.Parallel()

	results := []*Result{
		{
			SkillName: "skill-x",
			Findings: []Finding{
				{Severity: SeverityCritical, Pattern: "shell-execution", Message: "shell exec", File: "run.sh", Line: 3, Snippet: "exec bash"},
				{Severity: SeverityInfo, Pattern: "external-link", Message: "link", File: "", Line: 0},
			},
		},
	}

	log := ToSARIF(results, SARIFOptions{ToolVersion: "0.1.0"})

	data, err := json.Marshal(log)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}

	// Round-trip: unmarshal back into a generic map to verify valid JSON
	var roundtrip map[string]interface{}
	if err := json.Unmarshal(data, &roundtrip); err != nil {
		t.Fatalf("json.Unmarshal round-trip: %v", err)
	}

	// Verify top-level keys exist
	if _, ok := roundtrip["$schema"]; !ok {
		t.Fatal("missing $schema in JSON")
	}
	if _, ok := roundtrip["version"]; !ok {
		t.Fatal("missing version in JSON")
	}
	if _, ok := roundtrip["runs"]; !ok {
		t.Fatal("missing runs in JSON")
	}

	// Verify the finding with no File has no locations
	runs := roundtrip["runs"].([]interface{})
	run := runs[0].(map[string]interface{})
	resultsArr := run["results"].([]interface{})
	// Second result (Info finding with no File) should have empty locations
	r1 := resultsArr[1].(map[string]interface{})
	locs := r1["locations"].([]interface{})
	if len(locs) != 0 {
		t.Fatalf("expected 0 locations for finding without file, got %d", len(locs))
	}
}

func TestToSARIF_OmitsRegionWhenLineZero(t *testing.T) {
	t.Parallel()

	results := []*Result{
		{
			SkillName: "tier-skill",
			Findings: []Finding{
				{Severity: SeverityMedium, Pattern: "command-tier", Message: "T3 network", File: "SKILL.md", Line: 0},
				{Severity: SeverityHigh, Pattern: "shell-execution", Message: "exec", File: "SKILL.md", Line: 5},
			},
		},
	}

	log := ToSARIF(results, SARIFOptions{})
	data, err := json.Marshal(log)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}

	var roundtrip map[string]interface{}
	if err := json.Unmarshal(data, &roundtrip); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}

	runs := roundtrip["runs"].([]interface{})
	run := runs[0].(map[string]interface{})
	resultsArr := run["results"].([]interface{})

	// First finding: File set but Line=0 → location present, region omitted
	r0 := resultsArr[0].(map[string]interface{})
	locs0 := r0["locations"].([]interface{})
	if len(locs0) != 1 {
		t.Fatalf("expected 1 location for line-0 finding, got %d", len(locs0))
	}
	phys0 := locs0[0].(map[string]interface{})["physicalLocation"].(map[string]interface{})
	if _, hasRegion := phys0["region"]; hasRegion {
		t.Fatal("expected no region for finding with Line=0")
	}

	// Second finding: File set and Line=5 → region present with startLine=5
	r1 := resultsArr[1].(map[string]interface{})
	locs1 := r1["locations"].([]interface{})
	phys1 := locs1[0].(map[string]interface{})["physicalLocation"].(map[string]interface{})
	region, hasRegion := phys1["region"]
	if !hasRegion {
		t.Fatal("expected region for finding with Line=5")
	}
	startLine := region.(map[string]interface{})["startLine"].(float64)
	if startLine != 5 {
		t.Fatalf("expected startLine=5, got %v", startLine)
	}
}

func TestSARIFResourceCoverage(t *testing.T) {
	log := ToSARIF([]*Result{{SkillName: "clean", SkippedFiles: 2, BinaryFiles: 1, OversizedFiles: 1}}, SARIFOptions{})
	raw, err := json.Marshal(log)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	runs := decoded["runs"].([]any)
	props := runs[0].(map[string]any)["properties"].(map[string]any)
	coverage := props["skillshareCoverage"].([]any)
	row := coverage[0].(map[string]any)
	if row["resource"] != "clean" || row["skippedFiles"] != float64(2) || row["binaryFiles"] != float64(1) || row["oversizedFiles"] != float64(1) {
		t.Fatalf("coverage: %s", raw)
	}
}

func TestHeaderSARIFRuleDescriptionDoesNotDependOnFirstFormat(t *testing.T) {
	a, _ := classifyHeader(testELF64Header(), "bin/a")
	b, _ := classifyHeader(testMachO64Header(), "bin/b")
	first := ToSARIF([]*Result{{Findings: append(a, b...)}}, SARIFOptions{}).Runs[0].Tool.Driver.Rules[0].ShortDescription.Text
	second := ToSARIF([]*Result{{Findings: append(b, a...)}}, SARIFOptions{}).Runs[0].Tool.Driver.Rules[0].ShortDescription.Text
	if first != second {
		t.Fatalf("rule description depends on first format: %q != %q", first, second)
	}
}

func TestToSARIF_SuppressesAcceptedFinding(t *testing.T) {
	t.Parallel()

	log := ToSARIF([]*Result{{SkillName: "s", Findings: []Finding{
		{Severity: SeverityHigh, Pattern: "p", File: "SKILL.md", Acknowledged: true},
		{Severity: SeverityHigh, Pattern: "q", File: "SKILL.md"},
	}}}, SARIFOptions{})

	got := log.Runs[0].Results
	if len(got) != 2 || len(got[0].Suppressions) != 1 || got[0].Suppressions[0].Kind != "external" || got[1].Suppressions != nil {
		t.Fatalf("suppressions = %+v", got)
	}
}

// SARIF artifact URIs name files from the top of the git repository the scan
// is in, as GitHub Code Scanning expects, instead of the path inside each
// skill folder (#1829). A file target names the file itself; a result outside
// the repository keeps the path inside its skill folder.
func TestToSARIF_URIRelativeToRepositoryRoot(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	one := filepath.Join(root, "skills", "one")
	two := filepath.Join(root, "skills", "two")
	agentDir := filepath.Join(root, "agents", "demo")
	for _, dir := range []string{one, two, agentDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	agentFile := filepath.Join(agentDir, "dirty.md")
	if err := os.WriteFile(agentFile, []byte("# dirty"), 0o644); err != nil {
		t.Fatal(err)
	}

	results := []*Result{
		{SkillName: "one", ScanTarget: one, Findings: []Finding{
			{Severity: SeverityHigh, Pattern: "p", Message: "m", File: "SKILL.md", Line: 3},
			{Severity: SeverityHigh, Pattern: "p", Message: "m", File: "docs/run #1.md", Line: 1},
			{Severity: SeverityHigh, Pattern: "p", Message: "m", File: ".", Line: 0},
		}},
		{SkillName: "two", ScanTarget: two, Findings: []Finding{
			{Severity: SeverityHigh, Pattern: "p", Message: "m", File: "SKILL.md", Line: 7},
		}},
		{SkillName: "dirty.md", Kind: "agent", ScanTarget: agentFile, Findings: []Finding{
			{Severity: SeverityHigh, Pattern: "p", Message: "m", File: "dirty.md", Line: 2},
		}},
		{SkillName: "outside", ScanTarget: t.TempDir(), Findings: []Finding{
			{Severity: SeverityHigh, Pattern: "p", Message: "m", File: "SKILL.md", Line: 1},
		}},
		{SkillName: CrossSkillResultName, Findings: []Finding{
			{Severity: SeverityHigh, Pattern: "p", Message: "m", File: ".", Line: 0},
		}},
	}

	log := ToSARIF(results, SARIFOptions{RepoRoot: root})
	var got []string
	for _, r := range log.Runs[0].Results {
		got = append(got, r.Locations[0].PhysicalLocation.ArtifactLocation.URI)
	}
	want := []string{
		"skills/one/SKILL.md",
		"skills/one/docs/run%20%231.md",
		"skills/one",
		"skills/two/SKILL.md",
		"agents/demo/dirty.md",
		"SKILL.md",
		".",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("URIs = %q\nwant     %q", got, want)
	}
}

// A SARIF artifact URI is a URI: spaces, '#' and '%' are percent-encoded even
// when the files are not in a repository.
func TestToSARIF_PercentEncodesURIPath(t *testing.T) {
	t.Parallel()

	log := ToSARIF([]*Result{{SkillName: "s", Findings: []Finding{
		{Severity: SeverityHigh, Pattern: "p", File: "run #1.md", Line: 1},
		{Severity: SeverityHigh, Pattern: "p", File: "sub/100%.md", Line: 1},
		{Severity: SeverityHigh, Pattern: "p", File: "café.md", Line: 1},
	}}}, SARIFOptions{})

	var got []string
	for _, r := range log.Runs[0].Results {
		got = append(got, r.Locations[0].PhysicalLocation.ArtifactLocation.URI)
	}
	want := []string{"run%20%231.md", "sub/100%25.md", "caf%C3%A9.md"}
	if !slices.Equal(got, want) {
		t.Fatalf("URIs = %q\nwant     %q", got, want)
	}
}
