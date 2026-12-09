package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestExtraSchemaRequiresTargetsUnlessRemote(t *testing.T) {
	for _, file := range []string{"schemas/config.schema.json", "schemas/project-config.schema.json"} {
		data, err := os.ReadFile(filepath.Join(findRepoRoot(t), file))
		if err != nil {
			t.Fatal(err)
		}
		var schema struct {
			Defs map[string]json.RawMessage `json:"$defs"`
		}
		if err := json.Unmarshal(data, &schema); err != nil {
			t.Fatal(err)
		}
		var extra struct {
			If struct {
				Required []string `json:"required"`
			} `json:"if"`
			Else struct {
				Required []string `json:"required"`
			} `json:"else"`
		}
		if err := json.Unmarshal(schema.Defs["extraConfig"], &extra); err != nil {
			t.Fatal(err)
		}
		if len(extra.If.Required) != 1 || extra.If.Required[0] != "remote" || len(extra.Else.Required) != 1 || extra.Else.Required[0] != "targets" {
			t.Errorf("%s: remote exception or local target requirement missing", file)
		}
	}
}
