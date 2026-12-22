package plugin

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/pelletier/go-toml/v2"
)

var ternID = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)

func inspectTern(root string) (string, string, TargetPackage, bool) {
	info := TargetPackage{Manifest: "plugin.toml", Components: []string{}}
	path := filepath.Join(root, info.Manifest)
	_, err := os.Lstat(path)
	if err == nil {
		_, err = resolveSourcePath(root, path)
	}
	var data []byte
	if err == nil {
		data, err = os.ReadFile(path)
	}
	if os.IsNotExist(err) {
		return "", "", info, false
	}
	var m map[string]any
	if err == nil {
		err = toml.Unmarshal(data, &m)
	}
	id, _ := m["id"].(string)
	description, _ := m["description"].(string)
	info.Version, _ = m["version"].(string)
	reason := ""
	switch {
	case err != nil:
		reason = "Invalid plugin.toml: " + err.Error()
	case !validTargetID("tern", id):
		reason = "plugin.toml requires an id matching ^[a-z][a-z0-9-]{0,31}$ other than tern"
	}
	if reason != "" {
		info.block("", reason, nil)
	}
	return id, description, info, true
}

func parseTernInventory(data []byte) ([]Installed, error) {
	var envelope struct {
		Plugins []struct {
			ID      string `json:"id"`
			Version string `json:"version"`
		} `json:"plugins"`
	}
	if json.Unmarshal(data, &envelope) != nil || envelope.Plugins == nil {
		return nil, fmt.Errorf("unrecognized tern plugin inventory")
	}
	result := []Installed{}
	for _, row := range envelope.Plugins {
		if !validTargetID("tern", row.ID) {
			continue
		}
		result = append(result, Installed{ID: row.ID, Name: row.ID, Version: row.Version, Installed: true, Scope: "user"})
	}
	return result, nil
}
