package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	gitops "skillshare/internal/git"
	"skillshare/internal/install"
	"skillshare/internal/testutil"
)

func TestSharedWorktree(t *testing.T) {
	secret := strings.Repeat("aB7", 8)
	token := "gh" + "p_" + strings.Repeat("a", 36)
	assignment := strings.Join([]string{"pass", "word"}, "") + ": "
	for _, tc := range []struct {
		name, content, value, cause string
		place                       string // "" inside the root, "missing", "outside" or "alias" (root through a symlink)
	}{
		{"missing", "", "", "", "missing"},
		{"version", "version: 2\n", "", "version", ""},
		{"unknown", "version: 1\nunknown: true\n", "", "unknown", ""},
		{"comment", "version: 1\n# " + token + "\n", token, "line 2", ""},
		{"plain", "version: 1\n" + assignment + secret + "\n", secret, "line 2", ""},
		{"single", "version: 1\n" + assignment + "'" + secret + "'\n", secret, "line 2", ""},
		{"double", "version: 1\n" + assignment + `"` + secret + `"` + "\n", secret, "line 2", ""},
		{"alias", "version: 2\n", "", "version", "alias"},
		{"outside", "version: 2\n", "", "", "outside"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
			shared := filepath.Join(dir, "team.yaml")
			pointer := shared
			switch tc.place {
			case "outside":
				shared = filepath.Join(t.TempDir(), "team.yaml")
				pointer = shared
			case "alias":
				alias := filepath.Join(t.TempDir(), "alias")
				if err := os.Symlink(dir, alias); err != nil {
					t.Skip(err)
				}
				pointer = filepath.Join(alias, "team.yaml")
			}
			if tc.place != "missing" {
				if err := os.WriteFile(shared, []byte(tc.content), 0644); err != nil {
					t.Fatal(err)
				}
			}
			cfg, err := decodeConfig(filepath.Join(dir, "config.yaml"), []byte("source: "+dir+"\ntargets: {}\nshared: {path: "+pointer+"}\n"), false)
			if err != nil {
				t.Fatal(err)
			}
			err = cfg.CheckSharedWorktree()
			if tc.place == "outside" {
				if err != nil {
					t.Fatalf("outside file rejected: %v", err)
				}
				return
			}
			if err == nil || (tc.cause != "" && !strings.Contains(err.Error(), tc.cause)) || (tc.value != "" && strings.Contains(err.Error(), tc.value)) {
				t.Fatalf("unsafe result: %v", err)
			}
		})
	}
}

// sharedRepo is a Git repository holding config.yaml (never committed) and a
// shared file named by pointer, relative to the repository or absolute.
type sharedRepo struct {
	t                   *testing.T
	dir, alias, pointer string
}

func (r *sharedRepo) configBytes() []byte {
	return []byte("source: " + r.dir + "\ntargets: {}\nshared: {path: " + r.pointer + "}\n")
}

// commit writes name/content pairs and commits them; "->x" makes a link to x.
func (r *sharedRepo) commit(pairs ...string) {
	r.t.Helper()
	names := []string{"add", "--"}
	for i := 0; i < len(pairs); i += 2 {
		path := filepath.Join(r.dir, pairs[i])
		_ = os.Remove(path)
		var err error
		if target, ok := strings.CutPrefix(pairs[i+1], "->"); ok {
			err = os.Symlink(target, path)
		} else {
			err = os.WriteFile(path, []byte(pairs[i+1]), 0644)
		}
		if err != nil {
			r.t.Fatal(err)
		}
		names = append(names, pairs[i])
	}
	testutil.RunGit(r.t, r.dir, names...)
	testutil.RunGit(r.t, r.dir, "commit", "-m", "fixture")
}

// load reads config.yaml as a normal command does, which records the names.
func (r *sharedRepo) load() {
	r.t.Helper()
	path := filepath.Join(r.dir, "config.yaml")
	if err := os.WriteFile(path, r.configBytes(), 0644); err != nil {
		r.t.Fatal(err)
	}
	if _, err := loadConfig(path, true); err != nil {
		r.t.Fatal(err)
	}
}

