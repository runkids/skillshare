package main

import (
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/audit"
	"skillshare/internal/config"
	"skillshare/internal/oplog"
)

func TestCmdAuditRules_WritesOpsLog_Global(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, "config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(tmp, "state"))
	t.Setenv("HOME", tmp)
	audit.ResetGlobalCache()
	t.Cleanup(audit.ResetGlobalCache)

	rules, err := audit.ListRules()
	if err != nil || len(rules) == 0 {
		t.Fatalf("ListRules() failed: %v (len=%d)", err, len(rules))
	}
	var ruleID, pattern string
	for _, r := range rules {
		if r.Pattern != "" {
			ruleID, pattern = r.ID, r.Pattern
			break
		}
	}
	if ruleID == "" {
		t.Fatal("no built-in rule with a pattern found")
	}

	steps := []struct {
		name string
		run  func() error
		want string
	}{
		{"init", func() error { return cmdAuditRulesInit(modeGlobal) }, "init"},
		{"disable", func() error { return cmdAuditRulesDisable(modeGlobal, []string{ruleID}) }, "disable"},
		{"enable", func() error { return cmdAuditRulesEnable(modeGlobal, []string{ruleID}) }, "enable"},
		{"disable-pattern", func() error { return cmdAuditRulesDisable(modeGlobal, []string{"--pattern", pattern}) }, "disable"},
		{"enable-pattern", func() error { return cmdAuditRulesEnable(modeGlobal, []string{"--pattern", pattern}) }, "enable"},
		{"severity", func() error { return cmdAuditRulesSeverity(modeGlobal, []string{ruleID, "low"}) }, "severity"},
		{"severity-pattern", func() error { return cmdAuditRulesSeverity(modeGlobal, []string{"--pattern", pattern, "medium"}) }, "severity"},
		{"reset", func() error { return cmdAuditRulesReset(modeGlobal) }, "reset"},
	}

	for _, step := range steps {
		if err := step.run(); err != nil {
			t.Fatalf("%s failed: %v", step.name, err)
		}
	}

	entries, err := oplog.Read(config.ConfigPath(), oplog.OpsFile, 0)
	if err != nil {
		t.Fatalf("oplog.Read failed: %v", err)
	}
	if len(entries) != len(steps) {
		t.Fatalf("got %d opslog entries, want %d: %+v", len(entries), len(steps), entries)
	}
	// oplog.Read returns newest-first.
	for i, step := range steps {
		e := entries[len(entries)-1-i]
		if e.Command != "audit-rules" || e.Status != "ok" {
			t.Errorf("%s: got cmd=%q status=%q, want audit-rules/ok", step.name, e.Command, e.Status)
		}
		if got := e.Args["action"]; got != step.want {
			t.Errorf("%s: got action=%v, want %q", step.name, got, step.want)
		}
		if got := e.Args["scope"]; got != "global" {
			t.Errorf("%s: got scope=%v, want global", step.name, got)
		}
	}
}

