package mcp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

const globalOverrideConfig = `mcp:
  targets: [pi, claude]
  servers:
    docs:
      url: https://docs.example.com/mcp
      piOptions: {exposure: codemode, timeout: 30}
  projects:
    $TMP/api:
      overrides:
        docs:
          piOptions: {exposure: direct}
    $TMP/blog: {}
`

// projectPiEntry is the entry for name in a root's .pi/mcp.json, nil when there is none.
func projectPiEntry(t *testing.T, root, name string) map[string]any {
	t.Helper()
	data := readFile(t, filepath.Join(root, ".pi", "mcp.json"))
	if data == "" {
		return nil
	}
	native, err := ParseNative("pi", []byte(data))
	if err != nil {
		t.Fatal(err)
	}
	if native.Entries[name] == nil {
		return nil
	}
	// Compare the JSON shape, as Pi reads it.
	raw, _ := json.Marshal(native.Entries[name])
	var entry map[string]any
	_ = json.Unmarshal(raw, &entry)
	return entry
}

func TestGlobalOverrideWritesOnlyPisExposureIntoTheProject(t *testing.T) {
	s, tmp := projectsService(t, globalOverrideConfig)
	applyProjects(t, s)
	if got, want := projectPiEntry(t, filepath.Join(tmp, "api"), "docs"), map[string]any{"exposure": "direct"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("api's Pi entry = %v, want %v", got, want)
	}
	if got := projectPiEntry(t, filepath.Join(tmp, "blog"), "docs"); got != nil {
		t.Fatalf("blog got api's override: %v", got)
	}
	if _, err := os.Stat(filepath.Join(tmp, "api", ".mcp.json")); !os.IsNotExist(err) {
		t.Fatalf("an override of a global server reached Claude's project file: %v", err)
	}
}

func TestGlobalOverrideCarriesTheExposureIntoTheToolPolicy(t *testing.T) {
	s, tmp := projectsService(t, strings.Replace(globalOverrideConfig, "piOptions: {exposure: codemode, timeout: 30}", "tools: {allow: [get_*]}", 1))
	applyProjects(t, s)
	got := projectPiEntry(t, filepath.Join(tmp, "api"), "docs")
	if got["exposure"] != "direct" || !reflect.DeepEqual(got["toolExposure"], map[string]any{"get_*": "direct", "*": "hidden"}) {
		t.Fatalf("api's Pi entry = %v; the allowed tools would stay at the global exposure", got)
	}
}

func TestGlobalOverrideRules(t *testing.T) {
	for name, tc := range map[string]struct{ override, want string }{
		"targets":       {"docs: {targets: [pi]}", "only piOptions.exposure and piOptions.toolExposure"},
		"tools":         {"docs: {tools: {deny: [delete_*]}}", "only piOptions.exposure and piOptions.toolExposure"},
		"other option":  {"docs: {piOptions: {timeout: 5}}", "only piOptions.exposure and piOptions.toolExposure"},
		"agent options": {"docs: {options: {codex: {startup_timeout_sec: 5}}}", "only piOptions.exposure and piOptions.toolExposure"},
		"bad exposure":  {"docs: {piOptions: {exposure: sideways}}", "exposure"},
	} {
		t.Run(name, func(t *testing.T) {
			config := strings.Replace(globalOverrideConfig, "docs:\n          piOptions: {exposure: direct}", tc.override, 1)
			s, _ := projectsService(t, config)
			if _, err := s.Preview(); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want error containing %q, got %v", tc.want, err)
			}
		})
	}
}

func TestGlobalOverrideAndSwitchOfOneServerAreRefused(t *testing.T) {
	s, _ := projectsService(t, strings.Replace(globalOverrideConfig, "    $TMP/blog: {}", "      servers:\n        docs: {disabled: true}\n    $TMP/blog: {}", 1))
	if _, err := s.Preview(); err == nil || !strings.Contains(err.Error(), "both under overrides and under servers") {
		t.Fatalf("want a refusal, got %v", err)
	}
}

