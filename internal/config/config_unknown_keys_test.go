package config

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestUnknownKeyPathsNamesMisspeltKeys(t *testing.T) {
	cases := []struct {
		name string
		data string
		want string
	}{
		{
			name: "misspelt exclude under a target's skills",
			data: "targets:\n  claude:\n    skills:\n      excludes: [\"private-*\"]\n",
			want: "targets.claude.skills.excludes",
		},
		{
			name: "misspelt top-level key",
			data: "targes:\n  claude: {}\n",
			want: "targes",
		},
		{
			name: "misspelt key beside a target's flat fields",
			data: "targets:\n  claude:\n    incloud: [\"*\"]\n",
			want: "targets.claude.incloud",
		},
		{
			name: "misspelt key in a target's agents section",
			data: "targets:\n  cursor:\n    agents:\n      extention: run.sh\n",
			want: "targets.cursor.agents.extention",
		},
		{
			name: "misspelt key in a managed project",
			data: "projects:\n  /srv/app:\n    targtes: [claude]\n",
			want: "projects./srv/app.targtes",
		},
		{
			name: "misspelt key in an extra",
			data: "extras:\n  - name: rules\n    targts: []\n",
			want: "extras.targts",
		},
		{
			name: "misspelt key in instructions",
			data: "targets:\n  claude:\n    instructions:\n      pth: CLAUDE.md\n",
			want: "targets.claude.instructions.pth",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := unknownKeyPaths([]byte(tc.data))
			if !slices.Contains(got, tc.want) {
				t.Errorf("unknownKeyPaths(%q) = %v, want it to name %q", tc.data, got, tc.want)
			}
		})
	}
}

func TestUnknownKeyPathsAcceptsKnownConfig(t *testing.T) {
	data := `
source: ~/src/skills
agents_source: ~/src/agents
extras_source: ~/src/extras
follow_source_links: true
git_root: skills
mode: merge
target_naming: flat
targets:
  claude:
    agent: claude
    config_dir: ~/.claude
    cli: claude
    data_dir: ~/.local/share/claude
    unset_env: [ANTHROPIC_API_KEY]
    files: [extra.md]
    skills:
      path: ~/.claude/skills
      mode: symlink
      target_naming: flat
      include: ["*"]
      exclude: ["private-*"]
      enabled: true
      listing_budget: 0.1
    agents:
      path: ~/.claude/agents
      mode: copy
      extension: fmt.sh
    instructions:
      path: ~/.claude/CLAUDE.md
      import: true
  cursor:
    path: ~/.cursor/skills
projects:
  /srv/app:
    name: app
    targets: [claude]
    skills:
      enabled: true
    extras:
      - name: rules
        source: rules
        file: rules.md
        targets:
          - path: .cursor/rules
            mode: copy
            flatten: true
            extension: fmt.sh
            as: rules.mdx
            include: ["*.md"]
            exclude: []
    git_exclude: true
extras:
  - name: rules
    source: ~/src/extras/rules
    targets:
      - path: ~/.cursor/rules
        mode: merge
ignore: ["vendor"]
audit:
  block_threshold: HIGH
  profile: strict
  dedupe_mode: global
  enabled_analyzers: [secrets]
hub:
  default: team
  hubs:
    - label: team
      url: https://hub.test
      builtin: false
log:
  max_entries: 100
backup:
  max_count: 5
  max_size_mb: 100
context_budget:
  warn_always_loaded_tokens: 1000
  warn_on_demand_tokens: 2000
  warn_mcp_tool_tokens: 3000
tui: true
gitlab_hosts: [gitlab.example.com]
azure_hosts: [dev.azure.com]
cnb_hosts: [cnb.example.com]
gitea_hosts: [gitea.example.com]
projects_storage: shared
projects_git_exclude: true
preserve_tilde_on_save: true
sources:
  mcp: ~/src/mcp
  skills: ~/src/skills
  agents: ~/src/agents
  extras: ~/src/extras
mcp:
  targets: [claude]
  servers:
    docs:
      command: npx
plugins:
  anything: [goes, here]
bundles:
  - name: b
hooks:
  pre-sync: echo
skills:
  - name: legacy metadata
`
	if got := unknownKeyPaths([]byte(data)); len(got) != 0 {
		t.Errorf("unknownKeyPaths = %v, want no warnings on a known config", got)
	}
}

