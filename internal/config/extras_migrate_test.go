package config

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"gopkg.in/yaml.v3"
)

// migrateExtras runs the migration with the skills source in configDir.
func migrateExtras(configDir string, extras []ExtraConfig) []string {
	_, warnings := MigrateExtrasDir(&Config{Source: filepath.Join(configDir, "skills"), Extras: extras}, false)
	return warnings
}

func TestMigrateExtras_MovesOldToNew(t *testing.T) {
	tmp := t.TempDir()

	// Create old path: configDir/rules/ with a file inside
	oldDir := filepath.Join(tmp, "rules")
	if err := os.MkdirAll(oldDir, 0755); err != nil {
		t.Fatalf("create old dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(oldDir, "my-rule.md"), []byte("# rule"), 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	extras := []ExtraConfig{
		{Name: "rules", Targets: []ExtraTargetConfig{{Path: "/some/target"}}},
	}

	warnings := migrateExtras(tmp, extras)

	// No warnings on clean migration
	if len(warnings) != 0 {
		t.Errorf("expected no warnings, got: %v", warnings)
	}

	// New path should exist with the file
	newDir := filepath.Join(tmp, "extras", "rules")
	data, err := os.ReadFile(filepath.Join(newDir, "my-rule.md"))
	if err != nil {
		t.Fatalf("file not in new location: %v", err)
	}
	if string(data) != "# rule" {
		t.Errorf("file content mismatch: got %q", string(data))
	}

	// Old path should be gone
	if _, err := os.Stat(oldDir); !os.IsNotExist(err) {
		t.Error("old dir should be removed after migration")
	}
}

func TestMigrateExtras_BothExist_Warns(t *testing.T) {
	tmp := t.TempDir()

	// Create both old and new directories
	oldDir := filepath.Join(tmp, "rules")
	newDir := filepath.Join(tmp, "extras", "rules")

	if err := os.MkdirAll(oldDir, 0755); err != nil {
		t.Fatalf("create old dir: %v", err)
	}
	if err := os.MkdirAll(newDir, 0755); err != nil {
		t.Fatalf("create new dir: %v", err)
	}
	os.WriteFile(filepath.Join(oldDir, "old.md"), []byte("old"), 0644)
	os.WriteFile(filepath.Join(newDir, "new.md"), []byte("new"), 0644)

	extras := []ExtraConfig{
		{Name: "rules", Targets: []ExtraTargetConfig{{Path: "/some/target"}}},
	}

	warnings := migrateExtras(tmp, extras)

	if len(warnings) != 1 {
		t.Fatalf("expected 1 warning, got %d: %v", len(warnings), warnings)
	}
}

func TestMigrateExtras_NothingToMigrate(t *testing.T) {
	tmp := t.TempDir()

	extras := []ExtraConfig{
		{Name: "rules", Targets: []ExtraTargetConfig{{Path: "/some/target"}}},
	}

	warnings := migrateExtras(tmp, extras)

	if len(warnings) != 0 {
		t.Errorf("expected no warnings, got: %v", warnings)
	}
}

func TestMigrateExtras_AlreadyMigrated(t *testing.T) {
	tmp := t.TempDir()

	// Only new directory exists
	newDir := filepath.Join(tmp, "extras", "rules")
	if err := os.MkdirAll(newDir, 0755); err != nil {
		t.Fatalf("create new dir: %v", err)
	}
	os.WriteFile(filepath.Join(newDir, "rule.md"), []byte("# rule"), 0644)

	extras := []ExtraConfig{
		{Name: "rules", Targets: []ExtraTargetConfig{{Path: "/some/target"}}},
	}

	warnings := migrateExtras(tmp, extras)

	if len(warnings) != 0 {
		t.Errorf("expected no warnings, got: %v", warnings)
	}
}

func TestMigrateExtras_OnlyConfiguredNames(t *testing.T) {
	tmp := t.TempDir()

	// Create an old dir for "commands" which is NOT in extras config
	unconfiguredOld := filepath.Join(tmp, "commands")
	if err := os.MkdirAll(unconfiguredOld, 0755); err != nil {
		t.Fatalf("create unconfigured old dir: %v", err)
	}
	os.WriteFile(filepath.Join(unconfiguredOld, "cmd.md"), []byte("cmd"), 0644)

	// Only "rules" is in extras config
	extras := []ExtraConfig{
		{Name: "rules", Targets: []ExtraTargetConfig{{Path: "/some/target"}}},
	}

	warnings := migrateExtras(tmp, extras)

	if len(warnings) != 0 {
		t.Errorf("expected no warnings, got: %v", warnings)
	}

	// "commands" dir should NOT have been moved
	if _, err := os.Stat(unconfiguredOld); os.IsNotExist(err) {
		t.Error("unconfigured dir should not be moved")
	}

	// extras/commands should NOT exist
	unexpectedNew := filepath.Join(tmp, "extras", "commands")
	if _, err := os.Stat(unexpectedNew); !os.IsNotExist(err) {
		t.Error("extras/commands should not have been created")
	}
}

// legacyExtra makes a config folder with a legacy rules/ folder and an extra for it.
func legacyExtra(t *testing.T) (*Config, string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(dir, "config.yaml"))
	if err := os.MkdirAll(filepath.Join(dir, "rules"), 0755); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(dir, "rules", "r.md"), "r")
	return &Config{Source: filepath.Join(dir, "skills"), Extras: []ExtraConfig{{Name: "rules"}}}, dir
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func testSymlink(t *testing.T, dest, link string) {
	t.Helper()
	if err := os.Symlink(dest, link); err != nil {
		t.Skipf("no symlinks here: %v", err)
	}
}

