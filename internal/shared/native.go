package shared

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
	"skillshare/internal/config"
)

var nativeKinds = []string{"hooks", "mcp", "plugins"}

// Keep untouched declarations as YAML nodes. In particular, hooks.projects,
// plugin receipts in older configs and MCP project overrides are local.
func nativeEntries(cfg *config.Config, kind string, create bool) (*yaml.Node, error) {
	var section *yaml.Node
	var field string
	switch kind {
	case "mcp":
		if cfg.Sources.MCP != "" {
			return nil, fmt.Errorf("sources.mcp is configured")
		}
		if cfg.MCP == nil {
			if !create {
				return nil, nil
			}
			cfg.MCP = &config.MCPConfig{}
		}
		if _, _, err := cfg.MCP.ServeEdit(); err != nil {
			return nil, fmt.Errorf("invalid local mcp settings")
		}
		if cfg.MCP.Servers == nil && create {
			cfg.MCP.Servers = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		}
		section = cfg.MCP.Servers
	case "hooks":
		section, field = &cfg.Hooks, "entries"
	case "plugins":
		section, field = &cfg.Plugins, "packages"
		if section.Kind != 0 {
			var p struct {
				Version int `yaml:"version"`
			}
			if section.Decode(&p) != nil || p.Version != 2 {
				return nil, fmt.Errorf("local plugins require version 2")
			}
		}
	default:
		return nil, fmt.Errorf("unknown shared kind")
	}
	if section == nil {
		return nil, nil
	}
	if section.Kind == 0 {
		if !create {
			return nil, nil
		}
		*section = yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		if kind == "plugins" {
			setNative(section, "version", &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: "2"})
		}
	}
	if field != "" && section.Kind == yaml.MappingNode {
		child := nativeField(section, field)
		if child == nil && create {
			child = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
			setNative(section, field, child)
		}
		section = child
	}
	if section != nil && section.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("invalid local %s section", kind)
	}
	return section, nil
}

func nativeField(section *yaml.Node, key string) *yaml.Node {
	if section != nil {
		for i := 0; i < len(section.Content); i += 2 {
			if section.Content[i].Value == key {
				return section.Content[i+1]
			}
		}
	}
	return nil
}

func setNative(section *yaml.Node, key string, value *yaml.Node) {
	for i := 0; i < len(section.Content); i += 2 {
		if section.Content[i].Value == key {
			if value == nil {
				section.Content = slices.Delete(section.Content, i, i+2)
			} else {
				section.Content[i+1] = value
			}
			return
		}
	}
	if value != nil {
		section.Content = append(section.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, value)
	}
}

func localNative(section *yaml.Node, name string) (json.RawMessage, error) {
	node := nativeField(section, name)
	if node == nil {
		return nil, nil
	}
	var value map[string]any
	if err := node.Decode(&value); err != nil {
		return nil, fmt.Errorf("invalid local declaration")
	}
	return json.Marshal(value)
}

func publishNative(cfg *config.Config, m *Manifest, s *State, kind, name string) error {
	section, err := nativeEntries(cfg, kind, false)
	if err != nil {
		return err
	}
	raw, err := localNative(section, name)
	if err != nil || raw == nil {
		return fmt.Errorf("no readable local %s entry %q", kind, name)
	}
	if err := checkNative(kind, name, raw); err != nil {
		return err
	}
	key := kind + "/" + name
	if current := m.Section(kind)[name]; current != nil && digest(current) != s.Applied[key] && digest(current) != digest(raw) {
		return fmt.Errorf("%s changed in the repository; sync before publishing", key)
	}
	m.Section(kind)[name] = raw
	s.Applied[key] = digest(raw)
	s.Approved[key] = s.Applied[key]
	return nil
}

func validateNative(_ *config.Config, m *Manifest) error {
	for _, kind := range nativeKinds {
		for name, raw := range m.Section(kind) {
			if err := checkNative(kind, name, raw); err != nil {
				return err
			}
		}
	}
	return nil
}

// Reconcile declarations only. The native services still own their plans,
// consent prompts, installed files, backups and private receipts.
func reconcileNative(cfg *config.Config, m *Manifest, s *State, _ bool, selected ...string) ([]string, error) {
	var notices []string
	keys := map[string]bool{}
	for _, kind := range nativeKinds {
		for name := range m.Section(kind) {
			keys[kind+"/"+name] = true
		}
	}
	for key := range s.Applied {
		kind, _, _ := strings.Cut(key, "/")
		if slices.Contains(nativeKinds, kind) {
			keys[key] = true
		}
	}
	for _, key := range slices.Sorted(maps.Keys(keys)) {
		kind, name, _ := strings.Cut(key, "/")
		if len(selected) > 0 && !slices.Contains(selected, kind) {
			continue
		}
		raw := m.Section(kind)[name]
		remove := raw == nil || s.Off[key]
		applied := s.Applied[key]
		if remove && applied == "" {
			continue
		}
		if !remove && s.Approved[key] != digest(raw) {
			notices = append(notices, "pending review: skillshare shared review "+kind+" "+name)
			continue
		}
		section, err := nativeEntries(cfg, kind, false)
		if err != nil {
			notices = append(notices, fmt.Sprintf("%s skipped: %v", key, err))
			continue
		}
		local, err := localNative(section, name)
		if err != nil || local != nil && digest(local) != applied || local == nil && applied != "" {
			notices = append(notices, key+": kept local changes")
			continue
		}
		if remove {
			setNative(section, name, nil)
			delete(s.Applied, key)
			if raw == nil {
				delete(s.Approved, key)
			}
			notices = append(notices, key+" removed")
			continue
		}
		if applied == digest(raw) {
			continue
		}
		var value map[string]any
		var node yaml.Node
		if json.Unmarshal(raw, &value) != nil || node.Encode(value) != nil {
			return nil, fmt.Errorf("invalid %s declaration", key)
		}
		// A nil target list inherits mcp.targets. An explicit empty list
		// keeps a server in Skillshare without writing any client files.
		if kind == "mcp" && value["targets"] == nil && (cfg.MCP == nil || len(cfg.MCP.Targets) == 0) {
			notices = append(notices, key+" skipped: configure mcp.targets on this machine first")
			continue
		}
		if section == nil {
			section, err = nativeEntries(cfg, kind, true)
			if err != nil {
				return nil, err
			}
		}
		setNative(section, name, &node)
		s.Applied[key] = digest(raw)
		notices = append(notices, key+" applied")
	}
	return notices, nil
}
