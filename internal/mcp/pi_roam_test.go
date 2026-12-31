package mcp

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRoamMCP(t *testing.T) {
	s := &Service{Home: t.TempDir()}
	for _, server := range []Server{{Command: "node", Args: []string{"app.js"}}, {URL: "https://example.org/mcp"}} {
		path, _, err := s.destination("pi-roam", server)
		if err != nil || path != filepath.Join(s.Home, ".config/pi/mcp.json") {
			t.Fatal(path, err)
		}
		entry, err := Render("pi-roam", server)
		if err != nil {
			t.Fatal(err)
		}
		n, err := ParseNative("pi-roam", []byte(`{"keep":true}`))
		if err != nil {
			t.Fatal(err)
		}
		data, err := n.Edit(map[string]map[string]any{"docs": entry})
		if err != nil || !strings.Contains(string(data), "keep") {
			t.Fatal(err, string(data))
		}
		parsed, err := ParseNative("pi-roam", data)
		if err != nil || parsed.Entries["docs"] == nil {
			t.Fatal(err)
		}
	}
	for _, bad := range []Server{{URL: "https://example.org", Headers: map[string]Value{"X": {Literal: "val"}}}, {Command: "test", Args: []string{"${HOME}"}}, {Command: "test", Env: map[string]Value{"A": {FromEnv: "B"}}}, {URL: "https://me:pass@example.org"}} {
		if _, err := Render("pi-roam", bad); err == nil {
			t.Fatal("unsupported server accepted")
		}
	}
	s.ProjectRoot = t.TempDir()
	if err := s.checkScope("team.docs", "pi-roam", Server{Command: "node"}); err == nil {
		t.Fatal("dot in name")
	}
	for _, v := range []string{"!command", "$env:KEY"} {
		if _, err := Render("pi-roam", Server{Command: "demo", Env: map[string]Value{"KEY": {Literal: v}}}); err == nil {
			t.Fatal("unsafe shared Pi environment")
		}
	}
	if err := s.checkRoamFile(&filePlan{path: filepath.Join(s.ProjectRoot, ".pi/mcp.json"), after: []byte(`{"mcpServers":{"docs":{"enabled":false}}}`)}, []*filePlan{{path: filepath.Join(s.Home, ".config/pi/mcp.json"), after: []byte("{}")}}, map[string]map[string]any{"docs": {"enabled": false}}); err == nil {
		t.Fatal("orphaned project switch")
	}
	for _, targets := range [][]string{{"pi", "pi-roam"}, {"pi-roam", "pi"}} {
		err := s.renderScope(map[fileKey]map[string]map[string]any{}, map[string]string{}, map[string]Server{"docs": {Command: "node"}}, targets)
		if err == nil || !strings.Contains(err.Error(), "share") {
			t.Fatal(err)
		}
	}
}
