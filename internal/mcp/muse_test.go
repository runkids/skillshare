package mcp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// museService syncs one server, docs, to Muse, whose settings.json holds settings.
func museService(t *testing.T, settings string) (*Service, string) {
	t.Helper()
	s := testService(t)
	if err := os.WriteFile(s.ConfigPath, []byte("mcp:\n  targets: [muse]\n  servers:\n    docs:\n      url: https://example.com/mcp\n"), 0600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(s.Home, ".config", "muse", "settings.json")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(settings), 0600); err != nil {
		t.Fatal(err)
	}
	return s, path
}

func museSync(t *testing.T, s *Service) *Plan {
	t.Helper()
	plan, err := s.Preview()
	if err != nil || plan.Blocked {
		t.Fatalf("preview: %+v %v", plan, err)
	}
	if _, err := s.Apply(plan.Revision); err != nil {
		t.Fatal(err)
	}
	return plan
}

func museSettings(t *testing.T, path string) map[string]map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var document map[string]any
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatalf("%s: %v", data, err)
	}
	sections := map[string]map[string]any{}
	for key, value := range document {
		if section, ok := value.(map[string]any); ok {
			sections[key] = section
		}
	}
	return sections
}

// museBothKeys syncs into a file that keeps its servers under mcp_servers, as Skillshare
// 0.38.2 to 0.38.4 wrote them, then adds mcpServers beside it, as muse mcp add does.
func museBothKeys(t *testing.T, mcpServers string) (*Service, string) {
	t.Helper()
	s, path := museService(t, `{"schema_version": 1, "mcp_servers": {}}`)
	museSync(t, s)
	written, _ := os.ReadFile(path)
	both := strings.Replace(string(written), `"mcp_servers"`, `"mcpServers": `+mcpServers+`, "mcp_servers"`, 1)
	if err := os.WriteFile(path, []byte(both), 0600); err != nil {
		t.Fatal(err)
	}
	return s, path
}

func museUnchanged(t *testing.T, s *Service) {
	t.Helper()
	plan, err := s.Preview()
	if err != nil || len(plan.Changes) != 1 || plan.Changes[0].Action != "unchanged" || len(plan.Notices) != 0 {
		t.Fatalf("second sync: %+v %v", plan, err)
	}
}

// muse mcp add writes mcpServers; a second key beside it turns Muse's MCP off. Refs: #1274.
func TestMuseSyncWritesMCPServers(t *testing.T) {
	s, path := museService(t, `{"schema_version": 1, "mcpServers": {"mine": {"type": "stdio", "command": "mine"}}}`)
	museSync(t, s)
	document := museSettings(t, path)
	if document["mcp_servers"] != nil || document["mcpServers"]["mine"] == nil {
		t.Fatalf("settings: %v", document)
	}
	if docs, _ := document["mcpServers"]["docs"].(map[string]any); docs["type"] != "streamable-http" || docs["transport"] != nil {
		t.Fatalf("docs: %v", docs)
	}
	museUnchanged(t, s)
}

// A settings.json that keeps its servers under the legacy key keeps them there, spelled as
// that key's entries are, so Skillshare never adds the second key itself.
func TestMuseSyncKeepsLegacyServersKey(t *testing.T) {
	s, path := museService(t, `{"schema_version": 1, "mcp_servers": {"mine": {"transport": "stdio", "command": "mine"}}}`)
	museSync(t, s)
	document := museSettings(t, path)
	if document["mcpServers"] != nil || document["mcp_servers"]["mine"] == nil {
		t.Fatalf("settings: %v", document)
	}
	if docs, _ := document["mcp_servers"]["docs"].(map[string]any); docs["transport"] != "streamable_http" || docs["type"] != nil {
		t.Fatalf("docs: %v", docs)
	}
	museUnchanged(t, s)
	if _, err := s.Mutate(Mutation{Name: "docs", Remove: true}, "", true); err != nil {
		t.Fatal(err)
	}
	if document = museSettings(t, path); document["mcp_servers"]["docs"] != nil || document["mcp_servers"]["mine"] == nil {
		t.Fatalf("after removal: %v", document)
	}
}

