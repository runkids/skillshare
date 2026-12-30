package mcp

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// A project turns off a server that the Agent's global config defines by writing an
// entry holding only the switch; the Agent merges it over the global one by field.
func TestDisabledTurnsOffGlobalServerInProject(t *testing.T) {
	s := testService(t)
	s.ProjectRoot = filepath.Join(s.Home, "project")
	source := "mcp:\n  servers:\n    docs:\n      disabled: true\n      targets: [opencode, kilocode]\n"
	if err := os.WriteFile(s.ConfigPath, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	plan, err := s.Preview()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Apply(plan.Revision); err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]string{
		"opencode.json": `{"mcp":{"docs":{"enabled":false}}}`,
		"kilo.jsonc":    `{"mcp":{"docs":{"enabled":false}}}`,
	} {
		data, err := os.ReadFile(filepath.Join(s.ProjectRoot, file))
		if err != nil {
			t.Fatal(err)
		}
		var got, expected any
		if json.Unmarshal(data, &got) != nil || json.Unmarshal([]byte(want), &expected) != nil {
			t.Fatalf("%s: %s", file, data)
		}
		a, _ := json.Marshal(got)
		b, _ := json.Marshal(expected)
		if string(a) != string(b) {
			t.Fatalf("%s: got %s want %s", file, a, b)
		}
	}
	if plan, err = s.Preview(); err != nil || len(plan.Changes) != 2 || plan.Changes[0].Action != "unchanged" {
		t.Fatalf("not idempotent: %+v %v", plan, err)
	}
	if err := os.WriteFile(s.ConfigPath, []byte("mcp:\n  servers: {}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if plan, err = s.Preview(); err != nil || len(plan.Changes) != 2 || plan.Changes[0].Action != "remove" {
		t.Fatalf("switch not removed with its source: %+v %v", plan, err)
	}
}

func TestDisabledRejected(t *testing.T) {
	for name, tc := range map[string]struct {
		project bool
		server  string
		want    string
	}{
		"global mode":       {false, "disabled: true\n      targets: [opencode]", "project"},
		"whole-entry agent": {true, "disabled: true\n      targets: [cursor]", "cursor"},
		"codex":             {true, "disabled: true\n      targets: [codex]", "whole config"},
		"with a command":    {true, "disabled: true\n      command: tool\n      targets: [opencode]", "leave out"},
	} {
		t.Run(name, func(t *testing.T) {
			s := testService(t)
			if tc.project {
				s.ProjectRoot = filepath.Join(s.Home, "project")
			}
			if err := os.WriteFile(s.ConfigPath, []byte("mcp:\n  servers:\n    docs:\n      "+tc.server+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := s.Preview(); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want %q, got %v", tc.want, err)
			}
		})
	}
}

// Pi's switch needs nothing from the global server, so a project's own config can save one
// although it cannot see the global config.
func TestPiSwitchSavedInProjectMode(t *testing.T) {
	s := testService(t)
	s.ProjectRoot = filepath.Join(s.Home, "project")
	if err := os.WriteFile(s.ConfigPath, []byte("mcp:\n  servers: {}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Mutate(Mutation{Name: "docs", Server: &Server{Disabled: true, Targets: []string{"pi"}}}, "", false); err != nil {
		t.Fatal(err)
	}
}

// The dashboard's preview must refuse what saving would refuse.
func TestPreviewRefusesDisabledInGlobalMode(t *testing.T) {
	s := testService(t)
	got := s.RenderNative("docs", Server{Disabled: true, Targets: []string{"opencode"}})
	if len(got) != 1 || got[0].Content != "" || !strings.Contains(got[0].Error, "project mode") {
		t.Fatalf("preview %+v", got)
	}
}

// Claude Code replaces a whole entry across scopes, so a lone switch in .mcp.json would
// break the server. It keeps a per-project off list in ~/.claude.json instead, the one
// /mcp edits. The global config may manage a server of the same name in that same file.
func TestClaudeDisabledUsesProjectOffList(t *testing.T) {
	global := testService(t)
	plan, err := global.Preview()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = global.Apply(plan.Revision); err != nil {
		t.Fatal(err)
	}
	s := *global
	home, err := filepath.EvalSymlinks(s.Home)
	if err != nil {
		t.Fatal(err)
	}
	s.ProjectRoot = filepath.Join(home, "project")
	s.ConfigPath = filepath.Join(s.ProjectRoot, ".skillshare", "config.yaml")
	if err := os.MkdirAll(filepath.Dir(s.ConfigPath), 0755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(s.Home, ".claude.json")
	var document map[string]any
	data, _ := os.ReadFile(file)
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	document["projects"] = map[string]any{s.ProjectRoot: map[string]any{"disabledMcpServers": []string{"mine"}}}
	data, _ = json.Marshal(document)
	if err := os.WriteFile(file, data, 0600); err != nil {
		t.Fatal(err)
	}
	offList := func() string {
		t.Helper()
		var got struct {
			McpServers map[string]any
			Projects   map[string]struct{ DisabledMcpServers []string }
		}
		data, _ := os.ReadFile(file)
		if err := json.Unmarshal(data, &got); err != nil || got.McpServers["docs"] == nil {
			t.Fatalf("user-scope docs lost: %s", data)
		}
		return strings.Join(got.Projects[s.ProjectRoot].DisabledMcpServers, ",")
	}
	sync := func(source, action string) {
		t.Helper()
		if err := os.WriteFile(s.ConfigPath, []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
		plan, err := s.Preview()
		if err != nil || plan.Blocked || len(plan.Changes) != 1 || plan.Changes[0].Action != action || plan.Changes[0].Target != "claude" {
			t.Fatalf("want %s: %+v %v", action, plan, err)
		}
		if _, err = s.Apply(plan.Revision); err != nil {
			t.Fatal(err)
		}
	}
	off := "mcp:\n  servers:\n    docs:\n      disabled: true\n      targets: [claude]\n"
	sync(off, "add")
	if got := offList(); got != "mine,docs" {
		t.Fatalf("off list %q", got)
	}
	if _, err := os.Stat(filepath.Join(s.ProjectRoot, ".mcp.json")); !os.IsNotExist(err) {
		t.Fatal("the switch belongs in ~/.claude.json, not .mcp.json")
	}
	sync(off, "unchanged")
	sync("mcp:\n  servers: {}\n", "remove")
	if got := offList(); got != "mine" {
		t.Fatalf("off list after removal %q", got)
	}
	// A name the person turned off in /mcp is theirs: never claimed, never removed.
	sync("mcp:\n  servers:\n    mine:\n      disabled: true\n      targets: [claude]\n", "unchanged")
	if err := os.WriteFile(s.ConfigPath, []byte("mcp:\n  servers: {}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if plan, err = s.Preview(); err != nil || len(plan.Changes) != 0 {
		t.Fatalf("claimed the person's own switch: %+v %v", plan, err)
	}
	if got := s.RenderNative("docs", Server{Disabled: true, Targets: []string{"claude"}}); got[0].Error != "" || got[0].Path != file || !strings.Contains(got[0].Content, "disabledMcpServers") {
		t.Fatalf("preview %+v", got)
	}
}

// One plan writes ~/.claude.json twice: the user-scope servers, then the off list of a
// root under mcp.projects that turns one of them off. Both live in that one file.
func TestClaudeProjectsOffListSharesTheGlobalFile(t *testing.T) {
	s := testService(t)
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(s.Home, ".claude.json")
	write := func(project string) {
		t.Helper()
		source := "mcp:\n  targets: [claude]\n  servers:\n    docs:\n      url: https://example.com/mcp\n  projects:\n    " + root + ":\n      servers:\n" + project
		if err := os.WriteFile(s.ConfigPath, []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
		plan, err := s.Preview()
		if err != nil || plan.Blocked {
			t.Fatalf("preview %+v %v", plan, err)
		}
		// Both changes name ~/.claude.json as claude, so only Root tells the off switch from
		// the server. The dashboard needs it to keep the switch out of the global list.
		var roots []string
		for _, c := range plan.Changes {
			if c.Path == file && c.Target == "claude" && c.Name == "docs" {
				roots = append(roots, c.Root)
			}
		}
		slices.Sort(roots)
		if want := []string{"", root}; !slices.Equal(roots, want) {
			t.Fatalf("roots of the docs changes are %q, want %q", roots, want)
		}
		if _, err := s.Apply(plan.Revision); err != nil {
			t.Fatal(err)
		}
	}
	read := func() (map[string]any, []string) {
		t.Helper()
		var got struct {
			McpServers map[string]any
			Projects   map[string]struct{ DisabledMcpServers []string }
		}
		data, _ := os.ReadFile(file)
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatalf("%v: %s", err, data)
		}
		return got.McpServers, got.Projects[root].DisabledMcpServers
	}

	write("        docs:\n          disabled: true\n          targets: [claude]\n")
	servers, off := read()
	if servers["docs"] == nil {
		t.Fatal("the off list overwrote the user-scope server")
	}
	if strings.Join(off, ",") != "docs" {
		t.Fatalf("off list %q", off)
	}
	if _, err := os.Stat(filepath.Join(root, ".mcp.json")); !os.IsNotExist(err) {
		t.Fatal("the switch belongs in ~/.claude.json, not .mcp.json")
	}

	// Turning it back on removes only the name, leaving the server it named.
	write("        {}\n")
	if servers, off = read(); servers["docs"] == nil || len(off) != 0 {
		t.Fatalf("back on: %v %q", servers["docs"], off)
	}
}

// Claude Code lets a local-scope server win over .mcp.json and the user scope, whole.
func TestClaudeLocalScopeShadowIsReported(t *testing.T) {
	s := testService(t)
	home, err := filepath.EvalSymlinks(s.Home)
	if err != nil {
		t.Fatal(err)
	}
	s.ProjectRoot = filepath.Join(home, "project")
	local, _ := json.Marshal(map[string]any{"projects": map[string]any{s.ProjectRoot: map[string]any{"mcpServers": map[string]any{"docs": map[string]any{"command": "other"}}}}})
	if err := os.WriteFile(filepath.Join(s.Home, ".claude.json"), local, 0600); err != nil {
		t.Fatal(err)
	}
	plan, err := s.Preview()
	if err != nil || plan.Blocked {
		t.Fatalf("%+v %v", plan, err)
	}
	for _, c := range plan.Changes {
		if shadowed := strings.Contains(c.Message, "local scope"); shadowed != (c.Target == "claude") {
			t.Fatalf("%s: %q", c.Target, c.Message)
		}
	}
}

// The plan says which changes only flip a switch, so a review can say "turned off here"
// rather than "new server entry". A removal has no source entry left to ask.
func TestPlanMarksSwitchOnlyChanges(t *testing.T) {
	s := testService(t)
	s.ProjectRoot = filepath.Join(s.Home, "project")
	marks := func(source, action string) map[string]bool {
		t.Helper()
		if err := os.WriteFile(s.ConfigPath, []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
		plan, err := s.Preview()
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]bool{}
		for _, c := range plan.Changes {
			if c.Action != action {
				t.Fatalf("%s %s: %s, want %s", c.Target, c.Name, c.Action, action)
			}
			got[c.Target+"/"+c.Name] = c.Switch
		}
		if _, err = s.Apply(plan.Revision); err != nil {
			t.Fatal(err)
		}
		return got
	}
	want := map[string]bool{"opencode/docs": true, "claude/docs": true, "opencode/own": false}
	added := marks("mcp:\n  servers:\n    docs:\n      disabled: true\n      targets: [opencode, claude]\n    own:\n      command: tool\n      targets: [opencode]\n", "add")
	if !maps.Equal(added, want) {
		t.Fatalf("add: got %v want %v", added, want)
	}
	if removed := marks("mcp:\n  servers: {}\n", "remove"); !maps.Equal(removed, want) {
		t.Fatalf("remove: got %v want %v", removed, want)
	}
}

// A switch that names no targets follows the project: it goes to the Agents the project uses,
// that the global server reaches and that have a switch. Storing the list instead left it
// stale as soon as the project's targets changed.
func TestSwitchWithoutTargetsFollowsTheProject(t *testing.T) {
	for name, tc := range map[string]struct {
		global, project string
		want            []string
	}{
		"only what the project uses":    {"claude, opencode, kilocode, pi", "opencode, kilocode", []string{"kilocode", "opencode"}},
		"only what the server reaches":  {"claude, codex, pi", "claude, opencode", []string{"claude"}},
		"skips an Agent with no switch": {"cursor, opencode, pi", "cursor, opencode, pi", []string{"opencode", "pi"}},
	} {
		t.Run(name, func(t *testing.T) {
			s, tmp := projectsService(t, "mcp:\n  servers:\n    docs:\n      command: tool\n      targets: ["+tc.global+"]\n  projects:\n    $TMP/p1:\n      targets: ["+tc.project+"]\n      servers:\n        docs:\n          disabled: true\n")
			plan, err := s.Preview()
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, c := range plan.Changes {
				if c.Root == filepath.Join(tmp, "p1") {
					got = append(got, c.Target)
				}
			}
			slices.Sort(got)
			if !slices.Equal(got, tc.want) {
				t.Fatalf("got %v want %v", got, tc.want)
			}
		})
	}
}

// Pi's switch is its project override, as Pi's /mcp writes it: the global server keeps its
// command, args, env and credentials, and none of them reach the project file.
func TestPiSwitchIsAnOverride(t *testing.T) {
	s, tmp := projectsService(t, "mcp:\n  servers:\n    docs:\n      command: tool\n      args: [--port, \"3000\"]\n      env: {TOKEN: {fromEnv: TOKEN}}\n      targets: [opencode, pi]\n    web:\n      url: https://example.com/mcp?key=secret\n      headers: {Authorization: {fromEnv: AUTH}}\n      targets: [pi]\n  projects:\n    $TMP/p1:\n      targets: [opencode, pi]\n      servers:\n        docs:\n          disabled: true\n        web:\n          disabled: true\n")
	plan := applyProjects(t, s)
	for _, c := range plan.Changes {
		if c.Root == filepath.Join(tmp, "p1") && !c.Switch {
			t.Fatalf("not a switch: %+v", c)
		}
	}
	data, err := os.ReadFile(filepath.Join(tmp, "p1", ".pi", "mcp.json"))
	if err != nil {
		t.Fatal(err)
	}
	var file struct{ McpServers map[string]map[string]any }
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	want := map[string]map[string]any{"docs": {"enabled": false}, "web": {"enabled": false}}
	if !reflect.DeepEqual(file.McpServers, want) {
		t.Fatalf("project .pi/mcp.json: %s", data)
	}
	if global, _ := os.ReadFile(filepath.Join(tmp, ".pi", "agent", "mcp.json")); !strings.Contains(string(global), "3000") {
		t.Fatalf("global .pi/agent/mcp.json lost the server: %s", global)
	}
}

// OpenCode 2 drops a project entry without its type and command or url, so the switch carries
// the global server's executable name or its url's origin, and nothing that may hold a secret.
func TestOpenCodeSwitchCarriesTheGlobalEndpoint(t *testing.T) {
	s, tmp := projectsService(t, "mcp:\n  servers:\n    docs:\n      command: /home/me/bin/tool\n      args: [--port, \"3000\"]\n      env: {TOKEN: {fromEnv: TOKEN}}\n      targets: [opencode]\n    web:\n      url: https://example.com/secret-key/mcp?key=secret\n      headers: {Authorization: {fromEnv: AUTH}}\n      targets: [opencode]\n  projects:\n    $TMP/p1:\n      targets: [opencode]\n      servers:\n        docs:\n          disabled: true\n        web:\n          disabled: true\n")
	plan := applyProjects(t, s)
	for _, c := range plan.Changes {
		if c.Root == filepath.Join(tmp, "p1") && !c.Switch {
			t.Fatalf("not a switch: %+v", c)
		}
	}
	if slices.Contains(plan.Notices, OpenCodeSwitchNotice) {
		t.Fatalf("notice for a switch with its endpoint: %v", plan.Notices)
	}
	data, err := os.ReadFile(filepath.Join(tmp, "p1", "opencode.json"))
	if err != nil {
		t.Fatal(err)
	}
	var file struct{ MCP map[string]map[string]any }
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	want := map[string]map[string]any{
		"docs": {"type": "local", "command": []any{"tool"}, "enabled": false},
		"web":  {"type": "remote", "url": "https://example.com", "enabled": false},
	}
	if !reflect.DeepEqual(file.MCP, want) {
		t.Fatalf("project opencode.json: %s", data)
	}
	if plan, err := s.Preview(); err != nil || slices.ContainsFunc(plan.Changes, func(c Change) bool { return c.Action != "unchanged" }) {
		t.Fatalf("not idempotent: %+v %v", plan, err)
	}
}

// The global server may leave this config while OpenCode still defines it, so a switch that
// carries its endpoint keeps it rather than falling back to the switch OpenCode 2 ignores.
// One edited since sync is no longer the switch sync wrote, so it is a conflict.
func TestOpenCodeSwitchKeepsItsEndpointWithoutTheGlobalServer(t *testing.T) {
	s, tmp := projectsService(t, "mcp:\n  servers:\n    docs:\n      command: tool\n      targets: [opencode]\n  projects:\n    $TMP/p1:\n      targets: [opencode]\n      servers:\n        docs:\n          disabled: true\n")
	applyProjects(t, s)
	project := filepath.Join(tmp, "p1", "opencode.json")
	written, _ := os.ReadFile(project)
	// OpenCode's own per-server timeout sits next to the switch.
	if err := os.WriteFile(project, []byte(strings.Replace(string(written), `"enabled"`, `"timeout": {"startup": 1000}, "enabled"`, 1)), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.ConfigPath, []byte(strings.ReplaceAll("mcp:\n  servers: {}\n  projects:\n    $TMP/p1:\n      targets: [opencode]\n      servers:\n        docs:\n          disabled: true\n", "$TMP", tmp)), 0600); err != nil {
		t.Fatal(err)
	}
	plan, err := s.Preview()
	if c := changeFor(plan, project, "docs"); err != nil || c == nil || c.Action != "unchanged" || slices.Contains(plan.Notices, OpenCodeSwitchNotice) {
		t.Fatalf("kept switch: %+v %v", plan, err)
	}
	if err := os.WriteFile(project, []byte(strings.Replace(string(written), `"tool"`, `"tool", "--edited"`, 1)), 0600); err != nil {
		t.Fatal(err)
	}
	if plan, err = s.Preview(); err != nil || changeFor(plan, project, "docs").Action != "conflict" {
		t.Fatalf("edited switch: %+v %v", plan, err)
	}
}

// Without the global server there is no endpoint to write, so the switch stays alone, which
// OpenCode 1 merges and OpenCode 2 ignores; the plan says so.
func TestOpenCodeSwitchWithoutTheGlobalServerWarns(t *testing.T) {
	s := testService(t)
	s.ProjectRoot = filepath.Join(s.Home, "project")
	if err := os.WriteFile(s.ConfigPath, []byte("mcp:\n  servers:\n    docs:\n      disabled: true\n      targets: [opencode]\n"), 0600); err != nil {
		t.Fatal(err)
	}
	plan, err := s.Preview()
	if err != nil || !slices.Contains(plan.Notices, OpenCodeSwitchNotice) {
		t.Fatalf("notices: %v %v", plan, err)
	}
}

// The dashboard's preview of a project under mcp.projects shows what sync writes.
func TestPreviewOfAnOpenCodeSwitchCarriesTheGlobalEndpoint(t *testing.T) {
	s, tmp := projectsService(t, "mcp:\n  servers:\n    docs:\n      command: tool\n      targets: [opencode]\n  projects:\n    $TMP/p1:\n      servers: {}\n")
	s.ProjectRoot = filepath.Join(tmp, "p1")
	got := s.RenderNative("docs", Server{Disabled: true, Targets: []string{"opencode"}})
	if len(got) != 1 || got[0].Error != "" || !strings.Contains(got[0].Content, `"command"`) {
		t.Fatalf("preview %+v", got)
	}
}

// Earlier releases wrote the global server's command next to the switch. Pi reads that entry
// as a project server, and turning it on in Pi's /mcp starts it without args or env, so the
// next sync rewrites it as the override.
func TestPiSwitchReplacesTheEndpointSwitch(t *testing.T) {
	s, tmp := projectsService(t, "mcp:\n  servers: {}\n  projects:\n    $TMP/p1:\n      targets: [pi]\n      servers:\n        docs:\n          command: tool\n          piOptions: {enabled: false}\n")
	applyProjects(t, s)
	project := filepath.Join(tmp, "p1", ".pi", "mcp.json")
	if data, _ := os.ReadFile(project); !strings.Contains(string(data), `"command": "tool"`) {
		t.Fatalf("no endpoint switch to start from: %s", data)
	}
	config, _ := os.ReadFile(s.ConfigPath)
	if err := os.WriteFile(s.ConfigPath, []byte(strings.Replace(string(config), "command: tool\n          piOptions: {enabled: false}", "disabled: true", 1)), 0600); err != nil {
		t.Fatal(err)
	}
	applyProjects(t, s)
	data, _ := os.ReadFile(project)
	var file struct{ McpServers map[string]map[string]any }
	if err := json.Unmarshal(data, &file); err != nil || !reflect.DeepEqual(file.McpServers["docs"], map[string]any{"enabled": false}) {
		t.Fatalf("project .pi/mcp.json: %s", data)
	}
}

// The override Pi's /mcp wrote is the switch sync would write, so it is no conflict.
func TestPiSwitchMatchesOverrideFromPi(t *testing.T) {
	s, tmp := projectsService(t, "mcp:\n  servers: {}\n  projects:\n    $TMP/p1:\n      targets: [pi]\n      servers:\n        docs:\n          disabled: true\n")
	writePiProjectFile(t, filepath.Join(tmp, "p1"), `{"mcpServers":{"docs":{"enabled":false}}}`)
	plan, err := s.Preview()
	if err != nil {
		t.Fatal(err)
	}
	if c := changeFor(plan, filepath.Join(tmp, "p1", ".pi", "mcp.json"), "docs"); c == nil || c.Action != "unchanged" {
		t.Fatalf("%+v", c)
	}
}

// An override from Pi that also sets exposure or toolExposure is not the switch sync writes,
// although Skillshare's ownership hash leaves those fields out.
func TestPiSwitchConflictsWithLargerOverrideFromPi(t *testing.T) {
	s, tmp := projectsService(t, "mcp:\n  servers: {}\n  projects:\n    $TMP/p1:\n      targets: [pi]\n      servers:\n        docs:\n          disabled: true\n")
	writePiProjectFile(t, filepath.Join(tmp, "p1"), `{"mcpServers":{"docs":{"enabled":false,"exposure":"direct"}}}`)
	plan, err := s.Preview()
	if err != nil {
		t.Fatal(err)
	}
	c := changeFor(plan, filepath.Join(tmp, "p1", ".pi", "mcp.json"), "docs")
	if c == nil || c.Action != "conflict" || !strings.HasPrefix(c.Message, "existing entry is a Pi project override") {
		t.Fatalf("%+v", c)
	}
}

// Once sync owns the switch, Pi settings added to it in Pi are kept, as on any managed Pi
// entry; turning the server back on in Pi is a conflict.
func TestPiSwitchOwnedBySync(t *testing.T) {
	for name, tc := range map[string]struct{ entry, action string }{
		"exposure added": {"{\n  \"enabled\": false,\n  \"exposure\": \"direct\"\n}", "unchanged"},
		"turned back on": {"{\n  \"enabled\": true\n}", "conflict"},
	} {
		t.Run(name, func(t *testing.T) {
			s, tmp := projectsService(t, "mcp:\n  servers: {}\n  projects:\n    $TMP/p1:\n      targets: [pi]\n      servers:\n        docs:\n          disabled: true\n")
			applyProjects(t, s)
			writePiProjectFile(t, filepath.Join(tmp, "p1"), `{"mcpServers":{"docs":`+tc.entry+`}}`)
			plan, err := s.Preview()
			if err != nil {
				t.Fatal(err)
			}
			if c := changeFor(plan, filepath.Join(tmp, "p1", ".pi", "mcp.json"), "docs"); c == nil || c.Action != tc.action {
				t.Fatalf("%+v", c)
			}
		})
	}
}

// Removing the switch takes the Pi entry away.
func TestPiSwitchRemovedWithTheEntry(t *testing.T) {
	s, tmp := projectsService(t, "mcp:\n  servers:\n    docs:\n      command: tool\n      targets: [pi]\n  projects:\n    $TMP/p1:\n      targets: [pi]\n      servers:\n        docs:\n          disabled: true\n")
	applyProjects(t, s)
	project := filepath.Join(tmp, "p1", ".pi", "mcp.json")
	if data, _ := os.ReadFile(project); !strings.Contains(string(data), "docs") {
		t.Fatalf("switch not in Pi: %s", data)
	}
	config, _ := os.ReadFile(s.ConfigPath)
	if err := os.WriteFile(s.ConfigPath, []byte(strings.Replace(string(config), "        docs:\n          disabled: true\n", "        {}\n", 1)), 0600); err != nil {
		t.Fatal(err)
	}
	applyProjects(t, s)
	if data, _ := os.ReadFile(project); strings.Contains(string(data), "docs") {
		t.Fatalf("switch still in Pi: %s", data)
	}
}

// A switch that names pi keeps it; there is nothing left to migrate.
func TestPiSwitchNamedInTargetsStays(t *testing.T) {
	s, tmp := projectsService(t, "mcp:\n  servers:\n    docs:\n      command: tool\n      targets: [opencode, pi]\n  projects:\n    $TMP/p1:\n      servers:\n        docs:\n          disabled: true\n          targets: [pi]\n")
	plan, err := s.Preview()
	if err != nil || plan.Blocked || len(plan.Notices) != 0 {
		t.Fatalf("%+v %v", plan, err)
	}
	var got []string
	for _, c := range plan.Changes {
		if c.Root == filepath.Join(tmp, "p1") {
			got = append(got, c.Target)
		}
	}
	if !slices.Equal(got, []string{"pi"}) {
		t.Fatalf("got %v", got)
	}
}

func TestClaudeDisabledResolvesWorktreeSubfolderAndSymlink(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	mainRepo := filepath.Join(base, "repo")
	worktreeGitDir := filepath.Join(mainRepo, ".git", "worktrees", "wt")
	if err := os.MkdirAll(worktreeGitDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(worktreeGitDir, "commondir"), []byte("../..\n"), 0600); err != nil {
		t.Fatal(err)
	}

	worktree := filepath.Join(base, "wt")
	if err := os.MkdirAll(worktree, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(worktree, ".git"), []byte("gitdir: "+worktreeGitDir+"\n"), 0600); err != nil {
		t.Fatal(err)
	}

	subfolder := filepath.Join(mainRepo, "packages", "app")
	if err := os.MkdirAll(subfolder, 0755); err != nil {
		t.Fatal(err)
	}

	realStandalone := filepath.Join(base, "disk", "standalone")
	if err := os.MkdirAll(realStandalone, 0755); err != nil {
		t.Fatal(err)
	}
	linkParent := filepath.Join(base, "code")
	if err := os.Symlink(filepath.Join(base, "disk"), linkParent); err != nil {
		t.Fatal(err)
	}
	symlinkedProj := filepath.Join(linkParent, "standalone")

	readOffLists := func(claudeFile string) map[string][]string {
		t.Helper()
		data, err := os.ReadFile(claudeFile)
		if err != nil {
			t.Fatal(err)
		}
		var doc struct {
			Projects map[string]struct {
				DisabledMcpServers []string `json:"disabledMcpServers"`
			} `json:"projects"`
		}
		if err := json.Unmarshal(data, &doc); err != nil {
			t.Fatalf("%v: %s", err, data)
		}
		out := map[string][]string{}
		for k, v := range doc.Projects {
			if len(v.DisabledMcpServers) > 0 {
				out[k] = v.DisabledMcpServers
			}
		}
		return out
	}

	for _, tc := range []struct {
		name        string
		projectRoot string
		wantKey     string
		wantMessage bool
	}{
		{name: "main repo", projectRoot: mainRepo, wantKey: mainRepo, wantMessage: true},
		{name: "linked worktree", projectRoot: worktree, wantKey: mainRepo, wantMessage: true},
		{name: "repository subfolder", projectRoot: subfolder, wantKey: mainRepo, wantMessage: true},
		{name: "symlinked project", projectRoot: symlinkedProj, wantKey: realStandalone, wantMessage: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := testService(t)
			s.ProjectRoot = tc.projectRoot
			s.ConfigPath = filepath.Join(tc.projectRoot, ".skillshare", "config.yaml")
			if err := os.MkdirAll(filepath.Dir(s.ConfigPath), 0755); err != nil {
				t.Fatal(err)
			}
			source := "mcp:\n  servers:\n    docs:\n      disabled: true\n      targets: [claude]\n"
			if err := os.WriteFile(s.ConfigPath, []byte(source), 0600); err != nil {
				t.Fatal(err)
			}

			plan, err := s.Preview()
			if err != nil || plan.Blocked || len(plan.Changes) != 1 {
				t.Fatalf("preview: %+v %v", plan, err)
			}
			msg := plan.Changes[0].Message
			if tc.wantMessage && (!strings.Contains(msg, tc.wantKey) || !strings.Contains(msg, "worktrees")) {
				t.Fatalf("expected repo-wide message naming %s, got %q", tc.wantKey, msg)
			}
			if !tc.wantMessage && msg != "" {
				t.Fatalf("unexpected message %q", msg)
			}

			if _, err := s.Apply(plan.Revision); err != nil {
				t.Fatal(err)
			}
			claudeFile := filepath.Join(s.Home, ".claude.json")
			got := readOffLists(claudeFile)
			if want := map[string][]string{tc.wantKey: {"docs"}}; !reflect.DeepEqual(got, want) {
				t.Fatalf("got off lists %v, want %v", got, want)
			}

			// Removing the switch cleans up the resolved key.
			if err := os.WriteFile(s.ConfigPath, []byte("mcp:\n  servers: {}\n"), 0600); err != nil {
				t.Fatal(err)
			}
			plan, err = s.Preview()
			if err != nil || len(plan.Changes) != 1 || plan.Changes[0].Action != "remove" {
				t.Fatalf("remove preview: %+v %v", plan, err)
			}
			if _, err := s.Apply(plan.Revision); err != nil {
				t.Fatal(err)
			}
			if got := readOffLists(claudeFile); len(got) != 0 {
				t.Fatalf("expected empty off lists after removal, got %v", got)
			}
		})
	}

	t.Run("migrates legacy worktree key on sync", func(t *testing.T) {
		s := testService(t)
		s.ProjectRoot = worktree
		s.ConfigPath = filepath.Join(worktree, ".skillshare", "config.yaml")
		if err := os.MkdirAll(filepath.Dir(s.ConfigPath), 0755); err != nil {
			t.Fatal(err)
		}
		claudeFile := filepath.Join(s.Home, ".claude.json")
		legacyDoc, _ := json.Marshal(map[string]any{
			"projects": map[string]any{
				worktree: map[string]any{"disabledMcpServers": []string{"docs"}},
			},
		})
		if err := os.WriteFile(claudeFile, legacyDoc, 0600); err != nil {
			t.Fatal(err)
		}

		legacyTarget := claudeOffPrefix + worktree
		legacyRoot := worktree
		legacyState := ledger{
			Version: 1,
			Entries: map[string]ownership{
				ownershipKey(legacyTarget, claudeFile, "docs"): {
					Owner:  s.ConfigPath,
					Target: legacyTarget,
					Path:   claudeFile,
					Name:   "docs",
					Hash:   entryHash(managedEntry(legacyTarget, map[string]any{"disabled": true})),
					Root:   &legacyRoot,
				},
			},
		}
		stateData, _ := json.MarshalIndent(legacyState, "", "  ")
		if err := os.MkdirAll(filepath.Dir(s.statePath()), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(s.statePath(), append(stateData, '\n'), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(s.ConfigPath, []byte("mcp:\n  servers:\n    docs:\n      disabled: true\n      targets: [claude]\n"), 0600); err != nil {
			t.Fatal(err)
		}

		plan, err := s.Preview()
		if err != nil || plan.Blocked || len(plan.Notices) != 0 {
			t.Fatalf("legacy migration preview: %+v %v (notices=%v)", plan, err, plan.Notices)
		}
		if _, err := s.Apply(plan.Revision); err != nil {
			t.Fatal(err)
		}
		if got := readOffLists(claudeFile); !reflect.DeepEqual(got, map[string][]string{mainRepo: {"docs"}}) {
			t.Fatalf("expected legacy worktree entry migrated to main repo, got %v", got)
		}
	})
}

func TestClaudeDisabledSiblingProjects(t *testing.T) {
	s, tmp := projectsService(t, `mcp:
  targets: [claude]
  servers:
    docs:
      url: https://example.com/docs
    tools:
      url: https://example.com/tools
  projects:
    $TMP/p1:
      targets: [claude]
      servers:
        tools:
          disabled: true
    $TMP/p2:
      targets: [claude]
      servers:
        docs:
          disabled: true
`)
	if err := os.Mkdir(filepath.Join(tmp, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	p, err := s.Preview()
	if err != nil || p.Blocked {
		t.Fatalf("preview: %+v %v", p, err)
	}
	second := filepath.Join(tmp, "p2")
	file := filepath.Join(tmp, ".claude.json")
	for _, c := range p.Changes {
		if c.Switch && c.Name == "docs" && c.Root != second {
			t.Errorf("wrong scope: %+v", c)
		}
	}
	if got := p.EntryChanges(file, second); len(got) != 1 || got[0].Path != "docs" {
		t.Errorf("wrong changes: %+v", got)
	}
	if _, err := s.ApplyProject(p.Revision, second); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(file)
	if err != nil || !strings.Contains(string(data), `"docs"`) || strings.Contains(string(data), `"tools"`) {
		t.Fatalf("wrong switches: %s, %v", data, err)
	}
	state, _, err := s.loadLedger()
	if err != nil || len(state.Entries) != 1 {
		t.Fatalf("ownership: %+v, %v", state, err)
	}
	p.source.unmanaged = map[string]bool{second + "\x00docs": true}
	p.source.forget(state, "")
	if len(state.Entries) != 0 {
		t.Fatalf("still owned: %+v", state)
	}
}
