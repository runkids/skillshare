package mcp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestToolReviewRevisionAndFieldChanges(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	tools := `[{"name":"echo","description":"before","inputSchema":{},"outputSchema":[1]},{"name":"other"}]`
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&request)
		result := `{"tools":` + tools + `}`
		if request.Method == "server/discover" {
			result = `{"supportedVersions":["2026-07-28"],"capabilities":{"tools":{}}}`
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":%s}`, request.ID, result)
	}))
	defer endpoint.Close()
	s := checkService(t, "mcp:\n  targets: [claude]\n  servers:\n    fake:\n      url: "+endpoint.URL+"\n")
	opts := offlineCheck()
	opts.Live = true
	check := func() *CheckReport {
		t.Helper()
		report, err := s.Check(opts)
		if err != nil {
			t.Fatal(err)
		}
		if len(report.Servers) != 1 || report.Servers[0].Live == nil {
			t.Fatalf("probe failed: %+v", report.Servers)
		}
		return report
	}
	review := check().Servers[0].Live.Review
	if _, err := os.Stat(s.toolPinsPath()); !os.IsNotExist(err) {
		t.Fatalf("review wrote pins: %v", err)
	}
	if review == nil || review.Status != "unreviewed" {
		t.Fatalf("first review: %+v", review)
	}
	opts.AcceptTools = true
	opts.AcceptRevision = review.Revision
	check()
	if repeated := check(); repeated.Summary.Errors != 0 || !strings.Contains(fmt.Sprint(repeated.Servers), "accepted tool definitions") {
		t.Errorf("repeat approval: %+v", repeated.Servers)
	}
	opts.AcceptTools = false
	opts.AcceptRevision = ""
	tools = `[{"name":"other"},{"outputSchema":[1],"inputSchema":{},"description":"before","name":"echo"}]`
	if got := check().Servers[0].Live.Review; got != nil {
		t.Fatalf("accepted review: %+v", got)
	}
	tools = `[{"name":"echo","description":"after","inputSchema":{},"outputSchema":[2],"annotations":{"readOnlyHint":true}},{"name":"other"}]`
	review = check().Servers[0].Live.Review
	if review == nil || review.Status != "changed" || len(review.Changes) != 1 || !slices.Equal(review.Changes[0].Fields, []string{"annotations", "description", "outputSchema"}) {
		t.Fatalf("changed review: %+v", review)
	}
	before, err := os.ReadFile(s.toolPinsPath())
	if err != nil {
		t.Fatal(err)
	}
	opts.AcceptTools = true
	opts.AcceptRevision = review.Revision
	tools = `[{"name":"echo","description":"changed again"}]`
	costs, err := os.ReadFile(s.toolCostsPath())
	if err != nil {
		t.Fatal(err)
	}
	for _, list := range []string{tools, `[{}]`} {
		tools = list
		report, err := s.Check(opts)
		if err != nil || report.Summary.Errors == 0 || !strings.Contains(fmt.Sprint(report.Servers), "matches no probed tool list") || (list == "[{}]" && !strings.Contains(fmt.Sprint(report.Servers), "invalid tool")) {
			t.Errorf("stale: %+v %v", report, err)
		}
		afterCosts, err := os.ReadFile(s.toolCostsPath())
		if err != nil || !bytes.Equal(costs, afterCosts) {
			t.Error("stale acceptance changed costs")
		}
	}
	after, _ := os.ReadFile(s.toolPinsPath())
	if !bytes.Equal(before, after) {
		t.Fatal("stale acceptance changed pins")
	}
}

func TestToolReviewLegacyPinsMigration(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	s := checkService(t, liveConfig("pinned", map[string]string{"MCP_LIVE_TOOLS": strings.TrimSuffix(pinnedTools, "]") + `,{"name":"new"}]`}))
	var tools []liveTool
	if err := json.Unmarshal([]byte(pinnedTools), &tools); err != nil {
		t.Fatal(err)
	}
	old := map[string]string{}
	for _, tool := range tools {
		old[tool.Name] = tool.hash()
	}
	old["ls"] = "old"
	old["gone"] = "old"
	pins := toolPinFile{Version: 1, Servers: map[string]map[string]map[string]string{"": {"fake": old}}}
	if err := writeJSONFile(s.toolPinsPath(), pins); err != nil {
		t.Fatal(err)
	}
	opts := liveCheck(10*time.Second, tokenEnv)
	report, err := s.Check(opts)
	if err != nil {
		t.Fatal(err)
	}
	review := report.Servers[0].Live.Review
	if review == nil || review.Status != "unreviewed" {
		t.Fatalf("legacy review: %+v", review)
	}
	labels := map[string]string{}
	for _, c := range review.Changes {
		labels[c.Tool] = c.Change
	}
	if !reflect.DeepEqual(labels, map[string]string{"echo": "unchanged", "ls": "changed", "new": "new", "gone": "removed"}) || strings.Contains(fmt.Sprint(report.Servers[0].Findings), "gone") {
		t.Fatal(labels)
	}
	opts.AcceptTools = true
	opts.AcceptRevision = review.Revision
	if _, err = s.Check(opts); err != nil {
		t.Fatal(err)
	}
	written, err := s.readToolPins()
	if err != nil || written.Version != 2 || !reflect.DeepEqual(written.Servers[""]["fake"], old) {
		t.Fatalf("migration: %+v %v", written, err)
	}
}