func TestGlobalOverrideInARootWithoutPiWritesNothingAndSaysSo(t *testing.T) {
	s, tmp := projectsService(t, strings.Replace(globalOverrideConfig, "    $TMP/api:\n", "    $TMP/api:\n      targets: [claude]\n", 1))
	plan := applyProjects(t, s)
	if got := projectPiEntry(t, filepath.Join(tmp, "api"), "docs"); got != nil {
		t.Fatalf("a root without Pi got a Pi entry: %v", got)
	}
	if !strings.Contains(strings.Join(plan.Notices, "\n"), "exposure of docs") {
		t.Fatalf("no notice for an override that goes nowhere: %v", plan.Notices)
	}
}

func TestGlobalOverrideTakesOverTheSwitchAndBack(t *testing.T) {
	switched := strings.Replace(globalOverrideConfig, "      overrides:\n        docs:\n          piOptions: {exposure: direct}\n", "      servers:\n        docs: {disabled: true}\n", 1)
	for name, tc := range map[string]struct {
		from, to string
		want     map[string]any
	}{
		"switch to override": {switched, globalOverrideConfig, map[string]any{"exposure": "direct"}},
		"override to switch": {globalOverrideConfig, switched, map[string]any{"enabled": false}},
	} {
		t.Run(name, func(t *testing.T) {
			s, tmp := projectsService(t, tc.from)
			applyProjects(t, s)
			if err := os.WriteFile(s.ConfigPath, []byte(strings.ReplaceAll(tc.to, "$TMP", tmp)), 0600); err != nil {
				t.Fatal(err)
			}
			applyProjects(t, s)
			if got := projectPiEntry(t, filepath.Join(tmp, "api"), "docs"); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("api's Pi entry = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestGlobalOverrideMutationSetsAndClearsTheEntry(t *testing.T) {
	s, tmp := projectsService(t, globalOverrideConfig)
	blog := filepath.Join(tmp, "blog")
	set := Override{PiOptions: PiOptions{"exposure": "deferred"}}
	if _, err := s.Mutate(Mutation{Project: blog, Name: "docs", Override: &set}, "", false); err != nil {
		t.Fatal(err)
	}
	applyProjects(t, s)
	if got := projectPiEntry(t, blog, "docs"); got["exposure"] != "deferred" {
		t.Fatalf("blog's Pi entry = %v", got)
	}
	if _, err := s.Mutate(Mutation{Project: blog, Name: "docs", Override: &Override{}}, "", false); err != nil {
		t.Fatal(err)
	}
	applyProjects(t, s)
	if got := projectPiEntry(t, blog, "docs"); got != nil {
		t.Fatalf("clearing the override left its entry: %v", got)
	}
}

func TestChangingAGlobalServerDropsItsOverrides(t *testing.T) {
	for name, m := range map[string]func(api string) Mutation{
		"remove": func(string) Mutation { return Mutation{Name: "docs", Remove: true} },
		"shared": func(string) Mutation {
			return Mutation{Name: "docs", Server: &Server{URL: "https://docs.example.com/mcp", Global: new(bool)}, Replace: true}
		},
		"switched off in the root": func(api string) Mutation {
			return Mutation{Project: api, Name: "docs", Server: &Server{Disabled: true}}
		},
	} {
		t.Run(name, func(t *testing.T) {
			s, tmp := projectsService(t, globalOverrideConfig)
			api := filepath.Join(tmp, "api")
			if _, err := s.Mutate(m(api), "", false); err != nil {
				t.Fatal(err)
			}
			if got := loadOverrides(t, s, api); got != nil {
				t.Fatalf("override kept: %v", got)
			}
		})
	}
}

func TestCheckReportsAGlobalOverrideUnderItsServer(t *testing.T) {
	s, tmp := projectsService(t, globalOverrideConfig)
	// Pi's /mcp wrote another exposure for docs in api; sync would have to replace it.
	if err := os.MkdirAll(filepath.Join(tmp, "api", ".pi"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "api", ".pi", "mcp.json"), []byte(`{"mcpServers":{"docs":{"exposure":"deferred"}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	report, err := s.Check(offlineCheck())
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range findings(t, report, "docs") {
		if f.Level == "error" && strings.Contains(f.Message, "Pi project override") && strings.Contains(f.Message, filepath.Join(tmp, "api")) {
			return
		}
	}
	t.Fatalf("no conflict for api's override under docs: %+v", findings(t, report, "docs"))
}

func TestReplacingAGlobalOverrideTurnedOffInPiSettles(t *testing.T) {
	s, tmp := projectsService(t, globalOverrideConfig)
	applyProjects(t, s)
	// Pi's /mcp "Disable in this project" adds enabled to the entry sync wrote.
	path := filepath.Join(tmp, "api", ".pi", "mcp.json")
	if err := os.WriteFile(path, []byte(`{"mcpServers":{"docs":{"exposure":"direct","enabled":false}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	replace := []Resolution{{Target: "pi", Name: "docs", Action: "replace"}}
	plan, err := s.PreviewResolved(replace)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApplyResolved(plan.Revision, replace); err != nil {
		t.Fatal(err)
	}
	if next := applyProjects(t, s); next.Blocked {
		t.Fatalf("the replaced entry conflicts again: %+v", next.Changes)
	}
	if got := projectPiEntry(t, filepath.Join(tmp, "api"), "docs"); !reflect.DeepEqual(got, map[string]any{"exposure": "direct"}) {
		t.Fatalf("api's Pi entry = %v", got)
	}
}

func TestRemovingAGlobalServerUnmanagedKeepsItsProjectOverrideEntries(t *testing.T) {
	s, tmp := projectsService(t, globalOverrideConfig)
	applyProjects(t, s)
	if _, err := s.Mutate(Mutation{Name: "docs", Remove: true, Unmanage: true}, "", false); err != nil {
		t.Fatal(err)
	}
	applyProjects(t, s)
	if got := projectPiEntry(t, filepath.Join(tmp, "api"), "docs"); got == nil {
		t.Fatal("stop managing removed api's Pi entry")
	}
}

func TestToolCostsCountAnOverriddenGlobalServerOnce(t *testing.T) {
	s, tmp := projectsService(t, globalOverrideConfig)
	counted := ToolCost{Tools: 1, Tokens: 100, Checked: time.Now()}
	if err := writeJSONFile(s.toolCostsPath(), toolCostFile{Version: 1, Servers: map[string]map[string]ToolCost{"": {"docs": counted}}}); err != nil {
		t.Fatal(err)
	}
	report, err := s.ToolCosts()
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range report.Groups {
		if g.Root == filepath.Join(tmp, "api") && g.Target == "pi" && g.Tokens != 100 {
			t.Fatalf("api's Pi group = %+v; docs is counted in the global list", g)
		}
	}
}

// A project of a Pi account writes Pi's project file, so the override reaches it there too.
func TestGlobalOverrideReachesAPiAccount(t *testing.T) {
	s, _ := agentAccountService(t, "pi", "")
	tmp := s.Home
	if err := os.Mkdir(filepath.Join(tmp, "api"), 0755); err != nil {
		t.Fatal(err)
	}
	config := strings.ReplaceAll(strings.Replace(globalOverrideConfig, "targets: [pi, claude]", "targets: [pi-work, claude]", 1), "$TMP", tmp)
	data, err := os.ReadFile(s.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.ConfigPath, append(data, config...), 0600); err != nil {
		t.Fatal(err)
	}
	applyProjects(t, s)
	if got := projectPiEntry(t, filepath.Join(tmp, "api"), "docs"); got["exposure"] != "direct" {
		t.Fatalf("api's Pi entry = %v, want the override through the Pi account", got)
	}
}
