package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"gopkg.in/yaml.v3"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestSharedFileLoadAndSave(t *testing.T) {
	dir := t.TempDir()
	shared := filepath.Join(dir, "other", "team.yaml")
	if err := os.MkdirAll(filepath.Dir(shared), 0755); err != nil {
		t.Fatal(err)
	}
	raw := "version: 1\nextras:\n  - name: rules\n    source: ./rules\n    targets:\n      - path: ./target\n  - name: hidden\n    targets: []\n  - name: local\n    targets: []\n"
	if err := os.WriteFile(shared, []byte(raw), 0644); err != nil {
		t.Fatal(err)
	}
	data := []byte("shared:\n  path: ./other/team.yaml\n  skip:\n    extras: [hidden]\nextras:\n  - name: local\n    source: /local\ntargets: {}\n")
	cfg, err := decodeConfig(filepath.Join(dir, "config.yaml"), data, false)
	if err != nil {
		t.Fatal(err)
	}
	got := cfg.TopLevelExtras()
	if len(got) != 2 || got[0].Name != "local" || got[1].Name != "rules" {
		t.Fatalf("extras: %+v", got)
	}
	if got[1].Source != filepath.Join(dir, "other", "rules") || got[1].Targets[0].Path != filepath.Join(dir, "other", "target") {
		t.Fatalf("paths: %+v", got[1])
	}
	if err := cfg.RefuseSharedOwned("rules"); err == nil || !strings.Contains(err.Error(), "shared_owned") {
		t.Fatalf("ownership: %v", err)
	}
	if err := cfg.RefuseSharedOwned("local"); err != nil {
		t.Fatal(err)
	}
	out, err := marshalConfig(cfg.cloneForSave(), nil, data)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "name: rules") || strings.Contains(string(out), "name: hidden") {
		t.Fatalf("shared extras saved: %s", out)
	}
	after, _ := os.ReadFile(shared)
	if string(after) != raw {
		t.Fatal("shared file changed")
	}
}

func TestSharedFileUnavailable(t *testing.T) {
	dir := t.TempDir()
	cfg, err := decodeConfig(filepath.Join(dir, "config.yaml"), []byte("shared: {path: missing.yaml}\ntargets: {}\n"), false)
	if err != nil || cfg.SharedFileErr() == nil || cfg.SharedFileErr().Reason != Missing {
		t.Fatalf("cfg=%+v err=%v", cfg, err)
	}
}

func TestSharedFileSavePathsNeverPersistSharedExtras(t *testing.T) {
	for mask := 0; mask < 16; mask++ {
		t.Run(fmt.Sprint(mask), func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("SKILLSHARE_CONFIG", filepath.Join(dir, "config.yaml"))
			t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
			t.Setenv("HOME", dir)
			shared := filepath.Join(dir, "shared.yaml")
			raw := "version: 1\nextras:\n  - name: remoteone\n    targets: []\n  - name: remotetwo\n    targets: []\n"
			if err := os.WriteFile(shared, []byte(raw), 0644); err != nil {
				t.Fatal(err)
			}
			local := ""
			if mask&1 != 0 {
				local = "extras:\n  - name: localone\n    targets: []\n"
			}
			skip := ""
			if mask&2 != 0 {
				skip = "  skip: {extras: [remoteone]}\n"
			}
			if mask&4 != 0 {
				skip = "  skip: {extras: ['*']}\n"
			}
			if mask&8 != 0 {
				local = "extras:\n  - name: remoteone\n    source: /local\n    targets: []\n"
			}
			input := "targets: {}\nshared:\n  path: ./shared.yaml\n" + skip + local
			path := filepath.Join(dir, "config.yaml")
			if err := os.WriteFile(path, []byte(input), 0644); err != nil {
				t.Fatal(err)
			}
			cfg, err := LoadReadOnlyPath(path)
			if err != nil {
				t.Fatal(err)
			}
			verify := func(data []byte) {
				t.Helper()
				if strings.Contains(string(data), "remotetwo") || (mask&8 == 0 && strings.Contains(string(data), "name: remoteone")) {
					t.Fatalf("shared entry persisted: %s", data)
				}
				got, _ := os.ReadFile(shared)
				if string(got) != raw {
					t.Fatal("shared file changed")
				}
			}
			candidate, err := PrepareSave(path, cfg)
			if err != nil {
				t.Fatal(err)
			}
			verify(candidate.Bytes)
			layers, err := PrepareProjectLayers(path, cfg, func(l *ProjectLayers) error { l.SetShared(filepath.Join(dir, "project"), ManagedProject{}); return nil })
			if err != nil {
				t.Fatal(err)
			}
			verify(layers.Bytes)
			if err := cfg.Save(); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			verify(got)
		})
	}
}