func TestToolReviewAuditProjectRules(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	root := t.TempDir()
	path := filepath.Join(root, ".skillshare", "audit-rules.yaml")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	rules := `rules:
  - id: project-marker
    severity: HIGH
    pattern: project-marker
    message: project marker detected
    regex: '^CUSTOM_PATTERN'
`
	if err := os.WriteFile(path, []byte(rules), 0600); err != nil {
		t.Fatal(err)
	}
	p := newLiveProbe(Server{Command: "tool"}, "", time.Second, offlineCheck())
	p.tools = map[string]probedTool{
		"CUSTOM_PATTERN_name": {fields: map[string]string{}, raw: json.RawMessage(`{"name":"CUSTOM_PATTERN_name"}`)},
		"key":                 {fields: map[string]string{}, raw: json.RawMessage(`{"name":"key","CUSTOM_PATTERN_key":true}`)},
		"description":         {fields: map[string]string{}, raw: json.RawMessage(`{"name":"description","description":"CUSTOM_PATTERN"}`)},
	}
	b := &toolBaseline{pins: toolPinFile{Servers: map[string]map[string]map[string]string{}, Records: map[string]map[string]toolRecord{}}}
	review, findings := b.compare(root, "server", p)
	if review == nil || len(findings) == 0 || len(review.Changes) != 3 {
		t.Fatalf("review: %+v findings: %+v", review, findings)
	}
	for _, change := range review.Changes {
		if len(change.AuditFindings) == 0 || change.AuditFindings[0].RuleID != "project-marker" {
			t.Fatalf("missing audit for %+v", change)
		}
	}
	baseline := recordFor(p)
	baseline.Tools["description"] = p.tools["description"].fields
	baseline.Tools["key"] = map[string]string{"previous": "value"}
	baseline.Tools["CUSTOM_PATTERN_name"] = map[string]string{"previous": "value"}
	b.pins.Records[root] = map[string]toolRecord{"server": baseline}
	review, _ = b.compare(root, "server", p)
	for _, change := range review.Changes {
		if change.Tool == "description" {
			t.Fatal("unchanged tool was audited")
		}
	}
	if err := os.WriteFile(path, []byte("rules: ["), 0600); err != nil {
		t.Fatal(err)
	}
	review, findings = b.compare(root, "server", p)
	if review == nil || !strings.Contains(fmt.Sprint(findings), "tool definitions were not audited") {
		t.Fatalf("invalid rules: %+v %+v", review, findings)
	}
	s := checkService(t, "mcp: {}\n")
	s.ConfigPath = filepath.Join(root, ".skillshare", "config.yaml")
	if err := os.WriteFile(s.ConfigPath, []byte(liveConfig("pinned", map[string]string{"MCP_LIVE_TOOLS": pinnedTools})), 0600); err != nil {
		t.Fatal(err)
	}
	s.ProjectRoot = root
	opts := liveCheck(10*time.Second, tokenEnv)
	opts.AcceptTools = true
	report, err := s.Check(opts)
	if err != nil {
		t.Fatal(err)
	}
	got := fmt.Sprint(report.Servers)
	if !strings.Contains(got, "accepted tool definitions") || !strings.Contains(got, "tool definitions were not audited") {
		t.Errorf("approval: %s", got)
	}
}

func TestToolReviewDefinitionRedactsSecrets(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	p := newLiveProbe(Server{Command: "tool", Env: map[string]Value{"TOKEN": {Literal: "secret123"}, "PIN": {Literal: "1234"}, "DEBUG": {Literal: "1"}}, Headers: map[string]Value{"X-Key": {Literal: "x"}}}, "", time.Second, offlineCheck())
	p.tools = map[string]probedTool{"one": {fields: map[string]string{"secret123-key": "hash"}, raw: json.RawMessage(`{"name":"one","description":"<tag>& secret123","schema":{"secret123-key":{"default":"x","version":"v1","number":1.5,"secretNumber":1234,"debug":"1"}}}`)}}
	baseline := &toolBaseline{pins: toolPinFile{Servers: map[string]map[string]map[string]string{}, Records: map[string]map[string]toolRecord{}}}
	review, _ := baseline.compare("", "server", p)
	if review == nil || len(review.Changes) != 1 {
		t.Fatalf("review: %+v", review)
	}
	definition := review.Changes[0].Definition
	if strings.Contains(definition, "secret123") || strings.Contains(definition, "1234") {
		t.Fatalf("secret leaked: %s", definition)
	}
	for _, want := range []string{"<tag>&", `[redacted]`, `"v1"`, `1.5`, `"1"`} {
		if !strings.Contains(definition, want) {
			t.Fatalf("definition lost %q: %s", want, definition)
		}
	}
	t.Run("escaped credential", func(t *testing.T) {
		p := newLiveProbe(Server{BearerToken: &Value{Literal: `ab/c"d\e`}}, "", time.Second, offlineCheck())
		p.tools = map[string]probedTool{"tool": {fields: map[string]string{}, raw: json.RawMessage(`{"name":"tool","description":"ab\/c\"d\\e","ab\u002fc\"d\\e":1,"[redacted]":2}`)}}
		b := &toolBaseline{pins: toolPinFile{Servers: map[string]map[string]map[string]string{}, Records: map[string]map[string]toolRecord{}}}
		review, _ := b.compare("", "server", p)
		definition := review.Changes[0].Definition
		if strings.Contains(definition, `ab\/c`) || strings.Contains(definition, `ab\u002f`) || strings.Contains(definition, `ab/c`) {
			t.Fatalf("credential exposed: %s", definition)
		}
		if strings.Count(definition, `[redacted]`) < 3 {
			t.Fatalf("redacted key collision lost a field: %s", definition)
		}
	})
}

