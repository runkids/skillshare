package config

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestSharedFileState(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	configPath := filepath.Join(home, "config", "config.yaml")
	root := filepath.Join(home, "repo")
	first, second := filepath.Join(root, "one.yaml"), filepath.Join(root, "two.yaml")
	for _, names := range [][]string{{first, filepath.Join(home, "elsewhere", "team.yaml")}, {second}, {first}} {
		if _, err := rememberSharedNames(configPath, root, names); err != nil {
			t.Fatal(err)
		}
	}
	state, err := readSharedFileState(configPath)
	if err != nil || !slices.Equal(state.Paths, []string{first, second}) {
		t.Fatalf("want in-root names oldest first, once each: %+v %v", state, err)
	}
	path, err := SharedFileStatePath(configPath)
	if err != nil {
		t.Fatal(err)
	}
	other, err := SharedFileStatePath(filepath.Join(home, "other", "config.yaml"))
	if err != nil || other == path {
		t.Fatalf("distinct config identities: %s %s %v", path, other, err)
	}
	for p, mode := range map[string]os.FileMode{path: 0600, filepath.Dir(path): 0700} {
		if info, err := os.Stat(p); err != nil || info.Mode().Perm() != mode {
			t.Fatalf("%s mode: %v %v", p, info, err)
		}
	}
	if got, want := filepath.Dir(path), filepath.Join(projectStateDir(runtime.GOOS), "shared"); got != want {
		t.Fatalf("state directory: got %s, want %s", got, want)
	}
	for content, want := range map[string]string{"version: 1\nunknown: true\n": "cannot read", "version: 2\nfuture: true\n": "newer version 2"} {
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := readSharedFileState(configPath); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%q: %v", content, err)
		}
	}
}

// The state directory must not be published: not inside the Git root, nor
// inside the folder of a link target outside it.
func TestSharedFileStateRefusesPublishedDirectory(t *testing.T) {
	home := t.TempDir()
	configPath := filepath.Join(home, "config.yaml")
	root, synced := filepath.Join(home, "repo"), filepath.Join(home, "synced")
	names := []string{filepath.Join(root, "sub", "team.yaml"), filepath.Join(synced, "team.yaml")}
	for _, folder := range []string{root, synced} {
		t.Setenv("XDG_STATE_HOME", filepath.Join(folder, "state"))
		statePath, err := SharedFileStatePath(configPath)
		if err != nil {
			t.Fatal(err)
		}
		_, err = rememberSharedNames(configPath, root, names)
		if err == nil || !strings.Contains(err.Error(), filepath.Dir(statePath)) || !strings.Contains(err.Error(), "is inside "+folder+",") {
			t.Errorf("want refusal naming %s and %s, got: %v", filepath.Dir(statePath), folder, err)
		}
		if _, err := os.Stat(statePath); !os.IsNotExist(err) {
			t.Errorf("state written: %v", err)
		}
	}
}

func TestSharedFileStateWindowsPath(t *testing.T) {
	local := t.TempDir()
	t.Setenv("XDG_STATE_HOME", "")
	t.Setenv("LOCALAPPDATA", local)
	configPath := filepath.Join(t.TempDir(), "config.yaml")
	id, err := projectConfigIdentity(configPath, "windows")
	if err != nil {
		t.Fatal(err)
	}
	got, err := sharedFileStatePath(configPath, "windows")
	want := filepath.Join(local, "skillshare", "state", "shared", id+".yaml")
	if err != nil || got != want {
		t.Fatalf("got %s, want %s: %v", got, want, err)
	}
}
