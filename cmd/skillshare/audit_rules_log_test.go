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