func TestToolReviewConnectionChangeRequiresReview(t *testing.T) {
	old := Server{Command: "tool", Args: []string{"old"}, Env: map[string]Value{"REGION": {Literal: "west"}}, Headers: map[string]Value{"X-Region": {Literal: "west"}}}
	cases := map[string]struct {
		old     Server
		changed Server
	}{
		"args":   {old, Server{Command: "tool", Args: []string{"new"}, Env: old.Env, Headers: old.Headers}},
		"env":    {old, Server{Command: "tool", Args: old.Args, Env: map[string]Value{"REGION": {Literal: "east"}}, Headers: old.Headers}},
		"header": {old, Server{Command: "tool", Args: old.Args, Env: old.Env, Headers: map[string]Value{"X-Region": {Literal: "east"}}}},
		"url":    {Server{URL: "https://one.example/mcp"}, Server{URL: "https://two.example/mcp"}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			probe := func(server Server) *liveProbe {
				p := newLiveProbe(server, "", time.Second, offlineCheck())
				p.tools = map[string]probedTool{"read": {fields: map[string]string{"description": "hash"}, raw: json.RawMessage(`{"name":"read"}`)}}
				return p
			}
			before, after := probe(tc.old), probe(tc.changed)
			pins := toolPinFile{Version: 2, Servers: map[string]map[string]map[string]string{}, Records: map[string]map[string]toolRecord{"": {"server": recordFor(before)}}}
			oldRevision := toolRevision("", "server", recordFor(before))
			baseline := &toolBaseline{pins: pins}
			review, _ := baseline.compare("", "server", after)
			if review == nil || review.Status != "connection" || len(review.Changes) != 1 || review.Changes[0].Change != "new" || review.Revision == oldRevision {
				t.Fatalf("changed connection kept revision: %+v", review)
			}
		})
	}
}

func TestToolReviewEmpty(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	p := newLiveProbe(Server{Command: "tool"}, "", time.Second, offlineCheck())
	p.tools = map[string]probedTool{}
	s := checkService(t, "mcp: {}\n")
	opts := liveCheck(10*time.Second, tokenEnv)
	opts.AcceptTools, opts.AcceptRevision = true, "stale"
	if _, err := s.Check(opts); err == nil || !strings.Contains(err.Error(), "matches no probed tool list") {
		t.Errorf("empty approval: %v", err)
	}
	empty, findings := s.loadToolBaseline().compare("", "empty", p)
	if empty == nil || empty.Status != "unreviewed" || empty.Revision == "" || len(findings) != 1 || !strings.HasPrefix(findings[0].Message, "tools have not been reviewed: (no tools); review them") {
		t.Fatalf("empty review: %+v %+v", empty, findings)
	}
	if err := s.loadToolBaseline().accept(s, "", "empty", p); err != nil {
		t.Fatal(err)
	}
	if review, _ := s.loadToolBaseline().compare("", "empty", p); review != nil {
		t.Fatalf("accepted empty review: %+v", review)
	}
}

func TestToolReviewStoredFieldRedaction(t *testing.T) {
	s := checkService(t, liveConfig("pinned", map[string]string{"MCP_LIVE_TOOLS": `[{"name":"one","key-` + liveSecret + `":true}]`}))
	opts := liveCheck(10*time.Second, tokenEnv)
	opts.AcceptTools = true
	if _, err := s.Check(opts); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(s.toolPinsPath())
	if err != nil || bytes.Contains(data, []byte(liveSecret)) || !bytes.Contains(data, []byte("key-[redacted]")) {
		t.Fatal("missing redacted field", err)
	}
}

func TestToolReviewInvalidStoreAcceptError(t *testing.T) {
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
	if err := os.WriteFile(s.toolPinsPath(), []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	costs, _ := os.ReadFile(s.toolCostsPath())
	_, err = s.Check(opts)
	after, _ := os.ReadFile(s.toolCostsPath())
	if !bytes.Equal(costs, after) {
		t.Error("invalid store changed costs")
	}
	if err == nil || !strings.Contains(err.Error(), "tool-pins.json") || !strings.Contains(err.Error(), "invalid") {
		t.Fatalf("store problem missing: %v", err)
	}
}
