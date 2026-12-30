package plugin

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestRoamDiscovery(t *testing.T) {
	for _, tc := range []struct {
		file, content string
		want          bool
	}{
		{"plugin.json", `{"$schema":"https://pi.dev/schemas/pi-roam-plugin.schema.json","name":"acme.polls"}`, true},
		{"src/plugin.json", `{"$schema":"https://pi.dev/schemas/pi-roam-plugin.schema.json","name":"acme.polls"}`, true},
		{"package.json", `{"name":"suite","peerDependencies":{"@earendil-works/pi-roam":"^1.12.0"}}`, true},
		{"plugins/daisy/plugin.json", `{"$schema":"https://pi.dev/schemas/pi-roam-plugin.schema.json","name":"rcarmo.daisy"}`, true},
		{"plugins/ordinary/plugin.json", `{"name":"ordinary"}`, false},
		{"plugin.json", `{"name":"ordinary"}`, false},
		{"package.json", `{"name":"demo","pi":{"extensions":["index.ts"]}}`, false},
	} {
		root := t.TempDir()
		path := filepath.Join(root, tc.file)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(tc.content), 0644); err != nil {
			t.Fatal(err)
		}
		d, err := (&Service{}).DiscoverAdd(context.Background(), root, "")
		if tc.want && (err != nil || d.RoamSource != root) {
			t.Errorf("%s: %v %v", tc.file, d, err)
		}
		if !tc.want && d != nil && d.RoamSource != "" {
			t.Errorf("false positive %s", tc.content)
		}
		if tc.want && roamAddArgument(root, "https://github.com/acme/suite", "main") != "https://github.com/acme/suite@main" {
			t.Fatal("missing git ref")
		}
		if d, _ := (&Service{ProjectRoot: root}).DiscoverAdd(context.Background(), root, ""); d != nil && d.RoamSource != "" {
			t.Fatal("project routed to global Roam")
		}
	}
}