// An extra that reads from elsewhere has no legacy folder: a folder with its
// name is something else.
func TestMigrateExtras_LeavesExtrasFromElsewhere(t *testing.T) {
	for name, setup := range map[string]func(cfg *Config, dir string){
		"source names the folder": func(cfg *Config, dir string) { cfg.Extras[0].Source = filepath.Join(dir, "rules") },
		"source elsewhere":        func(cfg *Config, dir string) { cfg.Extras[0].Source = filepath.Join(dir, "other") },
		"extras source":           func(cfg *Config, dir string) { cfg.Sources.Extras = dir },
	} {
		t.Run(name, func(t *testing.T) {
			cfg, dir := legacyExtra(t)
			setup(cfg, dir)
			moves, warnings := MigrateExtrasDir(cfg, false)
			if len(moves)+len(warnings) > 0 || !dirExists(filepath.Join(dir, "rules")) {
				t.Errorf("moves %v, warnings %q", moves, warnings)
			}
		})
	}
}

func TestMigrateExtras_LeavesFoldersInUse(t *testing.T) {
	notes := func(source string) ExtraConfig {
		return ExtraConfig{Name: "notes", Source: source, Targets: []ExtraTargetConfig{{Path: "docs"}}}
	}
	for name, setup := range map[string]func(t *testing.T, cfg *Config, dir string){
		"source of another extra": func(t *testing.T, cfg *Config, dir string) {
			cfg.Extras = append(cfg.Extras, notes(filepath.Join(dir, "rules", "notes")))
		},
		"source through a link": func(t *testing.T, cfg *Config, dir string) {
			link := filepath.Join(t.TempDir(), "link")
			if err := os.Mkdir(filepath.Join(dir, "rules", "sub"), 0755); err != nil {
				t.Fatal(err)
			}
			testSymlink(t, filepath.Join(dir, "rules", "sub"), link)
			cfg.Extras = append(cfg.Extras, notes(link))
		},
		"source in another case": func(t *testing.T, cfg *Config, dir string) {
			if !dirExists(filepath.Join(dir, "RULES")) {
				t.Skip("names differ by case here")
			}
			cfg.Extras = append(cfg.Extras, notes(filepath.Join(dir, "RULES")))
		},
		"extra of a project whose folder is missing": func(t *testing.T, cfg *Config, dir string) {
			cfg.Projects = map[string]ManagedProject{filepath.Join(dir, "gone"): {Extras: []ExtraConfig{notes(filepath.Join(dir, "rules"))}}}
		},
		"code file of a hook": func(t *testing.T, cfg *Config, dir string) {
			if err := yaml.Unmarshal([]byte("x: &f rules/lint.ts\nlint: {pi: {codeFile: *f}}"), &cfg.Hooks); err != nil {
				t.Fatal(err)
			}
		},
		"command in the config": func(t *testing.T, cfg *Config, dir string) {
			writeTestFile(t, ConfigPath(), "hooks:\n  lint:\n    command: 'node \""+filepath.ToSlash(dir)+"/rules/lint.js\" --fix'\n")
		},
		"command from the home folder": func(t *testing.T, cfg *Config, dir string) {
			t.Setenv("HOME", dir)
			t.Setenv("USERPROFILE", dir)
			writeTestFile(t, ConfigPath(), "mcp:\n  servers:\n    a:\n      args: [$HOME/rules/a.js]\n")
		},
		"command from ~": func(t *testing.T, cfg *Config, dir string) {
			t.Setenv("HOME", dir)
			t.Setenv("USERPROFILE", dir)
			writeTestFile(t, ConfigPath(), "mcp:\n  servers:\n    a:\n      args: [~/Rules/a.js]\n")
		},
		"command through the real folder": func(t *testing.T, cfg *Config, dir string) {
			link := filepath.Join(t.TempDir(), "link")
			testSymlink(t, dir, link)
			cfg.Source = filepath.Join(link, "skills")
			writeTestFile(t, ConfigPath(), "a: '"+filepath.ToSlash(dir)+"/rules/a.js'\n")
		},
		"MCP source": func(t *testing.T, cfg *Config, dir string) { cfg.Sources.MCP = filepath.Join(dir, "rules", "mcp.yaml") },
		"command in the MCP source": func(t *testing.T, cfg *Config, dir string) {
			cfg.Sources.MCP = filepath.Join(dir, "mcp.yaml")
			writeTestFile(t, cfg.Sources.MCP, "servers:\n  a:\n    command: '"+filepath.ToSlash(dir)+"/rules/a'\n")
		},
		"command with a variable": func(t *testing.T, cfg *Config, dir string) {
			writeTestFile(t, ConfigPath(), "hooks:\n  lint:\n    command: '\"${CONFIG}/"+filepath.Base(dir)+"\"//rules/lint.js'\n")
		},
		"an MCP source that cannot be read": func(t *testing.T, cfg *Config, dir string) {
			cfg.Sources.MCP = filepath.Join(dir, "mcp.yaml")
			if err := os.Mkdir(cfg.Sources.MCP, 0755); err != nil {
				t.Fatal(err)
			}
		},
		"a config that cannot be read": func(t *testing.T, cfg *Config, dir string) { writeTestFile(t, ConfigPath(), "a: [") },
	} {
		t.Run(name, func(t *testing.T) {
			cfg, dir := legacyExtra(t)
			setup(t, cfg, dir)
			moves, warnings := MigrateExtrasDir(cfg, false)
			if len(moves) != 1 || !moves[0].Kept || len(warnings) != 1 || !strings.Contains(warnings[0], "other settings may use it") || !dirExists(filepath.Join(dir, "rules")) {
				t.Errorf("moves %v, warnings %q", moves, warnings)
			}
		})
	}
}

