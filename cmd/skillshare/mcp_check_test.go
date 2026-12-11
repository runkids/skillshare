package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"skillshare/internal/mcp"
	"skillshare/internal/oplog"
)

func TestLogMCPAcceptToolsReportsAcceptedAndErrors(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.yaml")
	report := &mcp.CheckReport{Servers: []mcp.CheckServer{
		{Name: "new", Findings: []mcp.CheckFinding{{Level: "info", Check: "tool-change", Message: "accepted tool definitions as the baseline"}}},
		{Name: "broken", Findings: []mcp.CheckFinding{{Level: "error", Check: "command", Message: "command nope was not found on PATH"}}},
	}}
	logMCPAcceptTools(cfgPath, time.Now(), report, nil, nil)

	entries, err := oplog.Read(cfgPath, oplog.OpsFile, 1)
	if err != nil || len(entries) != 1 {
		t.Fatalf("entries = %+v, err = %v", entries, err)
	}
	e := entries[0]
	if e.Status != "error" || len(e.Args["accepted"].([]any)) != 1 || e.Args["accepted"].([]any)[0] != "new" || e.Args["failed"].([]any)[0] != "broken" {
		t.Fatalf("entry = %+v", e)
	}
}

func TestMCPCheckReviewFlags(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"--accept-tools"}, "--accept-tools requires --live"},
		{[]string{"--revision", "x"}, "--revision requires --accept-tools"},
		{[]string{"--revision"}, "--revision requires a value"},
		{[]string{"--root"}, "--root requires a value"},
		{[]string{"--live", "--accept-tools", "--revision", "", "fake"}, "--accept-tools requires --live"},
		{[]string{"--live", "--accept-tools", "--revision", "x", "--revision", "y", "fake"}, "--accept-tools requires --live"},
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

func TestLogMCPAcceptToolsRecordsFailedRevision(t *testing.T) {
	cfg := filepath.Join(t.TempDir(), "config.yaml")
	logMCPAcceptTools(cfg, time.Now(), nil, errors.New("stale"), []string{"docs"})
	entries, err := oplog.Read(cfg, oplog.OpsFile, 1)
	if err != nil || len(entries) != 1 || entries[0].Status != "error" {
		t.Fatalf("entries: %+v %v", entries, err)
	}
	failed, ok := entries[0].Args["failed"].([]any)
	if !ok || len(failed) != 1 || failed[0] != "docs" {
		t.Fatalf("failed: %+v", entries[0].Args)
	}
}

func TestMCPCheckKeyFlagParsing(t *testing.T) {
	for _, args := range [][]string{{"--verify-key"}, {"--signing-key"}, {"--verify-key="}, {"--signing-key="}} {
		want := strings.TrimSuffix(args[0], "=") + " requires a value"
		if err := runMCPCheck(nil, args); err == nil || err.Error() != want {
			t.Fatalf("%v: got %v, want %q", args, err, want)
		}
	}
}

func TestMCPCheckKeyPathsStayOutOfJSONAndLog(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	cfg := filepath.Join(t.TempDir(), "config.yaml")
	secretPath := filepath.Join(t.TempDir(), "sensitive-key.pem")
	service := &mcp.Service{ConfigPath: cfg, StateDir: t.TempDir()}
	var checkErr error
	output := captureStdout(t, func() {
		checkErr = runMCPCheck(service, []string{"fake", "--live", "--accept-tools", "--revision", "r", "--signing-key=" + secretPath, "--json"})
	})
	if checkErr == nil || !strings.Contains(output, "readable regular key file") {
		t.Fatalf("expected JSON key error, got %v: %s", checkErr, output)
	}
	entries, err := oplog.Read(cfg, oplog.OpsFile, 1)
	if err != nil || len(entries) != 1 || entries[0].Status != "error" {
		t.Fatalf("expected failed operation log, got %+v: %v", entries, err)
	}
	if strings.Contains(fmt.Sprint(checkErr), secretPath) || strings.Contains(output, secretPath) || strings.Contains(fmt.Sprint(entries), secretPath) {
		t.Fatalf("key path leaked: %s %+v", output, entries)
	}
}
