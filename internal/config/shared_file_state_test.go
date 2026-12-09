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
	if runtime.GOOS != "windows" { // File modes are not meaningful on Windows.
		for p, mode := range map[string]os.FileMode{path: 0600, filepath.Dir(path): 0700} {
			if info, err := os.Stat(p); err != nil || info.Mode().Perm() != mode {
				t.Fatalf("%s mode: %v %v", p, info, err)
			}
		}
	}
	if got, want := filepath.Dir(path), filepath.Join(projectStateDir(runtime.GOOS), "shared"); got != want {
		t.Fatalf("state directory: got %s, want %s", got, want)
	}
	for content, want := range map[string]string{"version: 1\nunknown: true\n": "cannot read", "version: 3\nfuture: true\n": "newer version 3"} {
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := readSharedFileState(configPath); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%q: %v", content, err)
		}
	}
}

func TestSharedPlacementFormatVersion(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(home, "config.yaml"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	root := filepath.Join(home, "repo")
	first, second := filepath.Join(root, "one.yaml"), filepath.Join(root, "two.yaml")
	if _, err := rememberSharedNames(ConfigPath(), root, []string{first}); err != nil {
		t.Fatal(err)
	}
	state, err := readSharedFileState(ConfigPath())
	if err != nil || state.Version != 1 {
		t.Fatalf("expected version 1 path history: %+v, %v", state, err)
	}
	cfg := &Config{Source: root}
	if err := cfg.SaveSharedPlacements([]SharedPlacement{{}}); err != nil {
		t.Fatal(err)
	}
	state, err = readSharedFileState(ConfigPath())
	if err != nil || state.Version != 2 || len(state.Extras) != 1 || !slices.Equal(state.Paths, []string{first}) {
		t.Fatalf("expected version 2 with placements and path history: %+v, %v", state, err)
	}
	if _, err := rememberSharedNames(ConfigPath(), root, []string{second}); err != nil {
		t.Fatal(err)
	}
	if err := cfg.SaveSharedPlacements(nil); err != nil {
		t.Fatal(err)
	}
	state, err = readSharedFileState(ConfigPath())
	if err != nil || state.Version != 2 || len(state.Extras) != 0 || !slices.Equal(state.Paths, []string{first, second}) {
		t.Fatalf("expected version 2 retained after subsequent writes: %+v, %v", state, err)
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

func TestSharedFileStateResolvedPaths(t *testing.T) {
	home := t.TempDir()
	alias := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(home, alias); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	configPath := filepath.Join(alias, "config.yaml")
	root := filepath.Join(alias, "repo")
	name := filepath.Join(root, "missing", "team.yaml")
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "outside"))
	state, err := rememberSharedNames(configPath, root, []string{name})
	if err != nil || !slices.Equal(state.Paths, []string{name}) {
		t.Fatalf("name under aliased root was not remembered: %+v %v", state, err)
	}
	t.Setenv("XDG_STATE_HOME", filepath.Join(alias, "repo", "state"))
	if _, err := rememberSharedNames(configPath, root, []string{name}); err == nil {
		t.Fatal("state inside aliased root was accepted")
	}
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "synced", "state"))
	if _, err := rememberSharedNames(configPath, root, []string{name, filepath.Join(alias, "synced", "team.yaml")}); err == nil {
		t.Fatal("state inside aliased shared-file folder was accepted")
	}
}

func TestSharedFileStateChecksUnchangedNamesAfterRootChanges(t *testing.T) {
	home := t.TempDir()
	root := filepath.Join(home, "config")
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
	configPath := filepath.Join(root, "config.yaml")
	name := filepath.Join(root, "skills", "team.yaml")
	if _, err := rememberSharedNames(configPath, filepath.Join(root, "skills"), []string{name}); err != nil {
		t.Fatal(err)
	}
	if _, err := rememberSharedNames(configPath, root, []string{name}); err == nil {
		t.Fatal("unchanged names allowed state inside the new root")
	}
}

func TestSaveSharedPlacementsRefusesPublishedDirectory(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(home, "config.yaml"))
	root, sharedDir := filepath.Join(home, "repo"), filepath.Join(home, "shared")
	cfg := &Config{Source: root, Shared: &SharedFileConfig{Path: filepath.Join(sharedDir, "team.yaml")}}
	cfg.sharedFileStatus.Path = cfg.Shared.Path
	for _, folder := range []string{root, sharedDir} {
		t.Setenv("XDG_STATE_HOME", filepath.Join(folder, "state"))
		path, err := SharedFileStatePath(ConfigPath())
		if err != nil {
			t.Fatal(err)
		}
		resolvedFolder, err := resolvedAbsolutePath(folder)
		if err != nil {
			t.Fatal(err)
		}
		if err := cfg.SaveSharedPlacements([]SharedPlacement{{}}); err == nil || !strings.Contains(err.Error(), "is inside "+resolvedFolder+",") {
			t.Errorf("expected refusal for %s: %v", resolvedFolder, err)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("state written: %v", err)
		}
	}
}
