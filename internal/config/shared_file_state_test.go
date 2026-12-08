package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/install"
	"skillshare/internal/testutil"
)

func TestSharedOutgoingRejectsStateInsideSymlinkTargetFolder(t *testing.T) {
	home := t.TempDir()
	root := filepath.Join(home, "repo")
	sharedDir := filepath.Join(home, "synced")
	stateHome := filepath.Join(sharedDir, "state")
	t.Setenv("XDG_STATE_HOME", stateHome)
	for _, dir := range []string{root, sharedDir} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	target := filepath.Join(sharedDir, "team.yaml")
	if err := os.WriteFile(target, []byte("version: 1\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(root, "team.yaml")); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, root, "init")
	testutil.ConfigureGitUser(t, root)
	testutil.RunGit(t, root, "add", "team.yaml")
	testutil.RunGit(t, root, "commit", "-m", "shared link")
	configPath := filepath.Join(root, "config.yaml")
	cfg, err := decodeConfig(configPath, []byte("source: "+root+"\ntargets: {}\nshared: {path: team.yaml}\n"), false)
	if err != nil {
		t.Fatal(err)
	}
	statePath, err := SharedFileStatePath(configPath)
	if err != nil {
		t.Fatal(err)
	}
	err = cfg.CheckSharedOutgoing(configPath, install.ParseOptions{})
	if err == nil || !strings.Contains(err.Error(), filepath.Dir(statePath)) || !strings.Contains(err.Error(), sharedDir) {
		t.Errorf("expected refusal naming state directory and shared folder, got: %v", err)
	}
	if _, err := os.Stat(statePath); !os.IsNotExist(err) {
		t.Errorf("state file must not be written, stat error: %v", err)
	}
}

func TestSharedFileStateRecordsNames(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	configPath := filepath.Join(home, "config", "config.yaml")
	root := filepath.Join(home, "repo")
	first := filepath.Join(root, "one.yaml")
	second := filepath.Join(root, "two.yaml")
	if err := testRememberSharedPath(configPath, root, first); err != nil {
		t.Fatal(err)
	}
	if err := testRememberSharedPath(configPath, root, second); err != nil {
		t.Fatal(err)
	}
	state, err := readSharedFileState(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(state.Paths) != 2 || state.Paths[0] != first {
		t.Fatalf("state: %+v", state)
	}
	path, err := SharedFileStatePath(configPath)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("mode: %v %v", info, err)
	}
	t.Setenv("XDG_STATE_HOME", root)
	err = testRememberSharedPath(configPath, root, first)
	if err == nil || !strings.Contains(err.Error(), root) || !strings.Contains(err.Error(), filepath.Join(root, "skillshare", "shared")) {
		t.Fatalf("unsafe state: %v", err)
	}
}

func TestSharedFileStateIsolationAndValidation(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	configA := filepath.Join(home, "a", "config.yaml")
	configB := filepath.Join(home, "b", "config.yaml")
	a, err := SharedFileStatePath(configA)
	if err != nil {
		t.Fatal(err)
	}
	b, err := SharedFileStatePath(configB)
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatal("config identities share state")
	}
	root := filepath.Join(home, "repo")
	shared := filepath.Join(home, "shared", "team.yaml")
	if err := os.MkdirAll(filepath.Dir(a), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(a, []byte("version: 1\nunknown: true\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := readSharedFileState(configA); err == nil {
		t.Fatal("unknown state accepted")
	}
	if err := testRememberSharedPath(configB, root, shared); err != nil {
		t.Fatal(err)
	}
	state, err := readSharedFileState(configB)
	if err != nil || len(state.Paths) != 0 {
		t.Fatalf("outside pointer recorded: %+v %v", state, err)
	}
	t.Setenv("XDG_STATE_HOME", "")
	t.Setenv("LOCALAPPDATA", filepath.Join(home, "local"))
	got, err := sharedFileStatePath(configA, "windows")
	if err != nil {
		t.Fatal(err)
	}
	id, err := projectConfigIdentity(configA, "windows")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, "local", "skillshare", "state", "shared", id+".yaml"); got != want {
		t.Fatalf("windows state: got %s, want %s", got, want)
	}
}

func TestSharedFileStateNewerVersionAndPrivateDirectory(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	cfg := filepath.Join(home, "config.yaml")
	root := filepath.Join(home, "repo")
	shared := filepath.Join(root, "team.yaml")
	if err := testRememberSharedPath(cfg, root, shared); err != nil {
		t.Fatal(err)
	}
	path, err := SharedFileStatePath(cfg)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Dir(path))
	if err != nil || info.Mode().Perm() != 0700 {
		t.Fatalf("directory mode: %v %v", info, err)
	}
	if err := os.WriteFile(path, []byte("version: 2\nfuture: true\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := readSharedFileState(cfg); err == nil || !strings.Contains(err.Error(), "newer version 2") {
		t.Fatalf("newer version: %v", err)
	}
}