func TestSharedFilePrecedenceAndPortability(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	shared := filepath.Join(dir, "team.yaml")
	raw := "version: 1\nextras:\n  - name: local\n    targets: []\n  - name: skipme\n    targets: []\n  - name: apply\n    source: /outside-home/rules\n    targets:\n      - path: ./destination\n        extension: ./convert\n"
	if err := os.WriteFile(shared, []byte(raw), 0644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		skip                         string
		applied, skipped, overridden int
	}{{"[skip*]", 1, 1, 1}, {"['*']", 0, 3, 0}, {"[]", 2, 0, 1}} {
		data := []byte("targets: {}\nextras: [{name: local}]\nshared:\n  path: ./team.yaml\n  skip: {extras: " + tc.skip + "}\n")
		cfg, err := decodeConfig(filepath.Join(dir, "config.yaml"), data, false)
		if err != nil {
			t.Fatal(err)
		}
		status := cfg.SharedFileStatus()
		if status.Applied != tc.applied || status.Skipped != tc.skipped || status.Overridden != tc.overridden {
			t.Fatalf("%s: %+v", tc.skip, status)
		}
		if tc.applied > 0 && len(status.Warnings) == 0 {
			t.Fatalf("missing warning: %+v", status)
		}
	}
}

func TestSharedFileRejectsUnresolvableHomePath(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", "")
	if err := os.WriteFile(filepath.Join(dir, "team.yaml"), []byte("version: 1\nextras:\n  - name: rules\n    source: ~/rules\n    targets: []\n"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := decodeConfig(filepath.Join(dir, "config.yaml"), []byte("targets: {}\nshared: {path: ./team.yaml}\n"), false)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SharedFileErr() == nil || len(cfg.TopLevelExtras()) != 0 {
		t.Fatalf("accepted invalid path: %+v", cfg.TopLevelExtras())
	}
}

func TestSharedFileSchemaAndSectionOrder(t *testing.T) {
	root := findRepoRoot(t)
	data, err := os.ReadFile(filepath.Join(root, "schemas", "shared.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Properties           map[string]json.RawMessage `json:"properties"`
		AdditionalProperties bool                       `json:"additionalProperties"`
	}
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatal(err)
	}
	var extras struct {
		Items struct {
			Required []string `json:"required"`
		} `json:"items"`
	}
	if err := json.Unmarshal(schema.Properties["extras"], &extras); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(extras.Items.Required, "name") || slices.Contains(extras.Items.Required, "targets") {
		t.Fatalf("shared extra requires wrong fields: %+v", extras.Items.Required)
	}
	if schema.AdditionalProperties || len(schema.Properties) != 2 || schema.Properties["version"] == nil || schema.Properties["extras"] == nil {
		t.Fatalf("schema: %+v", schema)
	}
	cfg := &Config{Targets: map[string]TargetConfig{}, Shared: &SharedFileConfig{Path: "./team.yaml"}, Extras: []ExtraConfig{{Name: "local"}}}
	raw, err := marshalConfig(cfg, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Index(string(raw), "shared:") > strings.Index(string(raw), "extras:") {
		t.Fatalf("section order: %s", raw)
	}
}

func TestSharedFileRandomizedSaveIsolation(t *testing.T) {
	rng := rand.New(rand.NewSource(823))
	for iteration := 0; iteration < 32; iteration++ {
		t.Run(fmt.Sprint(iteration), func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("HOME", dir)
			t.Setenv("SKILLSHARE_CONFIG", filepath.Join(dir, "config.yaml"))
			t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
			sharedText := "version: 1\nextras:\n"
			localText := "extras:\n"
			skip := []string{}
			localNames := map[string]bool{}
			for i := 0; i < 5; i++ {
				name := fmt.Sprintf("extra%d", i)
				if rng.Intn(2) == 0 {
					sharedText += "  - name: " + name + "\n    targets: []\n"
				}
				if rng.Intn(2) == 0 {
					localText += "  - name: " + name + "\n    targets: []\n"
					localNames[name] = true
				}
				if rng.Intn(2) == 0 {
					skip = append(skip, name)
				}
			}
			if sharedText == "version: 1\nextras:\n" {
				sharedText = "version: 1\nextras: []\n"
			}
			if len(localNames) == 0 {
				localText = "extras: []\n"
			}
			sharedPath := filepath.Join(dir, "team.yaml")
			if err := os.WriteFile(sharedPath, []byte(sharedText), 0644); err != nil {
				t.Fatal(err)
			}
			configPath := filepath.Join(dir, "config.yaml")
			configText := "targets: {}\nshared:\n  path: ./team.yaml\n  skip:\n    extras: [" + strings.Join(skip, ", ") + "]\n" + localText
			if err := os.WriteFile(configPath, []byte(configText), 0644); err != nil {
				t.Fatal(err)
			}
			cfg, err := LoadReadOnlyPath(configPath)
			if err != nil {
				t.Fatal(err)
			}
			if cfg.SharedFileErr() != nil {
				t.Fatal(cfg.SharedFileErr())
			}
			verify := func(data []byte) {
				t.Helper()
				var parsed struct {
					Extras []ExtraConfig `yaml:"extras"`
				}
				if err := yaml.Unmarshal(data, &parsed); err != nil {
					t.Fatal(err)
				}
				if len(parsed.Extras) != len(localNames) {
					t.Fatalf("saved extras: %+v", parsed.Extras)
				}
				for _, e := range parsed.Extras {
					if !localNames[e.Name] {
						t.Fatalf("shared leaked: %s", e.Name)
					}
				}
				after, err := os.ReadFile(sharedPath)
				if err != nil || string(after) != sharedText {
					t.Fatal("shared file changed")
				}
			}
			candidate, err := PrepareSave(configPath, cfg)
			if err != nil {
				t.Fatal(err)
			}
			verify(candidate.Bytes)
			layers, err := PrepareProjectLayers(configPath, cfg, func(l *ProjectLayers) error { l.SetShared(filepath.Join(dir, "project"), ManagedProject{}); return nil })
			if err != nil {
				t.Fatal(err)
			}
			verify(layers.Bytes)
			if err := cfg.Save(); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(configPath)
			if err != nil {
				t.Fatal(err)
			}
			verify(data)
		})
	}
}

func TestSharedFileAbsentKeepsBaseSaveBytes(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	t.Setenv("SKILLSHARE_CONFIG", path)
	t.Setenv("HOME", dir)
	t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
	raw := []byte("targets: {}\n")
	if err := os.WriteFile(path, raw, 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadReadOnlyPath(path)
	if err != nil {
		t.Fatal(err)
	}
	candidate, err := PrepareSave(path, cfg)
	if err != nil {
		t.Fatal(err)
	}
	want := append(append([]byte{}, schemaComment...), []byte("\ntargets: {}\n")...)
	if !bytes.Equal(candidate.Bytes, want) {
		t.Fatalf("candidate: %q want %q", candidate.Bytes, want)
	}
	layers, err := PrepareProjectLayers(path, cfg, func(*ProjectLayers) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	if err := layers.Write(); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(path)
	if !bytes.Equal(after, raw) {
		t.Fatalf("noop layers: %q", after)
	}
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}
	after, _ = os.ReadFile(path)
	if !bytes.Equal(after, want) {
		t.Fatalf("save: %q want %q", after, want)
	}
}

func TestSharedFileValidationRulesAndConfigRepair(t *testing.T) {
	dir := t.TempDir()
	for _, tc := range []struct{ name, body, skip, rule string }{
		{"name", "extras: [{name: 'bad name'}]", "", "name"},
		{"duplicate", "extras: [{name: rules}, {name: rules}]", "", "duplicate-name"},
		{"mode", "extras: [{name: rules, targets: [{path: out, mode: bad}]}]", "", "invalid mode"},
		{"target", "extras: [{name: rules, targets: [{mode: copy}]}]", "", "target-path"},
		{"glob", "extras: []", "  skip: {extras: ['[']}\n", "invalid-glob"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(filepath.Join(dir, "team.yaml"), []byte("version: 1\n"+tc.body+"\n"), 0644); err != nil {
				t.Fatal(err)
			}
			cfg, err := decodeConfig(filepath.Join(dir, "config.yaml"), []byte("targets: {}\nshared:\n  path: team.yaml\n"+tc.skip), false)
			if err != nil {
				t.Fatal(err)
			}
			u := cfg.SharedFileErr()
			if u == nil || len(u.Findings) == 0 || u.Findings[0].Rule != tc.rule {
				t.Fatalf("finding: %+v", u)
			}
			if tc.name == "glob" && (u.Findings[0].Key != "shared.skip.extras" || !strings.Contains(u.Error(), "repair shared.skip.extras in config.yaml")) {
				t.Fatalf("glob: %+v", u)
			}
		})
	}
}

func TestSharedFileCloneFoldsPathWithoutMutatingOriginal(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	cfg := &Config{Shared: &SharedFileConfig{Path: filepath.Join(home, "team.yaml")}}
	clone := cfg.cloneForSave()
	if clone.Shared.Path != "~/team.yaml" || cfg.Shared.Path != filepath.Join(home, "team.yaml") {
		t.Fatalf("clone=%q original=%q", clone.Shared.Path, cfg.Shared.Path)
	}
}

func TestSharedFileEscapedCredentialsAndNullLists(t *testing.T) {
	secret := "user" + ":" + "pass" + "@" + "host"
	escaped := strings.Replace(secret, "@", `\x40`, 1)
	_, unavailable := CheckSharedFile("team.yaml", []byte("version: 1\nextras:\n  - name: rules\n    source: \"https://"+escaped+"/rules\"\n"))
	if unavailable == nil || unavailable.Reason != Privacy {
		t.Fatalf("escaped credentials: %+v", unavailable)
	}
	for _, raw := range []string{"version: 1\nextras:\n", "version: 1\nextras:\n  - name: rules\n    targets:\n"} {
		if _, unavailable := CheckSharedFile("team.yaml", []byte(raw)); unavailable != nil {
			t.Fatalf("null list: %+v", unavailable)
		}
	}
}

func TestIsExtensionPath(t *testing.T) {
	for _, tc := range []struct {
		value string
		want  bool
	}{
		{"formatter", false}, {"./formatter", true}, {"dir/formatter", true}, {`dir\formatter`, true}, {".formatter", true}, {"", false},
	} {
		if got := IsExtensionPath(tc.value); got != tc.want {
			t.Errorf("IsExtensionPath(%q) = %v, want %v", tc.value, got, tc.want)
		}
	}
}

func TestSharedSkipIgnoresCase(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "team.yaml"), []byte("version: 1\nextras: [{name: Hooks}]\n"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := decodeConfig(filepath.Join(dir, "config.yaml"), []byte("targets: {}\nshared: {path: team.yaml, skip: {extras: [hooks]}}\n"), false)
	if err != nil || cfg.SharedFileErr() != nil || len(cfg.TopLevelExtras()) != 0 {
		t.Fatalf("skip failed: %+v, %v", cfg, err)
	}
}

func TestSharedInvalidOptionsGiveSafeReason(t *testing.T) {
	for _, tc := range []struct{ target, reason string }{{"as: privatevalue", "as requires file"}, {"mode: privatevalue", "invalid mode"}, {"include: ['[privatevalue']", "invalid include pattern"}} {
		t.Run(tc.reason, func(t *testing.T) {
			dir := t.TempDir()
			raw := "version: 1\nextras:\n  - name: rules\n    targets:\n      - path: /tmp/test\n        " + tc.target + "\n"
			if err := os.WriteFile(filepath.Join(dir, "team.yaml"), []byte(raw), 0644); err != nil {
				t.Fatal(err)
			}
			cfg, err := decodeConfig(filepath.Join(dir, "config.yaml"), []byte("targets: {}\nshared: {path: team.yaml}\n"), false)
			if err != nil || cfg.SharedFileErr() == nil {
				t.Fatalf("expected error: %v", err)
			}
			got := cfg.SharedFileErr().Error()
			if !strings.Contains(got, tc.reason) || strings.Contains(got, "privatevalue") {
				t.Fatalf("unsafe or unhelpful error: %s", got)
			}
		})
	}
}

func TestSharedFileSchemaPathDescriptions(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(findRepoRoot(t), "schemas", "shared.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Properties struct {
			Extras struct {
				Items struct {
					Description string `json:"description"`
					Properties  struct {
						Name struct {
							Description string `json:"description"`
						} `json:"name"`
						Source struct {
							Description string `json:"description"`
						} `json:"source"`
						Targets struct {
							Description string `json:"description"`
							Items       struct {
								Properties struct {
									Path struct {
										Description string `json:"description"`
									} `json:"path"`
									Extension struct {
										Description string `json:"description"`
									} `json:"extension"`
								} `json:"properties"`
							} `json:"items"`
						} `json:"targets"`
					} `json:"properties"`
				} `json:"items"`
			} `json:"extras"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatal(err)
	}
	item := schema.Properties.Extras.Items
	for field, description := range map[string]string{"extra": item.Description, "name": item.Properties.Name.Description, "source": item.Properties.Source.Description, "targets": item.Properties.Targets.Description, "target path": item.Properties.Targets.Items.Properties.Path.Description, "extension": item.Properties.Targets.Items.Properties.Extension.Description} {
		if description == "" || strings.Contains(description, "project") {
			t.Errorf("%s description = %q", field, description)
		}
	}
	for field, description := range map[string]string{"source": item.Properties.Source.Description, "target path": item.Properties.Targets.Items.Properties.Path.Description, "extension": item.Properties.Targets.Items.Properties.Extension.Description} {
		if !strings.Contains(description, "shared file") {
			t.Errorf("%s description does not identify shared file as base: %q", field, description)
		}
	}
}
