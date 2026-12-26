package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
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
		"agents source": func(t *testing.T, cfg *Config, dir string) { cfg.Sources.Agents = filepath.Join(dir, "rules") },
		"skills source": func(t *testing.T, cfg *Config, dir string) { cfg.Source = filepath.Join(dir, "rules") },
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
			if err := yaml.Unmarshal([]byte("lint: {codeFile: rules/lint.ts}"), &cfg.Hooks); err != nil {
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
		"MCP source": func(t *testing.T, cfg *Config, dir string) { cfg.Sources.MCP = filepath.Join(dir, "rules", "mcp.yaml") },
		"command in the MCP source": func(t *testing.T, cfg *Config, dir string) {
			cfg.Sources.MCP = filepath.Join(dir, "mcp.yaml")
			writeTestFile(t, cfg.Sources.MCP, "servers:\n  a:\n    command: '"+filepath.ToSlash(dir)+"/rules/a'\n")
		},
		"a config that cannot be read": func(t *testing.T, cfg *Config, dir string) { writeTestFile(t, ConfigPath(), "a: [") },
	} {
		t.Run(name, func(t *testing.T) {
			cfg, dir := legacyExtra(t)
			setup(t, cfg, dir)
			moves, warnings := MigrateExtrasDir(cfg, false)
			if len(moves) > 0 || len(warnings) != 1 || !strings.Contains(warnings[0], "also used by something else") || !dirExists(filepath.Join(dir, "rules")) {
				t.Errorf("moves %v, warnings %q", moves, warnings)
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
			if err := yaml.Unmarshal([]byte("rules: {command: npm test}"), &cfg.Hooks); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			cfg, dir := legacyExtra(t)
			setup(cfg, dir)
			if moves, warnings := MigrateExtrasDir(cfg, false); len(moves) != 1 || len(warnings) > 0 {
				t.Errorf("moves %v, warnings %q", moves, warnings)
			}
		})
	}
}

func TestMigrateExtras_LeavesSkillshareFolders(t *testing.T) {
	for _, name := range []string{"extensions", "hub-drafts", "backups", "trash", "bundles", "hooks", "listing", "logs", "mcp", "plugins", "projects", "ui", "usage"} {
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
// link it to the new one.
func TestMigrateExtras_RemovesTargetLinks(t *testing.T) {
	cfg, dir := legacyExtra(t)
	target := filepath.Join(t.TempDir(), "rules")
	testSymlink(t, filepath.Join(dir, "rules"), target)
	cfg.Extras[0].Targets = []ExtraTargetConfig{{Path: target, Mode: "symlink"}}
	MigrateExtrasDir(cfg, true)
	if _, err := os.Lstat(target); err != nil {
		t.Fatalf("a dry run removed the link: %v", err)
	}
	MigrateExtrasDir(cfg, false)
	if _, err := os.Lstat(target); !os.IsNotExist(err) {
		t.Errorf("the link to the old place is still there: %v", err)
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
