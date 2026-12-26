package config

import (
	"os"
	"path/filepath"
	"testing"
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

// The folder of an extra's name can be in use: the config names it as a source.
func TestMigrateExtras_LeavesFoldersInUse(t *testing.T) {
	for name, setup := range map[string]func(t *testing.T, cfg *Config, dir string){
		"source of the extra":  func(t *testing.T, cfg *Config, dir string) { cfg.Extras[0].Source = filepath.Join(dir, "rules") },
		"extra from elsewhere": func(t *testing.T, cfg *Config, dir string) { cfg.Extras[0].Source = filepath.Join(dir, "other") },
		"extras source":        func(t *testing.T, cfg *Config, dir string) { cfg.Sources.Extras = dir },
		"source of another extra": func(t *testing.T, cfg *Config, dir string) {
			cfg.Extras = append(cfg.Extras, ExtraConfig{Name: "notes", Source: filepath.Join(dir, "rules", "notes")})
		},
		"agents source": func(t *testing.T, cfg *Config, dir string) { cfg.Sources.Agents = filepath.Join(dir, "rules") },
		"skills source": func(t *testing.T, cfg *Config, dir string) { cfg.Source = filepath.Join(dir, "rules") },
		"folder around it": func(t *testing.T, cfg *Config, dir string) {
			cfg.Extras = append(cfg.Extras, ExtraConfig{Name: "notes", Source: dir})
		},
		"source through a link": func(t *testing.T, cfg *Config, dir string) {
			link := filepath.Join(t.TempDir(), "link")
			if err := os.Symlink(filepath.Join(dir, "rules"), link); err != nil {
				t.Skipf("no symlinks here: %v", err)
			}
			cfg.Extras = append(cfg.Extras, ExtraConfig{Name: "notes", Source: link})
		},
		"extra of a project whose folder is missing": func(t *testing.T, cfg *Config, dir string) {
			cfg.Projects = map[string]ManagedProject{filepath.Join(dir, "gone"): {Extras: []ExtraConfig{{Name: "notes", Source: filepath.Join(dir, "rules"), Targets: []ExtraTargetConfig{{Path: "docs"}}}}}}
		},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.MkdirAll(filepath.Join(dir, "rules"), 0755); err != nil {
				t.Fatal(err)
			}
			cfg := &Config{Source: filepath.Join(dir, "skills"), Extras: []ExtraConfig{{Name: "rules"}}}
			setup(t, cfg, dir)
			moves, warnings := MigrateExtrasDir(cfg, false)
			if len(moves)+len(warnings) > 0 || !dirExists(filepath.Join(dir, "rules")) {
				t.Errorf("moves %v, warnings %q", moves, warnings)
			}
		})
	}
}

func TestMigrateExtras_LeavesSkillshareFolders(t *testing.T) {
	for _, name := range []string{"extensions", "hub-drafts"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("SKILLSHARE_CONFIG", filepath.Join(dir, "config.yaml"))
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