func TestCmdAuditRules_WritesOpsLog_Project(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, "config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(tmp, "state"))
	t.Setenv("HOME", tmp)
	audit.ResetGlobalCache()
	t.Cleanup(audit.ResetGlobalCache)

	projectDir := filepath.Join(tmp, "proj")
	if err := os.MkdirAll(filepath.Join(projectDir, ".skillshare"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(projectDir)

	if err := cmdAuditRulesDisable(modeProject, []string{"dangling-link"}); err != nil {
		t.Fatalf("project disable failed: %v", err)
	}

	entries, err := oplog.Read(config.ProjectConfigPath(projectDir), oplog.OpsFile, 0)
	if err != nil {
		t.Fatalf("oplog.Read failed: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("got %d project opslog entries, want 1: %+v", len(entries), entries)
	}
	if entries[0].Command != "audit-rules" || entries[0].Args["action"] != "disable" || entries[0].Args["scope"] != "project" {
		t.Fatalf("unexpected project entry: %+v", entries[0])
	}
}

func TestCmdAudit_InitRules_WritesOpsLog(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, "config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(tmp, "state"))
	t.Setenv("HOME", tmp)
	audit.ResetGlobalCache()
	t.Cleanup(audit.ResetGlobalCache)

	if err := cmdAudit([]string{"--init-rules", "-g"}); err != nil {
		t.Fatalf("global audit --init-rules failed: %v", err)
	}
	globalEntries, err := oplog.Read(config.ConfigPath(), oplog.OpsFile, 0)
	if err != nil {
		t.Fatalf("oplog.Read global failed: %v", err)
	}
	if len(globalEntries) != 1 || globalEntries[0].Command != "audit-rules" || globalEntries[0].Status != "ok" ||
		globalEntries[0].Args["action"] != "init" || globalEntries[0].Args["scope"] != "global" {
		t.Fatalf("unexpected global init entry: %+v", globalEntries)
	}

	projectDir := filepath.Join(tmp, "proj")
	if err := os.MkdirAll(filepath.Join(projectDir, ".skillshare"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(projectDir)

	if err := cmdAudit([]string{"--init-rules", "-p"}); err != nil {
		t.Fatalf("project audit --init-rules failed: %v", err)
	}
	projectEntries, err := oplog.Read(config.ProjectConfigPath(projectDir), oplog.OpsFile, 0)
	if err != nil {
		t.Fatalf("oplog.Read project failed: %v", err)
	}
	if len(projectEntries) != 1 || projectEntries[0].Command != "audit-rules" || projectEntries[0].Status != "ok" ||
		projectEntries[0].Args["action"] != "init" || projectEntries[0].Args["scope"] != "project" {
		t.Fatalf("unexpected project init entry: %+v", projectEntries)
	}
}

func TestAuditRulesTUI_WritesOpsLog(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, "config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(tmp, "state"))
	t.Setenv("HOME", tmp)
	audit.ResetGlobalCache()
	t.Cleanup(audit.ResetGlobalCache)

	rules, err := audit.ListRules()
	if err != nil || len(rules) == 0 {
		t.Fatalf("ListRules() failed: %v (len=%d)", err, len(rules))
	}
	var targetRule audit.CompiledRule
	for _, r := range rules {
		if r.Pattern != "" {
			targetRule = r
			break
		}
	}
	if targetRule.ID == "" {
		t.Fatal("no built-in rule with a pattern found")
	}

	m := newARModel(rules, modeGlobal)
	ruleItem := arRuleItem{rule: targetRule}
	groupItem := arHeaderItem{group: audit.PatternGroup{Pattern: targetRule.Pattern, Total: 1}}

	m.toggleRule(ruleItem)
	ruleItem.rule.Enabled = !targetRule.Enabled
	m.toggleRule(ruleItem)
	m.togglePattern(groupItem)
	m.setSeverityForRule(ruleItem, "LOW")
	m.setSeverityForPattern(groupItem, "MEDIUM")
	m.resetAllRules()

	want := []struct {
		action   string
		severity string
	}{
		{"disable", ""},
		{"enable", ""},
		{"disable", ""},
		{"severity", "low"},
		{"severity", "medium"},
		{"reset", ""},
	}

	entries, err := oplog.Read(config.ConfigPath(), oplog.OpsFile, 0)
	if err != nil {
		t.Fatalf("oplog.Read failed: %v", err)
	}
	if len(entries) != len(want) {
		t.Fatalf("got %d opslog entries, want %d: %+v", len(entries), len(want), entries)
	}
	for i, w := range want {
		e := entries[len(entries)-1-i]
		if e.Command != "audit-rules" || e.Status != "ok" {
			t.Errorf("step %d: got cmd=%q status=%q, want audit-rules/ok", i, e.Command, e.Status)
		}
		if e.Args["action"] != w.action || e.Args["scope"] != "global" || e.Args["via"] != "tui" {
			t.Errorf("step %d: unexpected args %+v", i, e.Args)
		}
		if w.severity != "" && e.Args["severity"] != w.severity {
			t.Errorf("step %d: got severity=%v, want %q", i, e.Args["severity"], w.severity)
		}
	}
}
