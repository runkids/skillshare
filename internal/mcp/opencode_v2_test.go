package mcp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func openCodeDoc(t *testing.T, path string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("%s: %v", data, err)
	}
	return doc
}

func TestOpenCodeV2ParseAndEdit(t *testing.T) {
	input := "{\n" +
		"  // personal opencode v2 config\n" +
		"  \"$schema\": \"https://opencode.ai/config.json\",\n" +
		"  \"mcp\": {\n" +
		"    \"timeout\": 5000,\n" +
		"    \"servers\": {\n" +
		"      \"OpenTofu\": {\n" +
		"        \"type\": \"remote\",\n" +
		"        \"url\": \"https://mcp.opentofu.org/mcp\"\n" +
		"      }\n" +
		"    }\n" +
		"  }\n" +
		"}\n"

	n, err := ParseNative("opencode", []byte(input))
	if err != nil {
		t.Fatalf("ParseNative v2: %v", err)
	}
	if len(n.Entries) != 1 || n.Entries["OpenTofu"] == nil || n.Entries["servers"] != nil || n.Entries["timeout"] != nil {
		t.Fatalf("unexpected v2 entries: %+v", n.Entries)
	}

	out, err := n.Edit(map[string]map[string]any{
		"Terragrunt": {"type": "local", "command": []string{"npx", "-y", "terragrunt-mcp"}},
	})
	if err != nil {
		t.Fatalf("Edit add: %v", err)
	}
	for _, kept := range []string{"// personal opencode v2 config", `"timeout": 5000`, `"OpenTofu"`} {
		if !strings.Contains(string(out), kept) {
			t.Fatalf("lost %s in:\n%s", kept, out)
		}
	}
	reread, err := ParseNative("opencode", out)
	if err != nil || len(reread.Entries) != 2 || reread.Entries["Terragrunt"] == nil {
		t.Fatalf("reread after add: %+v %v", reread, err)
	}
	// Ensure Terragrunt landed under mcp.servers, not directly under mcp.
	var doc map[string]any
	if err := json.Unmarshal(standardJSON(t, out), &doc); err != nil {
		t.Fatal(err)
	}
	mcpSec := doc["mcp"].(map[string]any)
	if _, flat := mcpSec["Terragrunt"]; flat {
		t.Fatalf("wrote flat mcp.Terragrunt duplicate:\n%s", out)
	}
	servers := mcpSec["servers"].(map[string]any)
	if servers["OpenTofu"] == nil || servers["Terragrunt"] == nil {
		t.Fatalf("expected both servers under mcp.servers:\n%s", out)
	}

	// Removing all servers keeps mcp.servers as an empty V2 section.
	emptied, err := reread.Edit(map[string]map[string]any{"OpenTofu": nil, "Terragrunt": nil})
	if err != nil {
		t.Fatalf("Edit remove all: %v", err)
	}
	afterEmpty, err := ParseNative("opencode", emptied)
	if err != nil || len(afterEmpty.Entries) != 0 {
		t.Fatalf("reread emptied: %+v %v", afterEmpty, err)
	}
	readded, err := afterEmpty.Edit(map[string]map[string]any{
		"docs": {"type": "remote", "url": "https://example.com/mcp"},
	})
	if err != nil {
		t.Fatalf("Edit after empty: %v", err)
	}
	if err := json.Unmarshal(standardJSON(t, readded), &doc); err != nil {
		t.Fatal(err)
	}
	mcpSec = doc["mcp"].(map[string]any)
	if _, flat := mcpSec["docs"]; flat || mcpSec["servers"].(map[string]any)["docs"] == nil {
		t.Fatalf("expected docs under mcp.servers after empty:\n%s", readded)
	}

	// Empty / V1 files keep V1 flat layout (refs #1335).
	for _, tc := range []struct {
		name, file string
	}{
		{"empty", ""},
		{"v1", `{"mcp":{"other":{"type":"remote","url":"https://other.example/mcp"}}}`},
		{"v1 server named servers", `{"mcp":{"servers":{"type":"remote","url":"https://s.example/mcp"}}}`},
	} {
		v1, err := ParseNative("opencode", []byte(tc.file))
		if err != nil {
			t.Fatalf("%s parse: %v", tc.name, err)
		}
		written, err := v1.Edit(map[string]map[string]any{"docs": {"type": "remote", "url": "https://example.com/mcp"}})
		if err != nil {
			t.Fatalf("%s edit: %v", tc.name, err)
		}
		var d map[string]any
		if err := json.Unmarshal(written, &d); err != nil {
			t.Fatalf("%s unmarshal: %v", tc.name, err)
		}
		if d["mcp"].(map[string]any)["docs"] == nil {
			t.Fatalf("%s: expected V1 flat mcp.docs, got:\n%s", tc.name, written)
		}
	}

	// Servers literally named "servers" or "timeout" inside mcp.servers parse cleanly beside mcp.timeout.
	named, err := ParseNative("opencode", []byte(`{"mcp":{"timeout":5000,"servers":{"servers":{"type":"remote","url":"https://s.example/mcp"},"timeout":{"type":"remote","url":"https://t.example/mcp"}}}}`))
	if err != nil || len(named.Entries) != 2 || named.Entries["servers"] == nil || named.Entries["timeout"] == nil {
		t.Fatalf("v2 servers named servers/timeout: %+v %v", named, err)
	}

	// Kilo Code does not use OpenCode V2's mcp.servers layout.
	kilo, err := ParseNative("kilocode", []byte(`{"mcp":{"servers":{"docs":{"type":"remote","url":"https://example.com/mcp"}}}}`))
	if err != nil {
		t.Fatalf("kilocode parse: %v", err)
	}
	if kilo.Entries["servers"] == nil || kilo.Entries["docs"] != nil {
		t.Fatalf("kilocode should not unwrap mcp.servers: %+v", kilo.Entries)
	}
}

