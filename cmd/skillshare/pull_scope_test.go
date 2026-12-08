package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestPulledScopeSyncArgs(t *testing.T) {
	for gitRoot, want := range map[string][][]string{
		"":       {{"--global"}},
		"skills": {{"--global"}},
		"agents": {{"agents", "--global"}},
		"extras": {{"extras", "--global"}},
		"root":   {{"--global"}, {"agents", "--global"}, {"extras", "--global"}},
	} {
		if got := pulledScopeSyncArgs(gitRoot); !reflect.DeepEqual(got, want) {
			t.Errorf("pulledScopeSyncArgs(%q) = %v, want %v", gitRoot, got, want)
		}
	}
}

func TestPullPushDryRunDoesNotMigrateConfig(t *testing.T) {
	for _, args := range [][]string{{"pull", "--dry-run"}, {"push", "--pull", "--dry-run"}} {
		t.Run(args[0], func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("HOME", dir)
			t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "config"))
			t.Setenv("XDG_DATA_HOME", filepath.Join(dir, "data"))
			t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
			path := filepath.Join(dir, "config.yaml")
			original := "source: " + dir + "\ntargets:\n  demo:\n    path: " + filepath.Join(dir, "target") + "\n    mode: copy\n"
			if err := os.WriteFile(path, []byte(original), 0644); err != nil {
				t.Fatal(err)
			}
			t.Setenv("SKILLSHARE_CONFIG", path)
			if args[0] == "pull" {
				_ = cmdPull(args[1:])
			} else {
				_ = cmdPush(args[1:])
			}
			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(after) != original {
				t.Errorf("dry run migrated config: %s", after)
			}
		})
	}
}
