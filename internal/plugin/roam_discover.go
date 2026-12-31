package plugin

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// A bare plugin.json is also used by other tools. Only route to Roam on an
// explicit schema or package declaration, without loading any plugin code.
func roamAddArgument(root, source, ref string) string {
	if link, _ := githubPluginLink(source); link != nil {
		return ""
	}
	if ref != "" {
		if !strings.HasPrefix(source, "https://") || strings.Contains(ref, "@") {
			return ""
		}
		source += "@" + ref
	}
	if !validRoamRef(source) {
		return ""
	}
	read := func(path string, dst any) bool {
		path = filepath.Join(root, path)
		if noSymlink(root, path) != nil {
			return false
		}
		data, err := readManifestFile(path)
		return err == nil && json.Unmarshal(data, dst) == nil
	}
	var pkg struct {
		Peers map[string]string `json:"peerDependencies"`
	}
	if read("package.json", &pkg) && pkg.Peers["@earendil-works/pi-roam"] != "" {
		return source
	}
	isRoamManifest := func(path string) bool {
		var manifest struct {
			Schema string `json:"$schema"`
			Name   string `json:"name"`
		}
		return read(path, &manifest) && manifest.Schema == "https://pi.dev/schemas/pi-roam-plugin.schema.json" && roamName.MatchString(manifest.Name)
	}
	if isRoamManifest("plugin.json") || isRoamManifest("src/plugin.json") {
		return source
	}

	// A collection installs as one source, even when several plugins match.
	dir := filepath.Join(root, "plugins")
	if noSymlink(root, dir) != nil {
		return ""
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	for _, entry := range entries {
		if entry.IsDir() && isRoamManifest(filepath.Join("plugins", entry.Name(), "plugin.json")) {
			return source
		}
	}
	return ""
}
