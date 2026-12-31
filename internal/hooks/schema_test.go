package hooks

import (
	"encoding/json"
	"os"
	"testing"
)

func TestHookSchemaEntryDoesNotAdvertiseUnknownFields(t *testing.T) {
	data, err := os.ReadFile("../../schemas/hooks.schema.json")
	must(t, err)
	var schema struct {
		Defs map[string]json.RawMessage `json:"$defs"`
	}
	must(t, json.Unmarshal(data, &schema))
	var definition struct {
		Properties map[string]json.RawMessage `json:"properties"`
		Additional *bool                      `json:"additionalProperties"`
	}
	must(t, json.Unmarshal(schema.Defs["entry"], &definition))
	for field := range definition.Properties {
		var value any
		// Give the parser a valid value for known fields. Schema keys must be
		// accepted source fields rather than editor-only phantom properties.
		switch field {
		case "description":
			value = "description"
		case "enabled":
			value = true
		default:
			value = map[string]any{}
		}
		doc, _ := json.Marshal(map[string]any{"bindings": map[string]any{}, field: value})
		if _, err := ParseEntry(doc); err != nil {
			t.Errorf("schema advertises rejected entry field %s: %v", field, err)
		}
	}
	if definition.Additional == nil || *definition.Additional {
		t.Fatal("schema must explicitly reject unknown entry fields with additionalProperties: false")
	}
}

func TestGitSchemaAvailableInBothScopes(t *testing.T) {
	data, err := os.ReadFile("../../schemas/hooks.schema.json")
	must(t, err)
	var schema struct {
		Defs map[string]struct {
			Properties map[string]struct {
				Ref string `json:"$ref"`
			} `json:"properties"`
		} `json:"$defs"`
	}
	must(t, json.Unmarshal(data, &schema))
	for _, scope := range []string{"bindings", "globalBindings"} {
		if ref := schema.Defs[scope].Properties["git"].Ref; ref != "#/$defs/gitBinding" {
			t.Errorf("%s cannot validate Git commands: %q", scope, ref)
		}
	}
}

func TestBlockedSchemaAvailableInBothScopes(t *testing.T) {
	data, err := os.ReadFile("../../schemas/hooks.schema.json")
	must(t, err)
	var schema struct {
		Defs map[string]struct {
			Properties map[string]struct {
				Ref string `json:"$ref"`
			} `json:"properties"`
		} `json:"$defs"`
	}
	must(t, json.Unmarshal(data, &schema))
	for _, scope := range []string{"configuration", "globalConfiguration"} {
		if ref := schema.Defs[scope].Properties["blocked"].Ref; ref != "#/$defs/blocked" {
			t.Errorf("%s cannot validate blocked rules: %q", scope, ref)
		}
	}
}
