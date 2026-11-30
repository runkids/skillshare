package mcp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEntryChanges_ShowsOnlyTheEntriesSyncWrites(t *testing.T) {
	s := testService(t)
	claude := filepath.Join(s.Home, ".claude.json")
	other := `{"oauthAccount":{"accessToken":"toplevelsecret"},"mcpServers":{"mine":{"command":"run","env":{"KEY":"siblingsecret"}}}}`
	if err := os.WriteFile(claude, []byte(other), 0600); err != nil {
		t.Fatal(err)
	}
	plan, err := s.Preview()
	if err != nil {
		t.Fatal(err)
	}

	got := plan.EntryChanges(claude, "")
	data, _ := json.Marshal(got)
	if len(got) != 1 || got[0].Path != "docs" || got[0].Status != "added" || !strings.Contains(got[0].Diff, "+ ") {
		t.Fatalf("want docs added, got %s", data)
	}
	for _, secret := range []string{"toplevelsecret", "siblingsecret", "mine"} {
		if strings.Contains(string(data), secret) {
			t.Errorf("changes show %q: %s", secret, data)
		}
	}
}

func TestEntryChanges_UpdateShowsTheChangedField(t *testing.T) {
	s := testService(t)
	plan, err := s.Preview()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Apply(plan.Revision); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.ConfigPath, []byte("mcp:\n  targets: [claude]\n  servers:\n    docs:\n      url: https://example.com/v2\n"), 0600); err != nil {
		t.Fatal(err)
	}
	plan, err = s.Preview()
	if err != nil {
		t.Fatal(err)
	}

	got := plan.EntryChanges(filepath.Join(s.Home, ".claude.json"), "")
	if len(got) != 1 || got[0].Status != "modified" || !strings.Contains(got[0].Diff, "- ") || !strings.Contains(got[0].Diff, "example.com/v2") {
		t.Fatalf("want docs modified to v2, got %+v", got)
	}
}

func TestEntryChanges_OffListIsItsOwnFile(t *testing.T) {
	s, tmp := projectsService(t, "mcp:\n  targets: [claude]\n  servers:\n    docs:\n      url: https://example.com/mcp\n  projects:\n    $TMP/p1:\n      targets: [claude]\n      servers:\n        docs:\n          disabled: true\n")
	plan, err := s.Preview()
	if err != nil {
		t.Fatal(err)
	}
	claude := filepath.Join(tmp, ".claude.json")

	servers := plan.EntryChanges(claude, "")
	off := plan.EntryChanges(claude, filepath.Join(tmp, "p1"))
	if len(servers) != 1 || servers[0].Path != "docs" || !strings.Contains(servers[0].Diff, "example.com/mcp") {
		t.Fatalf("want the user-scope docs server, got %+v", servers)
	}
	if len(off) != 1 || off[0].Path != "docs" || strings.Contains(off[0].Diff, "example.com/mcp") {
		t.Fatalf("want only the off-list switch for docs, got %+v", off)
	}
}