// The skills and agents sources are no extras, so they are not read as one either.
func TestMigrateExtras_LeavesSkillsAndAgents(t *testing.T) {
	for name, setup := range map[string]func(cfg *Config, dir string){
		"agents": func(cfg *Config, dir string) { cfg.Sources.Agents = filepath.Join(dir, "rules") },
		"skills": func(cfg *Config, dir string) { cfg.Source = filepath.Join(dir, "rules") },
	} {
		t.Run(name, func(t *testing.T) {
			cfg, dir := legacyExtra(t)
			setup(cfg, dir)
			found, warnings := MigrateExtrasDir(cfg, false)
			if len(found) > 0 || len(warnings) != 1 || !dirExists(filepath.Join(dir, "rules")) {
				t.Errorf("found %v, warnings %q", found, warnings)
			}
		})
	}
}

// A path that only looks like the folder, or one around it, does not use it.
func TestMigrateExtras_MovesFoldersNotInUse(t *testing.T) {
	for name, setup := range map[string]func(cfg *Config, dir string){
		"folder around it": func(cfg *Config, dir string) {
			cfg.Extras = append(cfg.Extras, ExtraConfig{Name: "notes", File: "n.toml", Source: filepath.Dir(dir)})
		},
		"other names": func(cfg *Config, dir string) {
			writeTestFile(t, ConfigPath(), "a: "+dir+"/rules.md\nb: "+dir+"/rules-old/x\nc: "+dir+"/extras/rules\nd: rules\n")
			if err := yaml.Unmarshal([]byte("rules: {command: ./rules/lint.sh}"), &cfg.Hooks); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			cfg, dir := legacyExtra(t)
			setup(cfg, dir)
			if moves, warnings := MigrateExtrasDir(cfg, false); len(moves) != 1 || moves[0].Kept || len(warnings) > 0 {
				t.Errorf("moves %v, warnings %q", moves, warnings)
			}
		})
	}
}

