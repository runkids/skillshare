//go:build !windows

package plugin

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRoamCLI(t *testing.T) {
	root := t.TempDir()
	t.Setenv("PATH", root)
	t.Setenv("LOG", filepath.Join(root, "actions"))
	script := `#!/bin/sh
case "$*" in
 "--version") echo 1.12.0 ;;
 "--pi default paths --json") echo '{"config":"/config/default","data":"/data/default"}' ;;
 "--pi default plugin sources --json") echo '{"v":1,"sources":[{"source":"dir:/tmp/My Plugins","state":{"kind":"ready"},"listing":{"layer":"app"},"plugins":["demo.a","demo.b"]}]}' ;;
 "--pi default plugin list --json") echo '{"v":1,"plugins":[{"name":"demo.a","state":"loaded","origin":"yours","switch":{"kind":"free","on":true},"requires":[],"needs":[]},{"name":"demo.b","state":"off","origin":"yours","switch":{"kind":"free","on":false},"requires":[],"needs":[]}]}' ;;
 *) echo "$*" >> "$LOG";exit 1 ;;
esac
`
	bin := filepath.Join(root, "pi-roam")
	if err := os.WriteFile(bin, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	s := Service{ConfigPath: filepath.Join(root, "config.yaml"), StateDir: root}
	inv, err := s.RoamList(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	key := inv.Sources[0].Source
	plan, err := inv.Plan("import", key)
	if err != nil {
		t.Fatal(err)
	}
	inv, err = s.ApplyRoam(ctx, inv, plan)
	if err != nil || !inv.Sources[0].Managed {
		t.Fatal(err)
	}
	plan, err = inv.Plan("remove", key)
	if err != nil || len(plan.Affected) != 2 {
		t.Fatal(err)
	}
	stale := inv
	stale.Version = "old"
	if _, err := s.ApplyRoam(ctx, stale, plan); err == nil {
		t.Fatal("stale revision")
	}
	if _, err := os.Stat(os.Getenv("LOG")); !os.IsNotExist(err) {
		t.Fatal("unexpected native write")
	}
	after, err := s.ApplyRoam(ctx, inv, plan)
	if err == nil || len(after.Sources) != 1 || !after.Sources[0].Managed {
		t.Fatal("partial failure lost binding")
	}
	data, err := os.ReadFile(os.Getenv("LOG"))
	if err != nil || strings.TrimSpace(string(data)) != "--pi default plugin remove "+key {
		t.Fatal(err, string(data))
	}
	if err := os.WriteFile(bin, []byte("#!/bin/sh\necho invalid"), 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RoamList(ctx, false); err == nil {
		t.Fatal("accepted unknown CLI")
	}
}

func TestRoamListReportsStoppedInstance(t *testing.T) {
	for _, tc := range []struct {
		name, reply string
		stopped     bool
	}{
		{"stopped", "pi-roam: not running: start it, or list the source in pi.json's plugins.sources", true},
		{"silent", "pi-roam: the server on /data/default does not answer", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			t.Setenv("PATH", root)
			t.Setenv("REPLY", tc.reply)
			// Pi Roam prints this refusal on stdout and exits 1.
			script := `#!/bin/sh
case "$*" in
 "--version") echo 1.12.0 ;;
 "--pi default paths --json") echo '{"config":"/config/default","data":"/data/default"}' ;;
 *) echo "$REPLY"; exit 1 ;;
esac
`
			if err := os.WriteFile(filepath.Join(root, "pi-roam"), []byte(script), 0755); err != nil {
				t.Fatal(err)
			}
			s := Service{ConfigPath: filepath.Join(root, "config.yaml"), StateDir: root}
			_, err := s.RoamList(context.Background(), false)
			if err == nil || (err == ErrRoamNotRunning) != tc.stopped {
				t.Fatalf("unexpected error: %v", err)
			}
			var p RoamPreview
			if err := json.Unmarshal([]byte(`{"source":"npm:demo","plugins":[{"name":"one"}]}`), &p); err != nil {
				t.Fatal(err)
			}
			if err := s.InstallRoam(context.Background(), &p, []string{"one"}); err == nil || (err == ErrRoamNotRunning) != tc.stopped {
				t.Fatalf("unexpected install error: %v", err)
			}
		})
	}
}
