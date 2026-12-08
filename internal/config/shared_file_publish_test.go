package config

import (
	"errors"
	"os"
	"path/filepath"
	gitops "skillshare/internal/git"
	"skillshare/internal/install"
	"skillshare/internal/testutil"
	"strings"
	"testing"
)

func TestSharedWorktree(t *testing.T) {
	secret := strings.Repeat("aB7", 8)
	token := "gh" + "p_" + strings.Repeat("a", 36)
	assignment := strings.Join([]string{"pass", "word"}, "") + ": "
	for _, tc := range []struct {
		name, content, value, cause string
		missing, outside            bool
	}{
		{"missing", "", "", "", true, false},
		{"version", "version: 2\n", "", "version", false, false},
		{"unknown", "version: 1\nunknown: true\n", "", "unknown", false, false},
		{"comment", "version: 1\n# " + token + "\n", token, "line 2", false, false},
		{"plain", "version: 1\n" + assignment + secret + "\n", secret, "line 2", false, false},
		{"single", "version: 1\n" + assignment + "'" + secret + "'\n", secret, "line 2", false, false},
		{"double", "version: 1\n" + assignment + `"` + secret + `"` + "\n", secret, "line 2", false, false},
		{"outside", "version: 2\n", "", "", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
			shared := filepath.Join(dir, "team.yaml")
			if tc.outside {
				shared = filepath.Join(t.TempDir(), "team.yaml")
			}
			if !tc.missing {
				if err := os.WriteFile(shared, []byte(tc.content), 0644); err != nil {
					t.Fatal(err)
				}
			}
			cfg, err := decodeConfig(filepath.Join(dir, "config.yaml"), []byte("source: "+dir+"\ntargets: {}\nshared: {path: "+shared+"}\n"), false)
			if err != nil {
				t.Fatal(err)
			}
			err = cfg.CheckSharedWorktree()
			if tc.outside {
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

func TestSharedWorktreeAliases(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	alias := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(dir, alias); err != nil {
		t.Skip(err)
	}
	configPath := filepath.Join(alias, "config.yaml")
	cfg, err := decodeConfig(configPath, []byte("source: "+dir+"\ntargets: {}\nshared: {path: team.yaml}\n"), false)
	if err != nil {
		t.Fatal(err)
	}
	bad := []byte("version: 2\n")
	if err := os.WriteFile(filepath.Join(dir, "team.yaml"), bad, 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err = decodeConfig(configPath, []byte("source: "+dir+"\ntargets: {}\nshared: {path: team.yaml}\n"), false)
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.CheckSharedWorktree(); err == nil {
		t.Error("alias bypassed check")
	}
}

func TestSharedWorktreeAllowsFormerNameReusedForOrdinaryYAML(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	configPath := filepath.Join(dir, "config.yaml")
	old := filepath.Join(dir, "old.yaml")
	if err := testRememberSharedPath(configPath, dir, old); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(old, []byte("ordinary: yaml\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "current.yaml"), []byte("version: 1\n"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := decodeConfig(configPath, []byte("source: "+dir+"\ntargets: {}\nshared: {path: current.yaml}\n"), false)
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.CheckSharedWorktree(); err != nil {
		t.Fatalf("former name rejected: %v", err)
	}
}

func TestSharedOutgoingThroughRootAlias(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	alias := filepath.Join(t.TempDir(), "repo")
	if err := os.Symlink(dir, alias); err != nil {
		t.Skip(err)
	}
	testutil.RunGit(t, dir, "init")
	testutil.RunGit(t, dir, "config", "user.email", "fixture@example.test")
	testutil.RunGit(t, dir, "config", "user.name", "Fixture")
	for _, content := range []string{"# " + "gh" + "p_" + strings.Repeat("a", 36) + "\n", "version: 1\n"} {
		if err := os.WriteFile(filepath.Join(dir, "team.yaml"), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
		testutil.RunGit(t, dir, "add", "team.yaml")
		testutil.RunGit(t, dir, "commit", "-m", "fixture")
	}
	configPath := filepath.Join(alias, "config.yaml")
	cfg, err := decodeConfig(configPath, []byte("source: "+dir+"\ntargets: {}\nshared: {path: team.yaml}\n"), false)
	if err != nil {
		t.Fatal(err)
	}
	var history *gitops.UnpushedSharedHistoryError
	if err := cfg.CheckSharedOutgoing(configPath, install.ParseOptions{}); !errors.As(err, &history) {
		t.Fatalf("alias bypassed history: %v", err)
	}
}

func TestSharedOutgoingChecksPrivacyOnly(t *testing.T) {
	for _, tc := range []struct {
		name          string
		secret, large bool
	}{{"ordinary", false, false}, {"secret", true, false}, {"large", false, true}} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
			testutil.RunGit(t, dir, "init")
			testutil.RunGit(t, dir, "config", "user.email", "fixture@example.test")
			testutil.RunGit(t, dir, "config", "user.name", "Fixture")
			old := filepath.Join(dir, "old.yaml")
			cfgPath := filepath.Join(dir, "config.yaml")
			if err := testRememberSharedPath(cfgPath, dir, old); err != nil {
				t.Fatal(err)
			}
			value := "ordinary: yaml\n"
			token := "gh" + "p_" + strings.Repeat("a", 36)
			if tc.secret {
				value += "# " + token + "\n"
			}
			if tc.large {
				value += "# " + strings.Repeat("x", (1<<20)+1) + "\n"
			}
			if err := os.WriteFile(old, []byte(value), 0644); err != nil {
				t.Fatal(err)
			}
			testutil.RunGit(t, dir, "add", "old.yaml")
			testutil.RunGit(t, dir, "commit", "-m", "old")
			if err := os.WriteFile(filepath.Join(dir, "current.yaml"), []byte("version: 1\n"), 0644); err != nil {
				t.Fatal(err)
			}
			cfg, err := decodeConfig(cfgPath, []byte("source: "+dir+"\ntargets: {}\nshared: {path: current.yaml}\n"), false)
			if err != nil {
				t.Fatal(err)
			}
			err = cfg.CheckSharedOutgoing(cfgPath, install.ParseOptions{})
			if (err != nil) != tc.secret {
				t.Fatalf("secret=%v: %v", tc.secret, err)
			}
			if err != nil && strings.Contains(err.Error(), token) {
				t.Fatal("history disclosed a secret")
			}
		})
	}
}

func TestSharedWorktreeUsesLoadedResult(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "team.yaml")
	configPath := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte("version: 2\n"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := decodeConfig(configPath, []byte("source: "+dir+"\ntargets: {}\nshared: {path: team.yaml}\n"), false)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("version: 1\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := cfg.CheckSharedWorktree(); err == nil || !strings.Contains(err.Error(), "version") {
		t.Fatalf("loaded error lost: %v", err)
	}
}

func TestSharedOutgoingValidatesCurrentHistory(t *testing.T) {
	for _, name := range []string{"team.yaml", "config.shared.yaml"} {
		for _, tc := range []struct{ name, content string }{
			{"entry", "version: 1\nextras: [{name: \"\"}]\n"}, {"version", "version: 2\n"}, {"unknown", "version: 1\nunknown: sentinelvalue\n"}, {"parse", "version: [sentinelvalue\n"},
		} {
			t.Run(name+"/"+tc.name, func(t *testing.T) {
				dir := t.TempDir()
				t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
				testutil.RunGit(t, dir, "init")
				testutil.ConfigureGitUser(t, dir)
				path := filepath.Join(dir, name)
				for _, content := range []string{tc.content, "version: 1\n"} {
					if err := os.WriteFile(path, []byte(content), 0644); err != nil {
						t.Fatal(err)
					}
					testutil.RunGit(t, dir, "add", name)
					testutil.RunGit(t, dir, "commit", "-m", "fixture")
				}
				cfgPath := filepath.Join(dir, "config.yaml")
				if name == "config.shared.yaml" {
					if err := os.WriteFile(filepath.Join(dir, "team.yaml"), []byte("version: 1\n"), 0644); err != nil {
						t.Fatal(err)
					}
				}
				cfg, err := decodeConfig(cfgPath, []byte("source: "+dir+"\ntargets: {}\nshared: {path: team.yaml}\n"), false)
				if err != nil {
					t.Fatal(err)
				}
				var history *gitops.UnpushedSharedHistoryError
				if err := cfg.CheckSharedOutgoing(cfgPath, install.ParseOptions{}); !errors.As(err, &history) || strings.Contains(err.Error(), "sentinelvalue") {
					t.Fatalf("history: %v", err)
				}
			})
		}
	}
}

func TestSharedOutgoingSymlinkNames(t *testing.T) {
	token := "gh" + "p_" + strings.Repeat("a", 36)
	for _, tc := range []struct{ name, content string }{
		{"secret", "version: 1\n# " + token + "\n"},
		{"invalid", "version: 2\n"},
	} {
		for _, name := range []string{"team.yaml", "target.yaml"} {
			t.Run(tc.name+"/"+name, func(t *testing.T) {
				dir := t.TempDir()
				t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
				testutil.RunGit(t, dir, "init")
				testutil.ConfigureGitUser(t, dir)
				path := filepath.Join(dir, name)
				if err := os.WriteFile(path, []byte(tc.content), 0644); err != nil {
					t.Fatal(err)
				}
				testutil.RunGit(t, dir, "add", name)
				testutil.RunGit(t, dir, "commit", "-m", "unsafe")
				if name == "team.yaml" {
					if err := os.Remove(path); err != nil {
						t.Fatal(err)
					}
				}
				if err := os.WriteFile(filepath.Join(dir, "target.yaml"), []byte("version: 1\n"), 0644); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink("target.yaml", filepath.Join(dir, "team.yaml")); err != nil {
					t.Fatal(err)
				}
				testutil.RunGit(t, dir, "add", "team.yaml", "target.yaml")
				testutil.RunGit(t, dir, "commit", "-m", "clean")
				cfgPath := filepath.Join(dir, "config.yaml")
				cfg, err := decodeConfig(cfgPath, []byte("source: "+dir+"\ntargets: {}\nshared: {path: team.yaml}\n"), false)
				if err != nil {
					t.Fatal(err)
				}
				var history *gitops.UnpushedSharedHistoryError
				if err := cfg.CheckSharedOutgoing(cfgPath, install.ParseOptions{}); !errors.As(err, &history) || !strings.Contains(err.Error(), name) || strings.Contains(err.Error(), token) {
					t.Fatalf("history accepted or disclosed a secret: %v", err)
				}
			})
		}
	}
}

func TestSharedOutgoingSameBlobAtFormerAndCurrentNames(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	testutil.RunGit(t, dir, "init")
	testutil.ConfigureGitUser(t, dir)
	cfgPath := filepath.Join(dir, "config.yaml")
	if err := testRememberSharedPath(cfgPath, dir, filepath.Join(dir, "old.yaml")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"old.yaml", "team.yaml"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("ordinary: yaml\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	testutil.RunGit(t, dir, "add", "old.yaml", "team.yaml")
	testutil.RunGit(t, dir, "commit", "-m", "invalid")
	if err := os.WriteFile(filepath.Join(dir, "team.yaml"), []byte("version: 1\n"), 0644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, dir, "add", "team.yaml")
	testutil.RunGit(t, dir, "commit", "-m", "clean")
	cfg, err := decodeConfig(cfgPath, []byte("source: "+dir+"\ntargets: {}\nshared: {path: team.yaml}\n"), false)
	if err != nil {
		t.Fatal(err)
	}
	var history *gitops.UnpushedSharedHistoryError
	if err := cfg.CheckSharedOutgoing(cfgPath, install.ParseOptions{}); !errors.As(err, &history) || !strings.Contains(err.Error(), "team.yaml") || strings.Contains(err.Error(), "old.yaml") {
		t.Fatalf("history: %v", err)
	}
}

func TestSharedOutgoingAllowsCleanCurrentSymlink(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	testutil.RunGit(t, dir, "init")
	testutil.ConfigureGitUser(t, dir)
	if err := os.WriteFile(filepath.Join(dir, "target.yaml"), []byte("version: 1\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("target.yaml", filepath.Join(dir, "team.yaml")); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, dir, "add", "team.yaml", "target.yaml")
	testutil.RunGit(t, dir, "commit", "-m", "clean")
	cfgPath := filepath.Join(dir, "config.yaml")
	cfg, err := decodeConfig(cfgPath, []byte("source: "+dir+"\ntargets: {}\nshared: {path: team.yaml}\n"), false)
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.CheckSharedOutgoing(cfgPath, install.ParseOptions{}); err != nil {
		t.Fatalf("clean symlink rejected: %v", err)
	}
}

func testRememberSharedPath(configPath, root, path string) error {
	_, err := rememberSharedNames(configPath, root, []string{path})
	return err
}

func TestSharedOutgoingRemembersRetargetedLink(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	testutil.RunGit(t, dir, "init")
	testutil.ConfigureGitUser(t, dir)
	secret := "gh" + "p_" + strings.Repeat("a", 36)
	for name, data := range map[string]string{"old.yaml": "version: 1\n# " + secret + "\n", "new.yaml": "version: 1\n", "config.yaml": "source: " + dir + "\ntargets: {}\nshared: {path: team.yaml}\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(dir, "team.yaml")
	if err := os.Symlink("old.yaml", link); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, dir, "add", ".")
	testutil.RunGit(t, dir, "commit", "-m", "old")
	cfgPath := filepath.Join(dir, "config.yaml")
	if _, err := loadConfig(cfgPath, true); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("new.yaml", link); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "old.yaml"), []byte("version: 1\n"), 0644); err != nil {
		t.Fatal(err)
	}
	testutil.RunGit(t, dir, "add", ".")
	testutil.RunGit(t, dir, "commit", "-m", "clean")
	cfg, err := loadConfig(cfgPath, true)
	if err != nil {
		t.Fatal(err)
	}
	var history *gitops.UnpushedSharedHistoryError
	if err := cfg.CheckSharedOutgoing(cfgPath, install.ParseOptions{}); !errors.As(err, &history) || !strings.Contains(err.Error(), "old.yaml") || strings.Contains(err.Error(), secret) {
		t.Fatalf("old target accepted: %v", err)
	}
}