func TestSharedOutgoing(t *testing.T) {
	token := "gh" + "p_" + strings.Repeat("a", 36)
	secret, clean := "version: 1\n# "+token+"\n", "version: 1\n"
	for _, tc := range []struct {
		name  string
		steps func(r *sharedRepo)
		want  string // the file a refusal names; "" means the push may proceed
	}{
		{"secret then clean, first push", func(r *sharedRepo) {
			r.commit("team.yaml", secret)
			r.commit("team.yaml", clean)
		}, "team.yaml"},
		{"root reached through a symlink", func(r *sharedRepo) {
			r.pointer = filepath.Join(r.alias, "team.yaml")
			r.commit("team.yaml", secret)
			r.commit("team.yaml", clean)
		}, "team.yaml"},
		{"pointer moved outside the root", func(r *sharedRepo) {
			r.pointer = "old.yaml"
			r.load()
			r.commit("old.yaml", secret)
			r.commit("old.yaml", clean)
			r.pointer = filepath.Join(r.t.TempDir(), "outside.yaml")
			if err := os.WriteFile(r.pointer, []byte(clean), 0644); err != nil {
				r.t.Fatal(err)
			}
		}, "old.yaml"},
		{"earlier name reused for ordinary YAML of any size", func(r *sharedRepo) {
			r.pointer = "old.yaml"
			r.load()
			r.commit("old.yaml", "ordinary: yaml\n# "+strings.Repeat("x", (1<<20)+1)+"\n", "current.yaml", clean)
			r.pointer = "current.yaml"
		}, ""},
		{"invalid extra name under the current name", func(r *sharedRepo) {
			r.commit("team.yaml", "version: 1\nextras: [{name: \"\"}]\n")
			r.commit("team.yaml", clean)
		}, "team.yaml"},
		{"unknown key under the current name", func(r *sharedRepo) {
			r.commit("team.yaml", "version: 1\nunknown: sentinelvalue\n")
			r.commit("team.yaml", clean)
		}, "team.yaml"},
		{"bad structure under config.shared.yaml", func(r *sharedRepo) {
			r.commit("config.shared.yaml", "version: 2\n", "team.yaml", clean)
			r.commit("config.shared.yaml", clean)
		}, "config.shared.yaml"},
		{"current name replaced by a symlink", func(r *sharedRepo) {
			r.commit("team.yaml", secret)
			r.commit("target.yaml", clean, "team.yaml", "->target.yaml")
		}, "team.yaml"},
		{"bad version under the link target", func(r *sharedRepo) {
			r.commit("target.yaml", "version: 2\n")
			r.commit("target.yaml", clean, "team.yaml", "->target.yaml")
		}, "target.yaml"},
		{"clean symlinked pointer", func(r *sharedRepo) {
			r.commit("target.yaml", clean, "team.yaml", "->target.yaml")
		}, ""},
		{"link retargeted after a load", func(r *sharedRepo) {
			r.commit("old.yaml", secret, "team.yaml", "->old.yaml")
			r.load()
			r.commit("old.yaml", clean, "new.yaml", clean, "team.yaml", "->new.yaml")
		}, "old.yaml"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &sharedRepo{t: t, dir: t.TempDir(), alias: filepath.Join(t.TempDir(), "alias"), pointer: "team.yaml"}
			t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
			if err := os.Symlink(r.dir, r.alias); err != nil {
				t.Skip(err)
			}
			testutil.RunGit(t, r.dir, "init")
			testutil.ConfigureGitUser(t, r.dir)
			tc.steps(r)
			configPath := filepath.Join(r.dir, "config.yaml")
			cfg, err := decodeConfig(configPath, r.configBytes(), false)
			if err != nil {
				t.Fatal(err)
			}
			err = cfg.CheckSharedOutgoing(configPath, install.ParseOptions{})
			if tc.want == "" {
				if err != nil {
					t.Fatalf("refused: %v", err)
				}
				return
			}
			var history *gitops.UnpushedSharedHistoryError
			if !errors.As(err, &history) || !strings.Contains(err.Error(), " "+tc.want+": ") {
				t.Fatalf("want a refusal naming %s, got: %v", tc.want, err)
			}
			if strings.Contains(err.Error(), token) || strings.Contains(err.Error(), "sentinelvalue") {
				t.Fatalf("refusal disclosed a value: %v", err)
			}
		})
	}
}