// Sync moves the entries it wrote under mcp_servers beside a user's mcpServers into
// mcpServers and drops the emptied key; restore brings the earlier entry back, spelled
// for mcpServers.
func TestMuseSyncRepairsBothKeys(t *testing.T) {
	s, path := museBothKeys(t, `{"mine": {"type": "stdio", "command": "mine"}}`)
	plan := museSync(t, s)
	if len(plan.Changes) != 1 || plan.Changes[0].Action != "update" {
		t.Fatalf("repair: %+v", plan.Changes)
	}
	document := museSettings(t, path)
	if _, legacy := document["mcp_servers"]; legacy || document["mcpServers"]["mine"] == nil || document["mcpServers"]["docs"].(map[string]any)["type"] != "streamable-http" {
		t.Fatalf("settings: %v", document)
	}
	museUnchanged(t, s)
	backups, err := s.Backups()
	if err != nil || len(backups) == 0 {
		t.Fatalf("backups: %+v %v", backups, err)
	}
	plan, err = s.PreviewRestore(backups[0].ID)
	if err != nil || plan.Blocked {
		t.Fatalf("restore preview: %+v %v", plan, err)
	}
	if _, err := s.Restore(backups[0].ID, plan.Revision); err != nil {
		t.Fatal(err)
	}
	if document = museSettings(t, path); document["mcp_servers"] != nil || document["mcpServers"]["docs"].(map[string]any)["transport"] != nil {
		t.Fatalf("restored: %v", document)
	}
}

// When muse mcp add wrote the same server into mcpServers, the copy Skillshare wrote under
// mcp_servers goes and the user's copy stays byte for byte.
func TestMuseSyncDropsOwnDuplicate(t *testing.T) {
	mine := "{\n  \"type\": \"streamable-http\",   \"url\": \"https://example.com/mcp\",\n  \"required\": true}"
	s, path := museBothKeys(t, `{"docs": `+mine+`}`)
	museSync(t, s)
	data, _ := os.ReadFile(path)
	if strings.Contains(string(data), "mcp_servers") || !strings.Contains(string(data), mine) {
		t.Fatalf("settings: %s", data)
	}
	museUnchanged(t, s)
}

// A server the user keeps under mcp_servers beside mcpServers is not Skillshare's to move,
// so the plan says why Muse has turned MCP off.
func TestMuseSyncNamesUnownedLegacyServers(t *testing.T) {
	s, _ := museService(t, `{"schema_version": 1, "mcpServers": {}, "mcp_servers": {"mine": {"transport": "stdio", "command": "mine"}}}`)
	plan, err := s.Preview()
	if err != nil || len(plan.Notices) != 1 || !strings.Contains(plan.Notices[0], "mine") {
		t.Fatalf("notices: %+v %v", plan.Notices, err)
	}
}

// Import reads servers under either key, in either spelling.
func TestMuseImportReadsBothKeys(t *testing.T) {
	items, err := Import("muse", []byte(`{"mcpServers": {"remote": {"type": "streamable-http", "url": "https://example.com/mcp"}}, "mcp_servers": {"local": {"transport": "stdio", "command": "tool"}}}`), "")
	if err != nil || len(items) != 2 {
		t.Fatalf("import: %+v %v", items, err)
	}
	for _, item := range items {
		if len(item.Problems)+len(item.Warnings) != 0 || item.Name == "remote" && item.Server.Transport != "streamable-http" || item.Name == "local" && item.Server.Transport != "stdio" {
			t.Errorf("%s: %+v", item.Name, item)
		}
	}
}

