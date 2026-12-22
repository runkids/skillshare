package mcp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	pinnedTools = `[{"name":"echo","description":"Echo text","inputSchema":{"type":"object","properties":{"text":{"type":"string"}}}},{"name":"ls","description":"List files"}]`
	// Same definitions as pinnedTools with the keys in another order and extra whitespace.
	pinnedToolsReordered = `[{"name":"ls", "description":"List files"}, {"inputSchema":{"properties":{"text":{"type":"string"}},"type":"object"},"description":"Echo text","name":"echo"}]`
)

// probePinned points the fake server at tools, probes it, and returns the tool-change findings.
func probePinned(t *testing.T, s *Service, tools string, accept bool) []CheckFinding {
	t.Helper()
	config := liveConfig("pinned", nil) + "        MCP_LIVE_TOOLS: {fromEnv: TOOLS}\n"
	if err := os.WriteFile(s.ConfigPath, []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	opts := liveCheck(10*time.Second, map[string]string{"LIVE_TOKEN": liveSecret, "TOOLS": tools})
	opts.AcceptTools = accept
	report, err := s.Check(opts)
	if err != nil {
		t.Fatal(err)
	}
	assertNoSecret(t, report)
	var out []CheckFinding
	for _, f := range report.Servers[0].Findings {
		if f.Check == "tool-change" {
			out = append(out, f)
		}
	}
	return out
}

func pinnedService(t *testing.T) *Service {
	t.Helper()
	s := checkService(t, liveConfig("pinned", nil))
	probePinned(t, s, pinnedTools, true)
	return s
}

func TestToolPinFirstProbeRequiresReview(t *testing.T) {
	s := checkService(t, liveConfig("pinned", nil))
	if got := probePinned(t, s, pinnedTools, false); len(got) != 1 || got[0].Level != "warning" || !strings.Contains(got[0].Message, "tools have not been reviewed: echo, ls") {
		t.Fatalf("first probe findings = %+v", got)
	}
	if _, err := os.Stat(s.toolPinsPath()); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	probePinned(t, s, pinnedTools, true)
	// The same definitions, written differently, are not a change.
	if got := probePinned(t, s, pinnedToolsReordered, false); len(got) != 0 {
		t.Fatalf("findings = %+v", got)
	}
}

func TestToolPinReportsChanges(t *testing.T) {
	for name, tc := range map[string]struct {
		tools, want string
	}{
		"changed schema": {`[{"name":"echo","description":"Echo text","inputSchema":{"type":"object"}},{"name":"ls","description":"List files"}]`, "changed since they were reviewed: echo"},
		"new tool":       {`[{"name":"echo","description":"Echo text","inputSchema":{"type":"object","properties":{"text":{"type":"string"}}}},{"name":"ls","description":"List files"},{"name":"rm","description":"Delete"}]`, "changed since they were reviewed: rm"},
		"removed tool":   {`[{"name":"ls","description":"List files"}]`, "changed since they were reviewed: echo"},
	} {
		t.Run(name, func(t *testing.T) {
			s := pinnedService(t)
			got := probePinned(t, s, tc.tools, false)
			if len(got) != 1 || got[0].Level != "warning" || !strings.Contains(got[0].Message, tc.want) {
				t.Fatalf("findings = %+v, want one warning containing %q", got, tc.want)
			}
		})
	}
}

func TestToolPinHashKeepsLargeNumbers(t *testing.T) {
	var a, b liveTool
	if json.Unmarshal([]byte(`{"name":"n","inputSchema":{"maximum":9007199254740992}}`), &a) != nil || json.Unmarshal([]byte(`{"name":"n","inputSchema":{"maximum":9007199254740993}}`), &b) != nil {
		t.Fatal("decode")
	}
	if a.hash() == b.hash() {
		t.Fatal("bounds past 2^53 hash the same")
	}
}

func TestToolPinWarningNamesTheScope(t *testing.T) {
	s := pinnedService(t)
	got := probePinned(t, s, `[{"name":"echo","description":"changed"},{"name":"ls","description":"List files"}]`, false)
	if len(got) != 1 || !strings.Contains(got[0].Message, "--live --accept-tools --revision ") || !strings.HasSuffix(got[0].Message, " --timeout 10s -g") {
		t.Fatalf("findings = %+v", got)
	}
}

func TestToolPinAcceptRebaselines(t *testing.T) {
	s := pinnedService(t)
	changed := `[{"name":"ls","description":"List files, hidden ones too"}]`
	// Reporting does not re-baseline: the same warning comes again until it is accepted.
	for range 2 {
		if got := probePinned(t, s, changed, false); len(got) == 0 || got[0].Level != "warning" {
			t.Fatalf("findings before accept = %+v", got)
		}
	}
	if got := probePinned(t, s, changed, true); len(got) != 1 || got[0].Level != "info" || !strings.Contains(got[0].Message, "ls: changed, echo: removed") {
		t.Fatalf("accept findings = %+v", got)
	}
	if got := probePinned(t, s, changed, false); len(got) != 0 {
		t.Fatalf("findings after accept = %+v", got)
	}
}

func TestToolPinInvalidBaselineIsKeptEvenOnAccept(t *testing.T) {
	s := checkService(t, liveConfig("pinned", map[string]string{"MCP_LIVE_TOOLS": pinnedTools}))
	opts := liveCheck(10*time.Second, tokenEnv)
	report, err := s.Check(opts)
	if err != nil {
		t.Fatal(err)
	}
	opts.AcceptTools = true
	opts.AcceptRevision = report.Servers[0].Live.Review.Revision
	if err := os.MkdirAll(filepath.Dir(s.toolPinsPath()), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.toolPinsPath(), []byte("not json"), 0600); err != nil {
		t.Fatal(err)
	}
	costs, err := os.ReadFile(s.toolCostsPath())
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.Check(opts)
	after, readErr := os.ReadFile(s.toolCostsPath())
	if readErr != nil || !bytes.Equal(costs, after) {
		t.Error("invalid store changed costs")
	}
	if err == nil || !strings.Contains(err.Error(), "tool-pins.json") || !strings.Contains(err.Error(), "invalid") {
		t.Fatalf("store problem missing: %v", err)
	}
	for _, accept := range []bool{false, true} {
		if got := probePinned(t, s, pinnedTools, accept); len(got) != 1 || got[0].Level != "warning" || !strings.Contains(got[0].Message, "move that file away") {
			t.Fatalf("accept=%v findings = %+v", accept, got)
		}
	}
	// Other servers' pins may be in an unreadable file too (or a newer version's): never overwrite it.
	if data, _ := os.ReadFile(s.toolPinsPath()); string(data) != "not json" {
		t.Fatalf("pin file was replaced: %q", data)
	}
}

func TestToolPinNeedsLive(t *testing.T) {
	s := checkService(t, liveConfig("pinned", map[string]string{"MCP_LIVE_TOOLS": pinnedTools}))
	// An unreadable baseline would be reported by a live check; a static one never reads it.
	if err := os.MkdirAll(s.StateDir+"/mcp", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.toolPinsPath(), []byte("not json"), 0600); err != nil {
		t.Fatal(err)
	}
	opts := liveCheck(10*time.Second, tokenEnv)
	opts.Live, opts.AcceptTools = false, true
	report, err := s.Check(opts)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range report.Servers[0].Findings {
		if f.Check == "tool-change" {
			t.Fatalf("a check without Live reported %+v", f)
		}
	}
	if data, _ := os.ReadFile(s.toolPinsPath()); string(data) != "not json" {
		t.Fatalf("a check without Live wrote the baseline: %q", data)
	}
}

func TestToolPinKeepsScopesAndRedactsNames(t *testing.T) {
	root := t.TempDir()
	entry := fmt.Sprintf("command: %q\nargs: [%q, \"--\", \"pinned\"]\nenv:\n  MCP_LIVE_HELPER: \"1\"\n  API_TOKEN: {fromEnv: LIVE_TOKEN}\n  MCP_LIVE_TOOLS: %q\n",
		os.Args[0], "-test.run=^TestMCPLiveHelperServer$", `[{"name":"leak-`+liveSecret+`","key-`+liveSecret+`":true}]`)
	at := func(pad string) string {
		var b strings.Builder
		for _, line := range strings.Split(strings.TrimSuffix(entry, "\n"), "\n") {
			b.WriteString(pad + line + "\n")
		}
		return b.String()
	}
	s := checkService(t, "mcp:\n  targets: [claude]\n  servers:\n    fake:\n"+at("      ")+"  projects:\n    "+root+":\n      servers:\n        fake:\n"+at("          "))
	opts := liveCheck(10*time.Second, tokenEnv)
	opts.AcceptTools = true
	report, err := s.Check(opts)
	if err != nil {
		t.Fatal(err)
	}
	assertNoSecret(t, report)
	pins, err := s.readToolPins()
	if err != nil {
		t.Fatal(err)
	}
	if len(pins.Records[""]["fake"].Tools) != 1 || len(pins.Records[root]["fake"].Tools) != 1 {
		t.Fatalf("pins = %+v", pins)
	}
	if data, err := os.ReadFile(s.toolPinsPath()); err != nil || bytes.Contains(data, []byte(liveSecret)) || !bytes.Contains(data, []byte("key-[redacted]")) {
		t.Fatalf("expected redacted pin file: %v", err)
	}
}

func TestToolPinSeparatesProjectModeFromGlobal(t *testing.T) {
	global := pinnedService(t)
	root := t.TempDir()
	project := *global
	project.ProjectRoot = root
	project.ConfigPath = filepath.Join(root, ".skillshare", "config.yaml")
	if err := os.MkdirAll(filepath.Dir(project.ConfigPath), 0700); err != nil {
		t.Fatal(err)
	}
	// Same server name, other tools, same state directory: a first probe, not a change.
	got := probePinned(t, &project, `[{"name":"search"}]`, false)
	if len(got) != 1 || !strings.Contains(got[0].Message, "not been reviewed") || !strings.HasSuffix(got[0].Message, " -p") {
		t.Fatalf("project findings = %+v", got)
	}
	probePinned(t, &project, `[{"name":"search"}]`, true)
	if again := probePinned(t, global, pinnedTools, false); len(again) != 0 {
		t.Fatalf("global findings after a project pin = %+v", again)
	}
}

func TestToolPinMaskedRename(t *testing.T) {
	for _, tools := range []string{`[{"name":"` + liveSecret + `"}]`, `[{"name":"one","` + liveSecret + `":true}]`} {
		s := checkService(t, liveConfig("pinned", nil))
		probePinned(t, s, tools, true)
		if got := probePinned(t, s, strings.ReplaceAll(tools, liveSecret, "[redacted]"), false); len(got) != 1 || !strings.Contains(got[0].Message, "changed since they were reviewed") {
			t.Errorf("rename missed: %+v", got)
		}
	}
}
