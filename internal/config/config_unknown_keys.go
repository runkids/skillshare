package config

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// legacyTopLevelKeys are keys the reader still accepts although the Config
// struct no longer names them: skills metadata that migrateSkillsToRegistry
// moves to registry.yaml on an ordinary Load.
var legacyTopLevelKeys = map[string]bool{"skills": true}

// UnknownKeyWarnings returns one warning per key of the loaded document that
// names no field of the config, so a misspelt key that sync silently ignores
// is named instead. A config built in memory (not read from a file) reports
// nothing.
func (c *Config) UnknownKeyWarnings() []string {
	var warnings []string
	for _, key := range c.unknownKeys {
		warnings = append(warnings, fmt.Sprintf("unknown config key %q is ignored; check the spelling against schemas/config.schema.json", key))
	}
	return warnings
}

// unknownKeyPaths returns the dotted paths of the mapping keys in data that
// no field of Config names, in document order. A document that does not parse
// reports nothing: decodeConfig already fails on it.
func unknownKeyPaths(data []byte) []string {
	if len(data) == 0 {
		return nil
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil
	}
	root := &doc
	if root.Kind == yaml.DocumentNode {
		if len(root.Content) == 0 {
			return nil
		}
		root = root.Content[0]
	}
	var paths []string
	walkConfigKeys(root, reflect.TypeOf(Config{}), "", &paths)
	return paths
}

var yamlUnmarshalerType = reflect.TypeOf((*yaml.Unmarshaler)(nil)).Elem()
var yamlNodeType = reflect.TypeOf(yaml.Node{})

// walkConfigKeys reports the keys of node that typ does not name. typ is the
// type the config reader decodes node into.
func walkConfigKeys(node *yaml.Node, typ reflect.Type, prefix string, paths *[]string) {
	for typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	switch {
	case typ == yamlNodeType:
		return // a free-form section: its keys are data, not configuration
	case typ.Implements(yamlUnmarshalerType), reflect.PointerTo(typ).Implements(yamlUnmarshalerType):
		return // the type reads its own keys and rejects its own unknown ones (MCPConfig)
	}
	switch node.Kind {
	case yaml.MappingNode:
		switch typ.Kind() {
		case reflect.Struct:
			for i := 0; i+1 < len(node.Content); i += 2 {
				key := node.Content[i]
				if key.Kind != yaml.ScalarNode || key.ShortTag() == "!!merge" {
					continue
				}
				field, ok := configField(typ, key.Value)
				switch {
				case ok:
					walkConfigKeys(node.Content[i+1], field, prefix+key.Value+".", paths)
				case prefix == "" && legacyTopLevelKeys[key.Value]:
					// Read by the loader beside the struct (legacySkills).
				default:
					*paths = append(*paths, prefix+key.Value)
				}
			}
		case reflect.Map:
			// Map keys are data (target and project names); their values are configuration.
			for i := 0; i+1 < len(node.Content); i += 2 {
				key := node.Content[i]
				if key.Kind != yaml.ScalarNode {
					continue
				}
				walkConfigKeys(node.Content[i+1], typ.Elem(), prefix+key.Value+".", paths)
			}
		}
	case yaml.SequenceNode:
		if typ.Kind() == reflect.Slice || typ.Kind() == reflect.Array {
			for _, elem := range node.Content {
				walkConfigKeys(elem, typ.Elem(), prefix, paths)
			}
		}
	}
}

// configField returns the type of the struct field a YAML key names, following
// the yaml.v3 tag rules: "-" skips a field, an untagged field is named by its
// lowercased field name, embedded or not, and only a struct tagged ",inline"
// adds its fields to the parent's. Inline maps are not supported: the keys they
// take are reported as unknown.
func configField(typ reflect.Type, key string) (reflect.Type, bool) {
	for i := range typ.NumField() {
		field := typ.Field(i)
		if field.PkgPath != "" && !field.Anonymous {
			continue // unexported fields are not configuration
		}
		name, flags, _ := strings.Cut(field.Tag.Get("yaml"), ",")
		if slices.Contains(strings.Split(flags, ","), "inline") {
			inlined := field.Type
			for inlined.Kind() == reflect.Pointer {
				inlined = inlined.Elem()
			}
			if inlined.Kind() == reflect.Struct {
				if fieldType, ok := configField(inlined, key); ok {
					return fieldType, true
				}
			}
			continue
		}
		if name == "" {
			name = strings.ToLower(field.Name)
		}
		if name != "-" && name == key {
			return field.Type, true
		}
	}
	return nil, false
}