// An empty mcp_servers beside mcpServers still turns Muse's MCP off; a sync that writes the
// file anyway removes it.
func TestMuseSyncDropsEmptyLegacyKey(t *testing.T) {
	s, path := museService(t, `{"schema_version": 1, "mcpServers": {}, "mcp_servers": {}}`)
	museSync(t, s)
	if document := museSettings(t, path); document["mcp_servers"] != nil || document["mcpServers"]["docs"] == nil {
		t.Fatalf("settings: %v", document)
	}
	museUnchanged(t, s)
}

// With nothing to write there, sync leaves the file alone and says what turns MCP off.
func TestMuseSyncNamesEmptyLegacyKey(t *testing.T) {
	settings := `{"schema_version": 1, "mcpServers": {"mine": {"type": "stdio", "command": "mine"}}, "mcp_servers": {}}`
	s, path := museService(t, settings)
	if err := os.WriteFile(s.ConfigPath, []byte("mcp:\n  servers: {}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	plan := museSync(t, s)
	if data, _ := os.ReadFile(path); string(data) != settings || len(plan.Notices) != 1 || !strings.Contains(plan.Notices[0], "empty mcp_servers") {
		t.Fatalf("settings: %s, notices: %v", data, plan.Notices)
	}
}

// Restoring a backup from before the repair writes the legacy entry as mcpServers spells it;
// Skillshare still owns it, so a later config change applies. Refs: #1306 review.
func TestMuseRestoreKeepsOwnership(t *testing.T) {
	s, _ := museBothKeys(t, `{"mine": {"type": "stdio", "command": "mine"}}`)
	museSync(t, s)
	backups, err := s.Backups()
	if err != nil || len(backups) == 0 {
		t.Fatalf("backups: %+v %v", backups, err)
	}
	plan, err := s.PreviewRestore(backups[0].ID)
	if err != nil || plan.Blocked {
		t.Fatalf("restore preview: %+v %v", plan, err)
	}
	if _, err := s.Restore(backups[0].ID, plan.Revision); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.ConfigPath, []byte("mcp:\n  targets: [muse]\n  servers:\n    docs:\n      url: https://example.com/v2\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if plan, err := s.Preview(); err != nil || plan.Blocked || len(plan.Changes) != 1 || plan.Changes[0].Action != "update" {
		t.Fatalf("sync after restore: %+v %v", plan, err)
	}
}

// When mcpServers holds a different server of the same name, replace settles the conflict,
// and the copy Skillshare wrote under mcp_servers goes with it.
func TestMuseReplaceDropsOwnDuplicate(t *testing.T) {
	s, path := museBothKeys(t, `{"docs": {"type": "stdio", "command": "mine"}}`)
	if plan, err := s.Preview(); err != nil || !plan.Blocked {
		t.Fatalf("preview: %+v %v", plan, err)
	}
	m := Mutation{Resolutions: []Resolution{{Target: "muse", Name: "docs", Action: "replace"}}}
	plan, err := s.PreviewMutation(m)
	if err != nil || plan.Blocked {
		t.Fatalf("replace: %+v %v", plan, err)
	}
	if _, err := s.Mutate(m, plan.Revision, true); err != nil {
		t.Fatal(err)
	}
	if document := museSettings(t, path); document["mcp_servers"] != nil || document["mcpServers"]["docs"].(map[string]any)["url"] != "https://example.com/mcp" {
		t.Fatalf("settings: %v", document)
	}
	museUnchanged(t, s)
}

// A copy under mcp_servers that Skillshare did not write stays, even when Skillshare rewrites
// the server of the same name in mcpServers.
func TestMuseSyncKeepsUnownedSameName(t *testing.T) {
	s, path := museService(t, `{"schema_version": 1, "mcpServers": {}}`)
	museSync(t, s)
	written, _ := os.ReadFile(path)
	mine := `"mcp_servers": {"docs": {"transport": "stdio", "command": "mine"}}, "mcpServers"`
	if err := os.WriteFile(path, []byte(strings.Replace(string(written), `"mcpServers"`, mine, 1)), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.ConfigPath, []byte("mcp:\n  targets: [muse]\n  servers:\n    docs:\n      url: https://example.com/v2\n"), 0600); err != nil {
		t.Fatal(err)
	}
	plan := museSync(t, s)
	document := museSettings(t, path)
	if document["mcp_servers"]["docs"] == nil || document["mcpServers"]["docs"].(map[string]any)["url"] != "https://example.com/v2" || len(plan.Notices) != 1 {
		t.Fatalf("settings: %v, notices: %v", document, plan.Notices)
	}
}

// Muse turns MCP off for an entry with both mode and its canonical required; required wins.
func TestMuseSyncWritesRequiredWithoutMode(t *testing.T) {
	s, path := museService(t, `{"schema_version": 1, "mcpServers": {}}`)
	if err := os.WriteFile(s.ConfigPath, []byte("mcp:\n  targets: [muse]\n  servers:\n    docs:\n      url: https://example.com/mcp\n      options:\n        muse: {mode: optional, required: true}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	museSync(t, s)
	if docs := museSettings(t, path)["mcpServers"]["docs"].(map[string]any); docs["required"] != true || docs["mode"] != nil {
		t.Fatalf("docs: %v", docs)
	}
	museUnchanged(t, s)
}

// The config's mode replaces a required the user added in Muse, and stays settled.
func TestMuseSyncConfigModeBeatsFileRequired(t *testing.T) {
	s, path := museService(t, `{"schema_version": 1, "mcpServers": {}}`)
	museSync(t, s)
	written, _ := os.ReadFile(path)
	if err := os.WriteFile(path, []byte(strings.Replace(string(written), `"url"`, `"required": true, "url"`, 1)), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.ConfigPath, []byte("mcp:\n  targets: [muse]\n  servers:\n    docs:\n      url: https://example.com/mcp\n      options:\n        muse: {mode: optional}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	museSync(t, s)
	if docs := museSettings(t, path)["mcpServers"]["docs"].(map[string]any); docs["mode"] != "optional" || docs["required"] != nil {
		t.Fatalf("docs: %v", docs)
	}
	museUnchanged(t, s)
}

// A second Muse home is a target with agent muse; its servers go to that home's settings.json.
func TestMuseAccountSyncsIntoItsConfigDir(t *testing.T) {
	s := testService(t)
	work := filepath.Join(s.Home, ".muse-work", "muse")
	config := "targets:\n  muse-work:\n    agent: muse\n    config_dir: " + work + "\nmcp:\n  targets: [muse, muse-work]\n  servers:\n    docs:\n      url: https://example.com/mcp\n"
	if err := os.WriteFile(s.ConfigPath, []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	plan := museSync(t, s)
	got := map[string]string{}
	for _, change := range plan.Changes {
		got[change.Target] = change.Path
	}
	workFile := filepath.Join(work, "settings.json")
	if len(got) != 2 || got["muse"] != filepath.Join(s.Home, ".config", "muse", "settings.json") || got["muse-work"] != workFile {
		t.Fatalf("changes: %+v", plan.Changes)
	}
	if docs := museSettings(t, workFile)["mcpServers"]["docs"]; docs == nil {
		t.Fatalf("the account's file has no docs")
	}
}

// The dashboard preview puts the server where sync would: under mcp_servers for a file that
// keeps its servers there.
func TestMusePreviewFollowsServersKey(t *testing.T) {
	s, _ := museService(t, `{"schema_version": 1, "mcp_servers": {}}`)
	rendered := s.RenderNative("docs", Server{URL: "https://example.com/mcp", Targets: []string{"muse"}})
	if len(rendered) != 1 || !strings.Contains(rendered[0].Content, `"mcp_servers"`) || !strings.Contains(rendered[0].Content, `"streamable_http"`) {
		t.Fatalf("rendered: %+v", rendered)
	}
}
