package audit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// layerFile wraps the rules of a user layer; nil stays a missing file.
func layerFile(rules []yamlRule) *rulesFile {
	if rules == nil {
		return nil
	}
	return &rulesFile{Rules: rules}
}

func builtinIDs() map[string]bool {
	ids := make(map[string]bool)
	for _, r := range builtinYAML() {
		ids[r.ID] = true
	}
	return ids
}

func ruleByID(rules []yamlRule, id string) (yamlRule, bool) {
	for _, r := range rules {
		if r.ID == id {
			return r, true
		}
	}
	return yamlRule{}, false
}

func isOff(r yamlRule) bool { return r.Enabled != nil && !*r.Enabled }

// writeTestRules points SKILLSHARE_CONFIG at a temporary folder and writes its
// global audit-rules.yaml. It returns the path of that file.
func writeTestRules(t *testing.T, content string) string {
	t.Helper()
	resetForTest()
	t.Cleanup(resetForTest)
	cfgDir := t.TempDir()
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(cfgDir, "config.yaml"))
	path := filepath.Join(cfgDir, "audit-rules.yaml")
	if content != "" {
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return path
}

func TestMergeRuleLayers_BuiltinOffCoversRulesAddedLater(t *testing.T) {
	// A rule a later release ships is not named anywhere in the user file.
	base := append(builtinYAML(), yamlRule{ID: "added-later-0", Severity: "HIGH", Pattern: "added-later", Regex: "x"})
	global := &rulesFile{Builtin: boolPtr(false), Rules: []yamlRule{
		{ID: "insecure-http-0", Severity: "LOW"},
	}}

	merged, off := mergeRuleLayers(base, global, nil)

	for _, r := range merged {
		if !isOff(r) || !off[r.ID] {
			t.Errorf("rule %s should be switched off", r.ID)
		}
	}
	if len(off) != len(base) {
		t.Errorf("switched off %d rules, want %d", len(off), len(base))
	}
}

func TestMergeRuleLayers_BuiltinOffKeepsOwnRules(t *testing.T) {
	global := &rulesFile{Builtin: boolPtr(false), Rules: []yamlRule{
		{ID: "own-rule", Severity: "HIGH", Pattern: "own", Message: "own", Regex: "secret"},
		// Replacing a built-in rule with an own regex makes it the user's rule.
		{ID: "insecure-http-0", Severity: "LOW", Pattern: "insecure-http", Message: "own http", Regex: "http://"},
	}}

	merged, off := mergeRuleLayers(builtinYAML(), global, nil)

	for _, id := range []string{"own-rule", "insecure-http-0"} {
		r, ok := ruleByID(merged, id)
		if !ok || isOff(r) || off[id] {
			t.Errorf("%s should run while built-in rules are off", id)
		}
	}
	compiled, err := compileRules(merged)
	if err != nil {
		t.Fatal(err)
	}
	if len(compiled) != 2 {
		t.Errorf("compiled %d rules, want only the 2 own rules", len(compiled))
	}
}

func TestMergeRuleLayers_InnerLayerDecides(t *testing.T) {
	tests := []struct {
		name            string
		global, project *bool
		wantEnabled     bool
		wantSource      string
	}{
		{"default", nil, nil, true, BuiltinSourceDefault},
		{"global off", boolPtr(false), nil, false, BuiltinSourceGlobal},
		{"project turns back on", boolPtr(false), boolPtr(true), true, BuiltinSourceProject},
		{"project turns off", nil, boolPtr(false), false, BuiltinSourceProject},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			global := &rulesFile{Builtin: tc.global}
			project := &rulesFile{Builtin: tc.project}

			state := builtinState(global, project)
			_, off := mergeRuleLayers(builtinYAML(), global, project)

			if state.Enabled != tc.wantEnabled || state.Source != tc.wantSource {
				t.Errorf("state = %+v, want enabled=%v source=%s", state, tc.wantEnabled, tc.wantSource)
			}
			if (len(off) == 0) != tc.wantEnabled {
				t.Errorf("switched off %d rules with enabled=%v", len(off), tc.wantEnabled)
			}
			if state.Count != len(builtinYAML()) {
				t.Errorf("count = %d, want %d", state.Count, len(builtinYAML()))
			}
		})
	}
}

func TestSetBuiltinRules_TurningBackOnRestoresOverrides(t *testing.T) {
	path := writeTestRules(t, `rules:
  - id: insecure-http-0
    severity: LOW
  - id: shell-chain-0
    enabled: false
`)

	if err := SetBuiltinRules(path, false, true); err != nil {
		t.Fatal(err)
	}
	if err := SetBuiltinRules(path, true, true); err != nil {
		t.Fatal(err)
	}

	data, _ := os.ReadFile(path)
	if strings.Contains(string(data), "builtin:") {
		t.Errorf("turning back on to the inherited value should drop the key:\n%s", data)
	}
	rules, err := Rules()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]rule{}
	for _, r := range rules {
		seen[r.ID] = r
	}
	if r, ok := seen["insecure-http-0"]; !ok || r.Severity != SeverityLow {
		t.Errorf("severity override lost: %+v", r)
	}
	if _, ok := seen["shell-chain-0"]; ok {
		t.Error("per-rule disable lost")
	}
	if len(rules) != len(builtinYAML())-1 {
		t.Errorf("got %d rules, want all built-in rules but one", len(rules))
	}
}

