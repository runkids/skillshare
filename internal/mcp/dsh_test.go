package mcp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// dshList writes files under a DSH home and lists them as "profile: name transport state".
func dshList(t *testing.T, files map[string]string) []string {
	t.Helper()
	home := filepath.Join(t.TempDir(), "dsh")
	for name, text := range files {
		path := filepath.Join(home, name, dshPatchFile)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	got := []string{}
	for _, group := range (&Service{ConfigDirs: map[string]string{"dsh": home}}).ListDSH() {
		name := group.Profile
		if name == "" {
			name = "shared"
		}
		if group.Problem != "" {
			got = append(got, name+" is "+group.Problem)
		}
		for _, server := range group.Servers {
			got = append(got, strings.Join(strings.Fields(name+": "+server.Name+" "+server.Transport+" "+server.State), " "))
		}
	}
	return got
}

const dshClientRow = `- insert:
    - id: gh
      name: "@deepseek-ai/dsh-mcp-client"
      config: {serverName: github, transport: stdio, command: npx, env: {TOKEN: hunter2}}
`

func dshInto(group string) string {
	return "- id: " + group + "\n  insert: [{name: \"@deepseek-ai/dsh-mcp-client\", config: {serverName: added}}]\n"
}

func TestListDSH(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"no DSH", nil, []string{}},
		{"no MCP servers", map[string]string{"": "[]\n", "profiles/web": "- {id: theme, disabled: true}\n"}, []string{}},
		{"a server of its own, and one from the manager's server row", map[string]string{"profiles/web": dshClientRow + `    - name: "@deepseek-ai/dsh-mcp-manager/server"
      disabled: true
      config: {serverName: docs, transport: streamable-http, url: https://example.com}
`}, []string{"web: docs http off", "web: github stdio"}},
		{"the Settings list, which overrides a bundle's row by id only", map[string]string{"profiles/web": `- id: mcp
  config:
    servers:
      a: {transport: stdio, command: x, enabled: false}
      b: {transport: streamable-http, url: x}
      c: {transport: stdio, command: x, enabled: !!js env.C}
`}, []string{"web: a stdio off", "web: b http", "web: c stdio unknown"}},
		{"another plugin's servers", map[string]string{"profiles/web": "- {id: lsp, config: {servers: {go: {cmd: gopls}}}}\n"}, []string{}},
		{"one name twice, which shows as the one in use", map[string]string{"profiles/web": "- {id: mcp, config: {servers: {github: {transport: stdio, enabled: false}}}}\n" + dshClientRow}, []string{"web: github stdio"}},
		{"inside a group and an agent preset", map[string]string{"profiles/web": `- insert:
    - id: g
      group: true
      disabled: true
      config:
        - {name: "@deepseek-ai/dsh-mcp-client", config: {serverName: in-group}}
        - ~
    - name: cordis:group
      config:
        - {name: "@deepseek-ai/dsh-mcp-client", config: {serverName: in-named-group}}
    - name: some-preset
      config:
        plugins:
          - {name: "@deepseek-ai/dsh-mcp-client", config: {serverName: in-preset}}
          - not-a-row
`}, []string{"web: in-group off", "web: in-named-group", "web: in-preset"}},
		{"the shared file turns a profile's server off", map[string]string{
			"": "- {id: gh, disabled: true}\n", "profiles/web": dshClientRow,
		}, []string{"web: github stdio shared-off"}},
		{"the shared file turns a profile's server back on", map[string]string{
			"": "- {id: gh, disabled: false}\n", "profiles/web": dshClientRow + "- {id: gh, disabled: true}\n",
		}, []string{"web: github stdio"}},
		{"the shared file decides with an expression", map[string]string{
			"": "- {id: gh, disabled: !!js env.X}\n", "profiles/web": dshClientRow,
		}, []string{"web: github stdio unknown"}},
		{"the shared file skips a row with another name", map[string]string{
			"": "- {id: gh, name: other, disabled: true}\n", "profiles/web": dshClientRow,
		}, []string{"web: github stdio"}},
		{"the shared file replaces the Settings list", map[string]string{
			"":             "- {id: mcp, config: {servers: {b: {transport: stdio}, c: {transport: stdio}}}}\n",
			"profiles/web": "- {id: mcp, config: {servers: {a: {transport: stdio}, b: {transport: stdio}}}}\n",
		}, []string{"shared: b stdio", "shared: c stdio", "web: a stdio shared-off", "web: b stdio"}},
		{"the shared file renames a profile's server", map[string]string{
			"": "- {id: gh, config: {serverName: gitlab, transport: stdio}}\n", "profiles/web": dshClientRow,
		}, []string{"web: github stdio shared-off", "web: gitlab stdio"}},
		{"an override never reaches into an agent preset", map[string]string{
			"": "- {id: gh, disabled: true}\n", "profiles/web": `- insert:
    - name: some-preset
      config: {plugins: [{group: true, config: [{id: gh, name: "@deepseek-ai/dsh-mcp-client", config: {serverName: github}}]}]}
`,
		}, []string{"web: github"}},
		{"a bundle's group turned off after the profile adds to it", map[string]string{"profiles/web": dshInto("tools") + "- {id: tools, disabled: true}\n"}, []string{"web: added off"}},
		{"the shared file adds to a profile's group", map[string]string{
			"": dshInto("tools"), "profiles/web": "- insert: [{id: tools, group: true, disabled: true, config: []}]\n", "profiles/work": "- insert: [{id: tools, group: true, config: []}]\n",
		}, []string{"web: added off", "work: added"}},
		{"the shared file overrides its own row, not a profile's with the same id", map[string]string{
			"": "- insert: [{id: gh, name: \"@deepseek-ai/dsh-mcp-client\", config: {serverName: docs}}]\n- {id: gh, disabled: true}\n", "profiles/web": dshClientRow,
		}, []string{"shared: docs off", "web: github stdio"}},
		{"entries DSH skips", map[string]string{"profiles/web": dshClientRow + dshInto("gh") + "- {id: gh, insert: [], disabled: true}\n"}, []string{"web: github stdio"}},
		{"a bundle's group given new rows", map[string]string{"profiles/web": dshInto("tools") + "- {id: tools, config: [{name: \"@deepseek-ai/dsh-mcp-client\", config: {serverName: docs}}]}\n"}, []string{"web: docs"}},
		{"files DSH refuses", map[string]string{
			"": "", "profiles/a": "- id: [\n", "profiles/b": "mcp: {}\n", "profiles/c": "- text\n",
			"profiles/d": "[]\n---\n[]\n", "profiles/e": "- &r {id: r, group: true, config: [*r]}\n", "profiles/web": dshClientRow,
		}, []string{"shared is invalid", "a is invalid", "b is invalid", "c is invalid", "d is invalid", "e is invalid", "web: github stdio"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := dshList(t, tt.files); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
}

func TestListDSHReportsUnreadableFile(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs file permissions")
	}
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, dshPatchFile), nil, 0); err != nil {
		t.Fatal(err)
	}
	got := (&Service{ConfigDirs: map[string]string{"dsh": home}}).ListDSH()
	if len(got) != 1 || got[0].Problem != "unreadable" {
		t.Fatalf("got %+v", got)
	}
}

func TestListDSHLeavesOutSecrets(t *testing.T) {
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, dshPatchFile), []byte(dshClientRow), 0600); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal((&Service{ConfigDirs: map[string]string{"dsh": home}}).ListDSH()[0].Servers)
	if err != nil || string(data) != `[{"name":"github","transport":"stdio"}]` {
		t.Fatalf("got %s, %v", data, err)
	}
}