func TestMigrateExtras_LeavesSkillshareFolders(t *testing.T) {
	for _, name := range []string{"extensions", "hub-drafts", "backups", "trash", "bundles", "hooks", "listing", "log-locks", "logs", "mcp", "plugins", "projects", "ui", "usage"} {
		t.Run(name, func(t *testing.T) {
			base := t.TempDir() // one folder for all, as on Windows
			for _, env := range []string{"XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME", "XDG_CACHE_HOME"} {
				t.Setenv(env, base)
			}
			t.Setenv("SKILLSHARE_CONFIG", "")
			dir := filepath.Join(base, "skillshare")
			if err := os.MkdirAll(filepath.Join(dir, name), 0755); err != nil {
				t.Fatal(err)
			}
			migrateExtras(dir, []ExtraConfig{{Name: name}})
			if !dirExists(filepath.Join(dir, name)) {
				t.Errorf("%s was moved", name)
			}
		})
	}
}

// The config folder and the extras source can be spelled in different ways.
func TestMigrateExtras_MovesThroughLink(t *testing.T) {
	cfg, dir := legacyExtra(t)
	link := filepath.Join(t.TempDir(), "link")
	testSymlink(t, dir, link)
	cfg.Sources.Extras = filepath.Join(link, "extras")
	if moves, _ := MigrateExtrasDir(cfg, false); len(moves) != 1 {
		t.Error("the legacy folder was not moved")
	}
}

// A symlink-mode target links to the legacy folder; the sync must be able to
// link it to the new one. Any other link is the user's.
func TestMigrateExtras_RemovesOnlyLinksToTheOldPlace(t *testing.T) {
	cfg, dir := legacyExtra(t)
	if err := os.Rename(filepath.Join(dir, "rules"), filepath.Join(dir, "real")); err != nil {
		t.Fatal(err)
	}
	testSymlink(t, filepath.Join(dir, "real"), filepath.Join(dir, "rules"))
	targets := filepath.Join(dir, "targets")
	if err := os.Mkdir(targets, 0755); err != nil {
		t.Fatal(err)
	}
	links := map[string]string{
		"absolute":  filepath.Join(dir, "rules"),
		"relative":  filepath.Join("..", "rules"),
		"same":      filepath.Join(dir, "real"), // the user's own link to where the folder leads
		"unrelated": targets,
	}
	for name, dest := range links {
		testSymlink(t, dest, filepath.Join(targets, name))
		cfg.Extras[0].Targets = append(cfg.Extras[0].Targets, ExtraTargetConfig{Path: filepath.Join(targets, name), Mode: "symlink"})
	}
	left := func() (names []string) {
		entries, err := os.ReadDir(targets)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			names = append(names, e.Name())
		}
		return names
	}
	if MigrateExtrasDir(cfg, true); len(left()) != len(links) {
		t.Fatalf("a dry run removed links: %v left", left())
	}
	if MigrateExtrasDir(cfg, false); strings.Join(left(), " ") != "same unrelated" {
		t.Errorf("left: %v", left())
	}
}

