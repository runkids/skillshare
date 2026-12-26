package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	xansi "github.com/charmbracelet/x/ansi"

	"skillshare/internal/audit"
)

func testARModel() arModel {
	rules := []audit.CompiledRule{
		{ID: "curl-pipe-shell-1", Pattern: "curl-pipe-shell", Severity: "CRITICAL", Enabled: true},
		{ID: "prompt-injection-1", Pattern: "prompt-injection", Severity: "HIGH", Enabled: false},
	}
	m := newARModel(rules, modeGlobal)
	m.width = 140
	return m
}

func TestAuditRulesTitleLine_ShowsCountsAndSeverityTabs(t *testing.T) {
	got := xansi.Strip(testARModel().renderTitleLine())
	for _, want := range []string{"skillshare audit rules", "global", "2 patterns", "2 rules", "All 2", "Crit 1", "Off 1"} {
		if !strings.Contains(got, want) {
			t.Errorf("title line %q is missing %q", got, want)
		}
	}
}

func TestAuditRulesReset_NoLeavesTheRulesAlone(t *testing.T) {
	next, _ := testARModel().Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("R")})
	m := next.(arModel)
	if !m.pendingReset || !strings.Contains(xansi.Strip(m.renderBottom()), "Reset all rules?") {
		t.Fatalf("R should ask on the key line; got %q", xansi.Strip(m.renderBottom()))
	}
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("n")})
	m = next.(arModel)
	if m.pendingReset || m.flashMsg != "" {
		t.Fatalf("n should cancel without resetting; pending=%v flash=%q", m.pendingReset, m.flashMsg)
	}
}

func TestAuditRulesShowPythonContext(t *testing.T) {
	r := audit.CompiledRule{ID: "credential-access-aws-credentials", Pattern: "credential-access", Severity: "CRITICAL", Enabled: true, Source: "builtin", SeverityContext: audit.SeverityContextPythonInert}
	outputs := map[string]string{
		"table": captureStdout(t, func() { _ = printAuditRulesTable([]audit.CompiledRule{r}) }),
		"tui":   xansi.Strip(testARModel().renderRuleDetail(arRuleItem{rule: r})),
	}
	for name, got := range outputs {
		if !strings.Contains(got, "HIGH in Python comments and docstrings") {
			t.Errorf("%s output does not show the Python context:\n%s", name, got)
		}
	}
	if !strings.Contains(outputs["tui"], "setting a severity applies it everywhere") {
		t.Errorf("rule detail does not say a chosen severity applies everywhere:\n%s", outputs["tui"])
	}
}

// The severity picker wrote an entry for a rule without a regex, and every scan
// failed on it.
func TestAuditRulesTUI_RefusesWhatHasNoEffect(t *testing.T) {
	m := testARModel()
	m.rulesPath = filepath.Join(t.TempDir(), "audit-rules.yaml")
	rule := arRuleItem{rule: audit.CompiledRule{ID: "tier-interpreter"}}
	group := arHeaderItem{group: audit.PatternGroup{}}
	for name, change := range map[string]func(){
		"rule severity":    func() { m.setSeverityForRule(rule, "HIGH") },
		"pattern severity": func() { m.setSeverityForPattern(group, "HIGH") },
		"pattern toggle":   func() { m.togglePattern(group) },
		"rule toggle":      func() { m.toggleRule(arRuleItem{rule: audit.CompiledRule{ID: "no-such-rule", Enabled: true}}) },
	} {
		change()
		if _, err := os.Stat(m.rulesPath); !os.IsNotExist(err) {
			t.Errorf("%s wrote the rules file: %v", name, err)
			os.Remove(m.rulesPath)
		}
	}
}

// Built-in checks that were turned off are listed together without a pattern.
func TestAuditRulesTUI_EnablesTheGroupWithoutAPattern(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, "config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(tmp, "state"))
	t.Setenv("HOME", tmp)

	m := testARModel()
	m.rulesPath = filepath.Join(tmp, "audit-rules.yaml")
	ids := []string{"dangling-link", "tier-interpreter"}
	if err := audit.ToggleRules(m.rulesPath, ids, false); err != nil {
		t.Fatal(err)
	}
	m.allRules = []audit.CompiledRule{{ID: ids[0]}, {ID: ids[1]}}
	m.togglePattern(arHeaderItem{group: audit.PatternGroup{Total: 2, Disabled: 2}})
	if data, err := os.ReadFile(m.rulesPath); err != nil || strings.Contains(string(data), "id:") {
		t.Errorf("rules file = %s, %v; want no entries left", data, err)
	}
}