func TestSetBuiltinRules_WritesOnlyADifference(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing", "audit-rules.yaml")
	if err := SetBuiltinRules(missing, true, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Error("matching the inherited value must not create a file")
	}

	// A project that turns the rules off while the global file already did
	// records nothing, so it follows the global choice later on.
	project := filepath.Join(dir, "project.yaml")
	if err := SetBuiltinRules(project, false, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(project); !os.IsNotExist(err) {
		t.Error("matching the global choice must not create a project file")
	}

	if err := SetBuiltinRules(project, true, false); err != nil {
		t.Fatal(err)
	}
	f, err := loadUserRulesFile(project)
	if err != nil || f == nil || f.Builtin == nil || !*f.Builtin {
		t.Fatalf("project should record builtin: true, got %+v, %v", f, err)
	}
}

func TestRuleMutations_KeepBuiltinKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit-rules.yaml")
	if err := SetBuiltinRules(path, false, true); err != nil {
		t.Fatal(err)
	}
	mutations := map[string]func() error{
		"ToggleRule":         func() error { return ToggleRule(path, "insecure-http-0", false) },
		"TogglePattern":      func() error { return TogglePattern(path, "credential-access", true) },
		"SetSeverity":        func() error { return SetSeverity(path, "shell-chain-0", "LOW") },
		"SetPatternSeverity": func() error { return SetPatternSeverity(path, "insecure-http", "INFO") },
	}
	for name, mutate := range mutations {
		if err := mutate(); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		f, err := loadUserRulesFile(path)
		if err != nil || f.Builtin == nil || *f.Builtin {
			t.Fatalf("%s dropped builtin: false: %+v, %v", name, f, err)
		}
	}
}

func TestRules_BuiltinOffRunsOnlyOwnRules(t *testing.T) {
	writeTestRules(t, `builtin: false
rules:
  - id: own-rule
    severity: HIGH
    pattern: own
    message: own
    regex: 'secret'
`)

	rules, err := Rules()
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != 1 || rules[0].ID != "own-rule" {
		t.Fatalf("got %d rules, want only own-rule", len(rules))
	}

	// Analyzers check their rule IDs against the disabled set; bundled
	// configuration rules are built-in rules too.
	disabled := DisabledRuleIDs()
	for id := range builtinIDs() {
		if !disabled[id] {
			t.Errorf("built-in rule %s missing from the disabled set", id)
		}
	}
	if disabled["own-rule"] {
		t.Error("own rule must stay enabled")
	}
}

func TestRulesWithProject_ProjectTurnsBuiltinBackOn(t *testing.T) {
	writeTestRules(t, "builtin: false\nrules: []\n")
	projectRoot := t.TempDir()
	projectPath := ProjectAuditRulesPath(projectRoot)
	if err := SetBuiltinRules(projectPath, true, false); err != nil {
		t.Fatal(err)
	}

	rules, err := RulesWithProject(projectRoot)
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != len(builtinYAML()) {
		t.Errorf("got %d rules, want all %d built-in rules", len(rules), len(builtinYAML()))
	}
	state, err := BuiltinRulesForProject(projectRoot)
	if err != nil || !state.Enabled || state.Source != BuiltinSourceProject {
		t.Errorf("state = %+v, %v", state, err)
	}
	if len(DisabledRuleIDsForProject(projectRoot)) != 0 {
		t.Error("project should disable no built-in rule")
	}
}

func TestListRules_MarksSwitchedOffRules(t *testing.T) {
	writeTestRules(t, `builtin: false
rules:
  - id: insecure-http-0
    severity: LOW
  - id: own-rule
    severity: HIGH
    pattern: own
    message: own
    regex: 'secret'
`)

	listed, err := ListRules()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range listed {
		own := r.ID == "own-rule"
		if r.Enabled != own || r.BuiltinOff == own {
			t.Errorf("%s: enabled=%v builtinOff=%v", r.ID, r.Enabled, r.BuiltinOff)
		}
		if r.ID == "insecure-http-0" && (r.Severity != SeverityLow || r.Source != "global") {
			t.Errorf("override hidden while off: %+v", r)
		}
	}
	state, err := BuiltinRules()
	if err != nil || state.Enabled || state.Source != BuiltinSourceGlobal {
		t.Errorf("state = %+v, %v", state, err)
	}
}