func standardJSON(t *testing.T, data []byte) []byte {
	t.Helper()
	n, err := ParseNative("opencode", data)
	if err != nil {
		t.Fatal(err)
	}
	v := n.json.Clone()
	v.Standardize()
	return v.Pack()
}

func TestOpenCodeV2ImportAdoptSyncAndRestore(t *testing.T) {
	s := testService(t)
	if err := os.WriteFile(s.ConfigPath, []byte("mcp:\n  targets: [opencode]\n  servers: {}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	ocPath := filepath.Join(s.Home, ".config", "opencode", "opencode.json")
	if err := os.MkdirAll(filepath.Dir(ocPath), 0700); err != nil {
		t.Fatal(err)
	}
	initial := "{\n" +
		"  \"$schema\": \"https://opencode.ai/config.json\",\n" +
		"  \"mcp\": {\n" +
		"    \"timeout\": {\"startup\": 45000},\n" +
		"    \"servers\": {\n" +
		"      \"OpenTofu\": {\n" +
		"        \"type\": \"remote\",\n" +
		"        \"url\": \"https://mcp.opentofu.org/mcp\"\n" +
		"      },\n" +
		"      \"Terragrunt\": {\n" +
		"        \"type\": \"local\",\n" +
		"        \"command\": [\"npx\", \"-y\", \"terragrunt-mcp\"]\n" +
		"      }\n" +
		"    }\n" +
		"  }\n" +
		"}\n"
	if err := os.WriteFile(ocPath, []byte(initial), 0600); err != nil {
		t.Fatal(err)
	}

	source, err := LoadSource(s.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	unmanaged := s.FindUnmanaged(source)
	if len(unmanaged) != 1 || unmanaged[0].Target != "opencode" || !slices.Equal(unmanaged[0].Names, []string{"OpenTofu", "Terragrunt"}) {
		t.Fatalf("FindUnmanaged = %+v", unmanaged)
	}

	candidates, err := s.ImportClient("opencode")
	if err != nil || len(candidates) != 2 {
		t.Fatalf("ImportClient: %+v %v", candidates, err)
	}
	mutations := make([]Mutation, 0, len(candidates))
	for _, c := range candidates {
		if len(c.Problems) > 0 {
			t.Fatalf("%s problems: %v", c.Name, c.Problems)
		}
		srv := c.Server
		srv.Targets = TargetList{"opencode"}
		mutations = append(mutations, Mutation{
			Name:        c.Name,
			Server:      &srv,
			Resolutions: []Resolution{{Target: "opencode", Name: c.Name, Action: "adopt"}},
		})
	}
	preview, err := s.PreviewMutations(mutations)
	if err != nil || preview.Blocked {
		t.Fatalf("adopt preview: %+v %v", preview, err)
	}
	if _, err := s.MutateBatch(mutations, preview.Revision, false); err != nil {
		t.Fatalf("adopt save: %v", err)
	}

	// Next sync preview must be clean unchanged, not a conflict loop.
	plan, err := s.Preview()
	if err != nil || plan.Blocked || len(plan.Changes) != 2 {
		t.Fatalf("post-adopt preview: %+v %v", plan, err)
	}
	for _, c := range plan.Changes {
		if c.Action != "unchanged" {
			t.Fatalf("expected unchanged after adopt, got %+v", c)
		}
	}

	// Update OpenTofu and verify it updates in place under mcp.servers with no flat duplicate.
	updated := Server{URL: "https://mcp.opentofu.org/v2", Targets: TargetList{"opencode"}}
	res, err := s.Mutate(Mutation{Name: "OpenTofu", Server: &updated, Replace: true}, "", true)
	if err != nil || len(res.BackupIDs) != 1 {
		t.Fatalf("update sync: %+v %v", res, err)
	}
	doc := openCodeDoc(t, ocPath)
	mcpSec := doc["mcp"].(map[string]any)
	if _, flat := mcpSec["OpenTofu"]; flat {
		t.Fatalf("unexpected flat mcp.OpenTofu: %v", mcpSec)
	}
	if mcpSec["timeout"] == nil {
		t.Fatalf("lost mcp.timeout: %v", mcpSec)
	}
	servers := mcpSec["servers"].(map[string]any)
	if servers["OpenTofu"].(map[string]any)["url"] != "https://mcp.opentofu.org/v2" || servers["Terragrunt"] == nil {
		t.Fatalf("unexpected mcp.servers after update: %v", servers)
	}
	if plan, err := s.Preview(); err != nil || plan.Blocked || len(plan.Changes) != 2 || plan.Changes[0].Action != "unchanged" || plan.Changes[1].Action != "unchanged" {
		t.Fatalf("second preview after update: %+v %v", plan, err)
	}

	// Restore reverts OpenTofu under mcp.servers cleanly.
	rPlan, err := s.PreviewRestore(res.BackupIDs[0])
	if err != nil || rPlan.Blocked {
		t.Fatalf("PreviewRestore: %+v %v", rPlan, err)
	}
	if _, err := s.Restore(res.BackupIDs[0], rPlan.Revision); err != nil {
		t.Fatalf("Restore: %v", err)
	}
	doc = openCodeDoc(t, ocPath)
	mcpSec = doc["mcp"].(map[string]any)
	if _, flat := mcpSec["OpenTofu"]; flat {
		t.Fatalf("restore wrote flat mcp.OpenTofu: %v", mcpSec)
	}
	if mcpSec["servers"].(map[string]any)["OpenTofu"].(map[string]any)["url"] != "https://mcp.opentofu.org/mcp" {
		t.Fatalf("restore url mismatch: %v", mcpSec["servers"])
	}
}

func TestOpenCodeV2HybridAndDuplicates(t *testing.T) {
	hybrid := `{"mcp":{"servers":{"docs":{"type":"local","command":["tool"]}},"flat":{"type":"remote","url":"https://old.example/mcp"},"keep":{"type":"remote","url":"https://keep.example/mcp"},"timeout":{"startup":45000}}}`
	n, err := ParseNative("opencode", []byte(hybrid))
	if err != nil {
		t.Fatalf("ParseNative hybrid: %v", err)
	}
	if len(n.Entries) != 3 || n.Entries["docs"] == nil || n.Entries["flat"] == nil || n.Entries["keep"] == nil {
		t.Fatalf("hybrid entries: %+v", n.Entries)
	}
	if !n.cramped("docs") || !n.cramped("flat") {
		t.Fatalf("expected cramped=true for single-line V2 and flat entries, got docs=%v flat=%v", n.cramped("docs"), n.cramped("flat"))
	}

	// Updating a flat entry moves it into mcp.servers and removes the flat copy, leaving unmanaged flat entries intact.
	moved, err := n.Edit(map[string]map[string]any{
		"flat": {"type": "remote", "url": "https://new.example/mcp"},
	})
	if err != nil {
		t.Fatalf("Edit update flat: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(moved, &doc); err != nil {
		t.Fatal(err)
	}
	mcpSec := doc["mcp"].(map[string]any)
	if _, flat := mcpSec["flat"]; flat {
		t.Fatalf("flat copy still present after update:\n%s", moved)
	}
	if mcpSec["keep"] == nil {
		t.Fatalf("unmanaged flat entry lost:\n%s", moved)
	}
	if mcpSec["servers"].(map[string]any)["flat"].(map[string]any)["url"] != "https://new.example/mcp" {
		t.Fatalf("updated entry missing in mcp.servers:\n%s", moved)
	}

	// Removing a flat entry removes /mcp/<name> cleanly.
	removed, err := n.Edit(map[string]map[string]any{"flat": nil})
	if err != nil {
		t.Fatalf("Edit remove flat: %v", err)
	}
	if err := json.Unmarshal(removed, &doc); err != nil {
		t.Fatal(err)
	}
	mcpSec = doc["mcp"].(map[string]any)
	if _, flat := mcpSec["flat"]; flat || mcpSec["servers"].(map[string]any)["docs"] == nil {
		t.Fatalf("remove flat result:\n%s", removed)
	}

	// Duplicate server name in both mcp and mcp.servers fails closed.
	dup := `{"mcp":{"servers":{"docs":{"type":"local","command":["a"]}},"docs":{"type":"local","command":["b"]}}}`
	if _, err := ParseNative("opencode", []byte(dup)); err == nil || !strings.Contains(err.Error(), "docs") {
		t.Fatalf("expected duplicate error, got: %v", err)
	}
}

func TestOpenCodeV2RenderNativeAndSectionDigest(t *testing.T) {
	s := testService(t)
	ocPath := filepath.Join(s.Home, ".config", "opencode", "opencode.json")
	srv := Server{URL: "https://example.com/mcp", Targets: TargetList{"opencode"}}

	// Without an existing file, RenderNative keeps V1 layout.
	v1Rendered := s.RenderNative("docs", srv)
	if len(v1Rendered) != 1 || v1Rendered[0].Error != "" || strings.Contains(v1Rendered[0].Content, `"servers"`) {
		t.Fatalf("v1 RenderNative: %+v", v1Rendered)
	}

	// With a V2 opencode.json on disk, RenderNative nests under mcp.servers.
	if err := os.MkdirAll(filepath.Dir(ocPath), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ocPath, []byte(`{"mcp":{"servers":{}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	v2Rendered := s.RenderNative("docs", srv)
	if len(v2Rendered) != 1 || v2Rendered[0].Error != "" || !strings.Contains(v2Rendered[0].Content, `"servers"`) {
		t.Fatalf("v2 RenderNative: %+v", v2Rendered)
	}

	// sectionDigest distinguishes V1, pure V2, and hybrid-flat layouts with identical logical entries.
	nV1, err := ParseNative("opencode", []byte(`{"mcp":{"docs":{"type":"remote","url":"https://example.com/mcp"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	nV2, err := ParseNative("opencode", []byte(`{"mcp":{"servers":{"docs":{"type":"remote","url":"https://example.com/mcp"}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	nHybrid, err := ParseNative("opencode", []byte(`{"mcp":{"servers":{},"docs":{"type":"remote","url":"https://example.com/mcp"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if sectionDigest(nV1) == sectionDigest(nV2) || sectionDigest(nV2) == sectionDigest(nHybrid) || sectionDigest(nV1) == sectionDigest(nHybrid) {
		t.Fatal("sectionDigest matched across distinct OpenCode layouts")
	}
}
