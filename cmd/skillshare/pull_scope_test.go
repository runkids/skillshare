package main

import (
	"os"
	"path/filepath"
	"reflect"
	"skillshare/internal/config"
	"skillshare/internal/utils"
	"strings"
	"testing"
	"time"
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

func TestSyncPulledScopeSkipsEmptySharedExtras(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	path := filepath.Join(dir, "config.yaml")
	t.Setenv("SKILLSHARE_CONFIG", path)
	if err := os.MkdirAll(filepath.Join(dir, "skills"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "shared.yaml"), []byte("version: 1\nextras: []\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("git_root: extras\nsource: "+filepath.Join(dir, "skills")+"\ntargets: {}\nshared: {path: ./shared.yaml}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadReadOnlyPath(path)
	if err != nil {
		t.Fatal(err)
	}
	var syncErr error
	output := captureStdout(t, func() { syncErr = syncPulledScope(cfg) })
	if syncErr != nil || strings.Contains(output, "No extras configured") {
		t.Fatalf("empty extras step was not skipped: %v %s", syncErr, output)
	}
	target := filepath.Join(dir, "target")
	if err := os.MkdirAll(target, 0755); err != nil {
		t.Fatal(err)
	}
	placed := filepath.Join(target, "rule.md")
	if err := os.WriteFile(placed, []byte("rule"), 0644); err != nil {
		t.Fatal(err)
	}
	hash, err := utils.FileHash(placed)
	if err != nil {
		t.Fatal(err)
	}
	extra := config.ExtraConfig{Name: "old", Source: filepath.Join(dir, "old"), Targets: []config.ExtraTargetConfig{{Path: target, Mode: "copy"}}}
	if err := cfg.SaveSharedPlacements([]config.SharedPlacement{{Extra: extra, Placed: map[string]string{"rule.md": hash}}}); err != nil {
		t.Fatal(err)
	}
	output = captureStdout(t, func() { syncErr = syncPulledScope(cfg) })
	if syncErr != nil {
		t.Fatalf("sync with records: %v %s", syncErr, output)
	}
	if _, err := os.Lstat(placed); !os.IsNotExist(err) {
		t.Fatalf("recorded departure was not detached: %v %s", err, output)
	}
}

func TestSyncExtrasJSONLocalOnlyOmitsDetach(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "state"))
	path := filepath.Join(dir, "config.yaml")
	t.Setenv("SKILLSHARE_CONFIG", path)
	src, dst := filepath.Join(dir, "extra"), filepath.Join(dir, "target")
	for _, p := range []string{src, filepath.Join(dir, "skills")} {
		if err := os.MkdirAll(p, 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(src, "a.md"), []byte("content"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("source: "+filepath.Join(dir, "skills")+"\ntargets: {}\nextras:\n  - name: local\n    source: "+src+"\n    targets:\n      - path: "+dst+"\n        mode: copy\n"), 0644); err != nil {
		t.Fatal(err)
	}
	var syncErr error
	output := captureStdout(t, func() { syncErr = cmdSyncExtrasGlobal(false, false, true, false, time.Now(), nil) })
	if syncErr != nil || strings.Contains(output, `"detached"`) {
		t.Fatalf("local sync changed output: %v %s", syncErr, output)
	}
}
