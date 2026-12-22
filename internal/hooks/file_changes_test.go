package hooks

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestFileChanges_ShowsOnlyTheHookEventsSyncWrites(t *testing.T) {
	e := newEnv(t)
	path := filepath.Join(e.home, ".claude", "settings.json")
	write(t, path, `{"env":{"API_TOKEN":"settingsecret"},"hooks":{"Stop":[{"hooks":[{"type":"command","command":"echo mine"}]}]}}`)

	p, err := e.service.PreviewMutation(Mutation{Name: "guard", Entry: entry(t, claudeEntry)})
	must(t, err)
	got := p.FileChanges(path)
	data, _ := json.Marshal(got)
	if len(got) != 1 || got[0].Path != "PreToolUse" || got[0].Status != "added" || !strings.Contains(got[0].Diff, "echo guard") {
		t.Fatalf("want PreToolUse added, got %s", data)
	}
	for _, hidden := range []string{"settingsecret", "echo mine"} {
		if strings.Contains(string(data), hidden) {
			t.Errorf("changes show %q: %s", hidden, data)
		}
	}
}