func TestSyncWarningsNameUnknownKeys(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	data := []byte("source: " + filepath.ToSlash(filepath.Join(dir, "skills")) + "\ntargets:\n  claude:\n    skills:\n      excludes: [\"private-*\"]\n")
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := decodeConfig(path, data, false)
	if err != nil {
		t.Fatal(err)
	}
	warnings, _, _ := ValidateConfigForSync(cfg)
	if !slices.ContainsFunc(warnings, func(w string) bool { return strings.Contains(w, "targets.claude.skills.excludes") }) {
		t.Errorf("ValidateConfigForSync warnings = %v, want one naming targets.claude.skills.excludes", warnings)
	}
}

func TestUnknownKeyWarningsNilForBuiltConfig(t *testing.T) {
	cfg := &Config{}
	if got := cfg.UnknownKeyWarnings(); len(got) != 0 {
		t.Errorf("UnknownKeyWarnings = %v, want none for a config not read from a file", got)
	}
}

func TestUnknownKeyPathsAcceptsMergeKeys(t *testing.T) {
	for _, data := range []string{mergeConfig, mergeListConfig} {
		if paths := unknownKeyPaths([]byte(data)); len(paths) != 0 {
			t.Errorf("unexpected warnings for YAML merge: %v", paths)
		}
	}
}

type inlineShared struct {
	Foo string `yaml:"foo"`
}

type InlineBase struct {
	Foo string `yaml:"foo"`
}

type InlineCount int

// The YAML decoder in strict mode is the reference: configField must know
// exactly the keys it accepts.
func TestConfigFieldFollowsYAMLInlineRules(t *testing.T) {
	cases := []struct {
		name string
		typ  any
		keys map[string]string // key to a value the decoder can read into it
	}{
		{"embedded without inline", struct{ InlineBase }{}, map[string]string{"foo": "x", "inlinebase": "{foo: x}"}},
		{"embedded pointer without inline", struct{ *InlineBase }{}, map[string]string{"foo": "x", "inlinebase": "{foo: x}"}},
		{"embedded non-struct", struct{ InlineCount }{}, map[string]string{"inlinecount": "1"}},
		{"inline embedded", struct {
			InlineBase `yaml:",inline"`
		}{}, map[string]string{"foo": "x", "inlinebase": "{foo: x}"}},
		{"inline embedded pointer", struct {
			*InlineBase `yaml:",inline"`
		}{}, map[string]string{"foo": "x", "inlinebase": "{foo: x}"}},
		{"inline embedded unexported", struct {
			inlineShared `yaml:",inline"`
		}{}, map[string]string{"foo": "x", "inlineshared": "{foo: x}"}},
		{"inline named field", struct {
			Base InlineBase `yaml:",omitempty,inline"`
		}{}, map[string]string{"foo": "x", "base": "{foo: x}"}},
		{"field after an inline map", struct {
			Rest map[string]string `yaml:",inline"`
			Foo  string            `yaml:"foo"`
		}{}, map[string]string{"foo": "x"}},
	}
	for _, tc := range cases {
		typ := reflect.TypeOf(tc.typ)
		for key, value := range tc.keys {
			t.Run(tc.name+"/"+key, func(t *testing.T) {
				dec := yaml.NewDecoder(strings.NewReader(key + ": " + value + "\n"))
				dec.KnownFields(true)
				err := dec.Decode(reflect.New(typ).Interface())
				if err != nil && !strings.Contains(err.Error(), "not found in type") {
					t.Fatal(err)
				}
				if _, known := configField(typ, key); known != (err == nil) {
					t.Errorf("configField knows %q = %v, yaml decode error = %v", key, known, err)
				}
			})
		}
	}
}
