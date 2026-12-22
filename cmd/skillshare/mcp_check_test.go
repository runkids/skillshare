package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"skillshare/internal/mcp"
	"skillshare/internal/oplog"
)

func TestLogMCPAcceptToolsListsUnsavedBaselinesAsFailed(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.yaml")
	accepted := mcp.CheckFinding{Level: "info", Check: "tool-change", Message: "accepted the current tool definitions as the baseline (changed: read)"}
	report := &mcp.CheckReport{Servers: []mcp.CheckServer{
		{Name: "saved", Findings: []mcp.CheckFinding{accepted}},
		{Name: "unsaved", Findings: []mcp.CheckFinding{accepted, {Level: "warning", Check: "tool-change", Message: "could not save the tool baseline: another MCP operation is running"}}},
	}}
	logMCPAcceptTools(cfgPath, time.Now(), report, nil)

	entries, err := oplog.Read(cfgPath, oplog.OpsFile, 1)
	if err != nil || len(entries) != 1 {
		t.Fatalf("entries = %+v, err = %v", entries, err)
	}
	e := entries[0]
	if e.Status != "error" || len(e.Args["accepted"].([]any)) != 1 || e.Args["accepted"].([]any)[0] != "saved" || e.Args["failed"].([]any)[0] != "unsaved" {
		t.Fatalf("entry = %+v", e)
	}
}

func TestLogMCPAcceptToolsCountsFirstPinsAndReportErrors(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.yaml")
	report := &mcp.CheckReport{Servers: []mcp.CheckServer{
		{Name: "new", Findings: []mcp.CheckFinding{{Level: "info", Check: "tool-change", Message: "pinned 2 tool definition(s) as the baseline"}}},
		{Name: "broken", Findings: []mcp.CheckFinding{{Level: "error", Check: "command", Message: "command nope was not found on PATH"}}},
	}}
	logMCPAcceptTools(cfgPath, time.Now(), report, nil)

	entries, err := oplog.Read(cfgPath, oplog.OpsFile, 1)
	if err != nil || len(entries) != 1 {
		t.Fatalf("entries = %+v, err = %v", entries, err)
	}
	e := entries[0]
	if e.Status != "error" || e.Args["accepted"].([]any)[0] != "new" || e.Args["failed"].([]any)[0] != "broken" {
		t.Fatalf("entry = %+v", e)
	}
}

func TestMCPCheckReviewFlags(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"--revision", "x"}, "--revision requires --accept-tools"},
		{[]string{"--revision"}, "--revision requires a value"},
		{[]string{"--live", "--accept-tools", "--revision", "", "fake"}, "--revision requires a value"},
	}
	for _, tc := range cases {
		if err := runMCPCheck(nil, tc.args); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("args %v: got %v, want %q", tc.args, err, tc.want)
		}
	}
}

func TestMCPCheckPrintsReview(t *testing.T) {
	change := mcp.ToolChange{
		Tool: "read", Change: "changed", Fields: []string{"description"},
		Definition:    "{\n  \"name\": \"read\"\n}",
		AuditFindings: []mcp.ToolAuditFinding{{Severity: "HIGH", Pattern: "prompt-injection", Message: "Review instructions"}},
	}
	live := &mcp.CheckLive{Review: &mcp.ToolReview{Status: "changed", Revision: "revision", Changes: []mcp.ToolChange{change}}}
	report := &mcp.CheckReport{Servers: []mcp.CheckServer{{Name: "docs", OK: true, Live: live}}}
	out := captureStdout(t, func() { printMCPCheck(report) })
	for _, want := range []string{"read: changed", "description", "HIGH", "prompt-injection", "Review instructions", `"name": "read"`} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q: %s", want, out)
		}
	}
}