// The folder has moved even when a link to the old place cannot be removed.
func TestMigrateExtras_ReportsMoveWhenLinkStays(t *testing.T) {
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("needs a folder that refuses writes")
	}
	cfg, dir := legacyExtra(t)
	locked := t.TempDir()
	testSymlink(t, filepath.Join(dir, "rules"), filepath.Join(locked, "x"))
	if err := os.Chmod(locked, 0555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(locked, 0755) })
	cfg.Extras[0].Targets = []ExtraTargetConfig{{Path: filepath.Join(locked, "x"), Mode: "symlink"}}
	found, warnings := MigrateExtrasDir(cfg, false)
	if len(found) != 1 || found[0].Kept || len(warnings) != 1 || !strings.Contains(warnings[0], "stays") {
		t.Errorf("found %v, warnings %q", found, warnings)
	}
}

// Two syncs at once: the one that comes second finds the folder moved.
func TestMigrateExtras_Concurrent(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a rename can also fail there while the other one runs")
	}
	for range 200 {
		cfg, _ := legacyExtra(t)
		var wg sync.WaitGroup
		for range 2 {
			wg.Go(func() {
				if _, warnings := MigrateExtrasDir(cfg, false); len(warnings) > 0 && !strings.HasPrefix(warnings[0], "both") {
					t.Errorf("warnings %q", warnings)
				}
			})
		}
		wg.Wait()
	}
}

func TestMigrateExtras_KeepsRelativeLinkWorking(t *testing.T) {
	cfg, dir := legacyExtra(t)
	if err := os.Rename(filepath.Join(dir, "rules"), filepath.Join(dir, "real")); err != nil {
		t.Fatal(err)
	}
	testSymlink(t, "real", filepath.Join(dir, "rules"))
	MigrateExtrasDir(cfg, false)
	if _, err := os.Stat(filepath.Join(dir, "extras", "rules", "r.md")); err != nil {
		t.Error(err)
	}
}

// What is at the new place, a broken link included, stays, and a dry run must
// not promise a move that cannot work.
func TestMigrateExtras_LeavesWhatIsInTheWay(t *testing.T) {
	for name, block := range map[string]func(t *testing.T, path string){
		"file":        func(t *testing.T, path string) { writeTestFile(t, path, "a file") },
		"broken link": func(t *testing.T, path string) { testSymlink(t, filepath.Join(t.TempDir(), "gone"), path) },
	} {
		for _, dryRun := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s, dry run %v", name, dryRun), func(t *testing.T) {
				cfg, dir := legacyExtra(t)
				if err := os.MkdirAll(filepath.Join(dir, "extras"), 0755); err != nil {
					t.Fatal(err)
				}
				block(t, filepath.Join(dir, "extras", "rules"))
				if moves, warnings := MigrateExtrasDir(cfg, dryRun); len(moves) > 0 || len(warnings) != 1 {
					t.Errorf("moves %v, warnings %q", moves, warnings)
				}
			})
		}
	}
}

func TestMigrateExtras_DryRunSeesBlockedParent(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a path below a file reads as missing there")
	}
	cfg, dir := legacyExtra(t)
	writeTestFile(t, filepath.Join(dir, "extras"), "a file")
	if found, warnings := MigrateExtrasDir(cfg, true); len(found) > 0 || len(warnings) != 1 {
		t.Errorf("found %v, warnings %q", found, warnings)
	}
}

// A folder in use is not a leftover, so it does not compete with the new place.
func TestMigrateExtras_NoWarningWhenUsedAndMoved(t *testing.T) {
	cfg, dir := legacyExtra(t)
	cfg.Sources.Agents = filepath.Join(dir, "rules")
	if err := os.MkdirAll(filepath.Join(dir, "extras", "rules"), 0755); err != nil {
		t.Fatal(err)
	}
	if moves, warnings := MigrateExtrasDir(cfg, false); len(moves)+len(warnings) > 0 {
		t.Errorf("moves %v, warnings %q", moves, warnings)
	}
}
