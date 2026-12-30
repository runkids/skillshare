package config

import (
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLocalProjectNameConflictWithMissingShared(t *testing.T) {
	t.Run("both missing", func(t *testing.T) {
		base := t.TempDir()
		local := filepath.Join(base, "local", "app")
		shared := filepath.Join(base, "shared", "app")
		project := ManagedProject{Targets: []string{"claude"}, Skills: &ResourceTargetConfig{}}
		cfg := &Config{Projects: map[string]ManagedProject{local: project, shared: project}, projectOverlay: &projectOverlay{origins: map[string]string{local: "local", shared: "shared"}}}
		if err := cfg.expandProjects(); err != nil {
			t.Fatalf("missing projects block load: %v", err)
		}
		if err := cfg.ValidateProjects(cfg.Projects); err != nil {
			t.Fatalf("missing projects block validation: %v", err)
		}
		if len(cfg.Targets) != 0 {
			t.Fatalf("missing projects produced targets: %v", cfg.Targets)
		}
	})
	t.Run("missing local", func(t *testing.T) {
		base := t.TempDir()
		local := filepath.Join(base, "local", "app")
		shared := filepath.Join(base, "shared", "app")
		if err := os.MkdirAll(shared, 0755); err != nil {
			t.Fatal(err)
		}
		project := ManagedProject{Targets: []string{"claude"}, Skills: &ResourceTargetConfig{}}
		cfg := &Config{Projects: map[string]ManagedProject{local: project, shared: project}, projectOverlay: &projectOverlay{origins: map[string]string{local: "local", shared: "shared"}}}
		if err := cfg.expandProjects(); err != nil {
			t.Fatalf("missing local project blocks load: %v", err)
		}
		if target, ok := cfg.Targets["app@claude"]; !ok || target.ProjectRoot() != shared {
			t.Fatalf("shared target missing: %v", cfg.Targets)
		}
	})
	base := t.TempDir()
	local := filepath.Join(base, "local", "app")
	shared := filepath.Join(base, "shared", "app")
	if err := os.MkdirAll(local, 0755); err != nil {
		t.Fatal(err)
	}
	project := ManagedProject{Targets: []string{"claude"}, Skills: &ResourceTargetConfig{}}
	cfg := &Config{Projects: map[string]ManagedProject{local: project, shared: project}, projectOverlay: &projectOverlay{origins: map[string]string{local: "local", shared: "shared"}}}
	if err := cfg.expandProjects(); err != nil {
		t.Fatalf("missing shared project blocks load: %v", err)
	}
	if err := cfg.ValidateProjects(cfg.Projects); err != nil {
		t.Fatalf("missing shared project blocks validation: %v", err)
	}
	if _, ok := cfg.Targets["app@claude"]; !ok {
		t.Fatal("local target was not expanded")
	}
	if err := os.MkdirAll(shared, 0755); err != nil {
		t.Fatal(err)
	}
	if err := cfg.expandProjects(); err == nil {
		t.Fatal("two existing projects with the same name were accepted")
	}
}

func TestLocalProjectLoadsWithReplicatedMissingSharedName(t *testing.T) {
	cfg, base, err := loadWithProjects(t, "  $ROOT/remote/app: {targets: [claude], skills: {}}\n", "local/app")
	if err != nil {
		t.Fatal(err)
	}
	local := filepath.Join(base, "local", "app")
	entries := maps.Clone(cfg.Projects)
	entries[local] = ManagedProject{Targets: []string{"claude"}, Skills: &ResourceTargetConfig{}}
	candidate, err := prepareLocal(ConfigPath(), cfg, entries)
	if err != nil {
		t.Fatal(err)
	}
	if err := candidate.Write(); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load()
	if err != nil {
		t.Fatalf("replicated missing shared project blocked load: %v", err)
	}
	if target, ok := loaded.Targets["app@claude"]; !ok || target.ProjectRoot() != local {
		t.Fatalf("local target missing: %+v", loaded.Targets)
	}
}

func TestLocalProjectsOverlayAndSaveIsolation(t *testing.T) {
	cfg, root, err := loadWithProjects(t, "  $ROOT/app:\n    targets: [claude]\n    skills: {}\n", "app")
	if err != nil {
		t.Fatal(err)
	}
	path := ConfigPath()
	original, _ := os.ReadFile(path)
	entries := map[string]ManagedProject{filepath.Join(root, "app"): {Name: "local", Targets: []string{"codex"}, Skills: &ResourceTargetConfig{}}}
	c, err := prepareLocal(path, cfg, entries)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Write(); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path); !bytes.Equal(got, original) {
		t.Fatal("local save changed shared config")
	}
	cfg, err = LoadReadOnlyPath(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Projects[filepath.Join(root, "app")].Name != "local" {
		t.Fatal(cfg.Projects)
	}
	if origin, _ := cfg.ProjectOrigin(filepath.Join(root, "app")); origin != "local" {
		t.Fatal(origin)
	}
	for _, prepare := range []bool{true, false} {
		if prepare {
			c, err := PrepareSave(path, cfg)
			if err != nil {
				t.Fatal(err)
			}
			if bytes.Contains(c.Bytes, []byte("name: local")) {
				t.Fatal("PrepareSave leaked local entry")
			}
		} else if err := cfg.Save(); err != nil {
			t.Fatal(err)
		}
	}
	shared, _ := os.ReadFile(path)
	if bytes.Contains(shared, []byte("name: local")) {
		t.Fatal("Save leaked local entry")
	}
}

func TestLocalProjectsRejectStaleSnapshots(t *testing.T) {
	for _, changed := range []string{"local", "shared"} {
		t.Run(changed, func(t *testing.T) {
			cfg, root, err := loadWithProjects(t, "", "app")
			if err != nil {
				t.Fatal(err)
			}
			entries := map[string]ManagedProject{filepath.Join(root, "app"): {Targets: []string{"claude"}, Skills: &ResourceTargetConfig{}}}
			first, err := prepareLocal(ConfigPath(), cfg, entries)
			if err != nil {
				t.Fatal(err)
			}
			second, err := prepareLocal(ConfigPath(), cfg, entries)
			if err != nil {
				t.Fatal(err)
			}
			if changed == "local" {
				if err := first.Write(); err != nil {
					t.Fatal(err)
				}
			} else {
				f, err := os.OpenFile(ConfigPath(), os.O_APPEND|os.O_WRONLY, 0)
				if err != nil {
					t.Fatal(err)
				}
				_, err = f.WriteString("# external change\n")
				f.Close()
				if err != nil {
					t.Fatal(err)
				}
			}
			if err := second.Check(); err == nil {
				t.Fatal("stale snapshot accepted")
			}
			if err := second.Write(); err == nil {
				t.Fatal("stale snapshot written")
			}
		})
	}
}

func TestLocalProjectsInvalidStateFailsClosed(t *testing.T) {
	cfg, _, err := loadWithProjects(t, "", "app")
	if err != nil {
		t.Fatal(err)
	}
	_ = cfg
	path, err := LocalProjectsPath(ConfigPath())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{"", "version: 2\n", "projects: {}\n", "version: 1\nunknown: true\n", "version: 1\n---\nversion: 1\n", "version: 1\nexcluded: [relative]\n"} {
		if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadReadOnly(); err == nil {
			t.Fatalf("accepted %q", raw)
		}
	}
}

func TestLocalProjectsWindowsStorageAndMigrationIdentity(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_STATE_HOME", "")
	t.Setenv("LOCALAPPDATA", filepath.Join(root, "local"))
	if got := projectStateDir("windows"); got != filepath.Join(root, "local", "skillshare", "state") {
		t.Fatal(got)
	}
	t.Setenv("HOME", root)
	t.Setenv("USERPROFILE", root)
	t.Setenv("SKILLSHARE_CONFIG", "")
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "roaming"))
	legacy := filepath.Join(root, ".config", "skillshare", "config.yaml")
	old, err := projectConfigIdentity(legacy, "windows")
	if err != nil {
		t.Fatal(err)
	}
	canonical, err := projectConfigIdentity(ConfigPath(), "windows")
	if err != nil {
		t.Fatal(err)
	}
	if old != canonical {
		t.Fatalf("legacy %s != canonical %s", old, canonical)
	}
}

func TestLocalProjectsWindowsMigrationIdentityWithResolvedHome(t *testing.T) {
	root := t.TempDir()
	realHome := filepath.Join(root, "real-home")
	if err := os.Mkdir(realHome, 0700); err != nil {
		t.Fatal(err)
	}
	homeAlias := filepath.Join(root, "home")
	if err := os.Symlink(realHome, homeAlias); err != nil {
		t.Skipf("cannot create home alias: %v", err)
	}
	t.Setenv("HOME", homeAlias)
	t.Setenv("USERPROFILE", homeAlias)
	t.Setenv("SKILLSHARE_CONFIG", "")
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "roaming"))

	legacy := filepath.Join(homeAlias, ".config", "skillshare", "config.yaml")
	old, err := projectConfigIdentity(legacy, "windows")
	if err != nil {
		t.Fatal(err)
	}
	canonical, err := projectConfigIdentity(ConfigPath(), "windows")
	if err != nil {
		t.Fatal(err)
	}
	if old != canonical {
		t.Fatalf("resolved legacy home identity %s != canonical %s", old, canonical)
	}
}

func TestLocalProjectsConfigLinksAndSnapshotIdentity(t *testing.T) {
	cfg, root, err := loadWithProjects(t, "", "app")
	if err != nil {
		t.Fatal(err)
	}
	path := ConfigPath()
	alias := filepath.Join(filepath.Dir(path), "alias.yaml")
	if err := os.Symlink(path, alias); err != nil {
		t.Skip(err)
	}
	a, err := LocalProjectsPath(path)
	if err != nil {
		t.Fatal(err)
	}
	b, err := LocalProjectsPath(alias)
	if err != nil || a != b {
		t.Fatalf("aliases disagree: %s %s %v", a, b, err)
	}
	other := filepath.Join(filepath.Dir(path), "other.yaml")
	raw, _ := os.ReadFile(path)
	if err := os.WriteFile(other, raw, 0600); err != nil {
		t.Fatal(err)
	}
	c, err := LocalProjectsPath(other)
	if err != nil || a == c {
		t.Fatalf("distinct destinations share identity: %v", err)
	}
	loaded, err := LoadReadOnlyPath(alias)
	if err != nil {
		t.Fatal(err)
	}
	candidate, err := prepareLocal(alias, loaded, map[string]ManagedProject{filepath.Join(root, "app"): {Targets: []string{"claude"}, Skills: &ResourceTargetConfig{}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(alias); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, alias); err != nil {
		t.Fatal(err)
	}
	if err := candidate.Check(); err == nil {
		t.Fatal("identical-byte retarget accepted")
	}
	// A caller may not reuse a snapshot belonging to a different config.
	if _, err := prepareLocal(other, cfg, cfg.Projects); err == nil {
		t.Fatal("mismatched config snapshot accepted")
	}
}

func TestLocalProjectsRefuseRegistryRedirection(t *testing.T) {
	for _, namespace := range []bool{false, true} {
		t.Run(map[bool]string{false: "registry", true: "namespace"}[namespace], func(t *testing.T) {
			_, _, err := loadWithProjects(t, "", "app")
			if err != nil {
				t.Fatal(err)
			}
			path := ConfigPath()
			before, _ := os.ReadFile(path)
			local, err := LocalProjectsPath(path)
			if err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(t.TempDir(), "external")
			link := local
			if namespace {
				link = filepath.Dir(local)
				if err := os.Mkdir(target, 0700); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := os.WriteFile(target, []byte("version: 1\n"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.MkdirAll(filepath.Dir(link), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, link); err != nil {
				t.Skip(err)
			}
			if _, err := LoadReadOnlyPath(path); err == nil {
				t.Fatal("symlinked registry accepted")
			}
			after, _ := os.ReadFile(path)
			if !bytes.Equal(before, after) {
				t.Fatal("read changed shared config")
			}
		})
	}
}

// prepareLocal declares on this machine every entry that differs from cfg.
func prepareLocal(path string, cfg *Config, entries map[string]ManagedProject) (*SaveCandidate, error) {
	return PrepareProjectLayers(path, cfg, func(l *ProjectLayers) error {
		for root, p := range entries {
			if old, ok := cfg.Projects[root]; !ok || !SameManagedProject(old, p) {
				l.SetLocal(root, p)
			}
		}
		return nil
	})
}

// Sharing a local project leaves the merged entry unchanged, so a command that
// confirmed before the share must compare each layer, not the merged view.
func TestProjectLayerStateSeesOwnershipChange(t *testing.T) {
	cfg, root, err := loadWithProjects(t, "  $ROOT/app:\n    targets: [claude]\n    skills: {}\n", "app")
	if err != nil {
		t.Fatal(err)
	}
	path, app := ConfigPath(), filepath.Join(root, "app")
	local := ManagedProject{Targets: []string{"codex"}, Skills: &ResourceTargetConfig{}}
	write := func(edit func(*ProjectLayers)) *Config {
		t.Helper()
		c, err := PrepareProjectLayers(path, cfg, func(l *ProjectLayers) error { edit(l); return nil })
		if err == nil {
			err = c.Write()
		}
		if err == nil {
			cfg, err = LoadReadOnlyPath(path)
		}
		if err != nil {
			t.Fatal(err)
		}
		return cfg
	}
	before := write(func(l *ProjectLayers) { l.SetLocal(app, local) }).ProjectLayerState(app)
	after := write(func(l *ProjectLayers) { l.SetShared(app, local); l.ClearLocal(app) }).ProjectLayerState(app)
	if reflect.DeepEqual(before, after) {
		t.Fatalf("state unchanged after the project moved to config.yaml: %+v", after)
	}
}

// saveLocal registers root on this machine only and returns the reloaded config.
func saveLocal(t *testing.T, path string, cfg *Config, root string) *Config {
	t.Helper()
	c, err := prepareLocal(path, cfg, map[string]ManagedProject{root: {Targets: []string{"claude"}, Skills: &ResourceTargetConfig{}}})
	if err == nil {
		err = c.Write()
	}
	if err == nil {
		cfg, err = LoadReadOnlyPath(path)
	}
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

// Removing the last machine-local project deletes the registry file, since a
// missing file already reads as an empty registry. Before, a file holding only
// "version: 1" stayed behind for every config that ever had a local project.
func TestLocalProjectsRemoveLastDeletesRegistry(t *testing.T) {
	cfg, root, err := loadWithProjects(t, "", "app")
	if err != nil {
		t.Fatal(err)
	}
	path, app := ConfigPath(), filepath.Join(root, "app")
	registry, err := LocalProjectsPath(path)
	if err != nil {
		t.Fatal(err)
	}
	cfg = saveLocal(t, path, cfg, app)

	c, err := PrepareProjectLayers(path, cfg, func(l *ProjectLayers) error { l.ClearLocal(app); return nil })
	if err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(registry); err != nil || !bytes.Contains(data, []byte(app)) {
		t.Fatalf("preparing the removal touched the registry (%v):\n%s", err, data)
	}
	if err := c.Write(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(registry); !os.IsNotExist(err) {
		data, _ := os.ReadFile(registry)
		t.Fatalf("empty registry left behind (%v):\n%s", err, data)
	}
	if cfg, err = LoadReadOnlyPath(path); err != nil {
		t.Fatal(err)
	}
	if len(cfg.Projects) != 0 {
		t.Fatalf("projects after removal: %v", cfg.Projects)
	}
	c, err = PrepareProjectLayers(path, cfg, func(*ProjectLayers) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	if c.Changed() {
		t.Fatal("an edit that changes nothing reports a change once the registry is gone")
	}
}

// A registry that still hides a shared project is not empty and stays. No
// command adds exclusions now, but registries saved by older versions hold them.
func TestLocalProjectsRegistryWithOnlyExclusionsStays(t *testing.T) {
	cfg, root, err := loadWithProjects(t, "  $ROOT/app:\n    targets: [claude]\n    skills: {}\n", "app")
	if err != nil {
		t.Fatal(err)
	}
	path, app := ConfigPath(), filepath.Join(root, "app")
	c, err := PrepareProjectLayers(path, cfg, func(l *ProjectLayers) error {
		l.Excluded = append(l.Excluded, app)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Write(); err != nil {
		t.Fatal(err)
	}
	registry, _ := LocalProjectsPath(path)
	if data, err := os.ReadFile(registry); err != nil || !bytes.Contains(data, []byte(app)) {
		t.Fatalf("registry with an exclusion (%v):\n%s", err, data)
	}
}

// One edit that changes config.yaml and empties the registry writes config.yaml
// first, then deletes the registry.
func TestLocalProjectsSharedEditDeletesEmptiedRegistry(t *testing.T) {
	cfg, root, err := loadWithProjects(t, "  $ROOT/web:\n    targets: [claude]\n    skills: {}\n", "app", "web")
	if err != nil {
		t.Fatal(err)
	}
	path, app, web := ConfigPath(), filepath.Join(root, "app"), filepath.Join(root, "web")
	cfg = saveLocal(t, path, cfg, app)
	c, err := PrepareProjectLayers(path, cfg, func(l *ProjectLayers) error {
		l.ClearLocal(app)
		l.DeleteShared(web)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Write(); err != nil {
		t.Fatal(err)
	}
	if shared, _ := os.ReadFile(path); bytes.Contains(shared, []byte(web)) {
		t.Fatalf("config.yaml kept the shared project:\n%s", shared)
	}
	registry, _ := LocalProjectsPath(path)
	if _, err := os.Stat(registry); !os.IsNotExist(err) {
		t.Fatalf("emptied registry left behind: %v", err)
	}
}

// A "version: 1" stub left by an older version is not rewritten or deleted by
// an edit that leaves the registry as it was; the next local change removes it.
func TestLocalProjectsLeftoverStubIsNoChange(t *testing.T) {
	cfg, _, err := loadWithProjects(t, "")
	if err != nil {
		t.Fatal(err)
	}
	path := ConfigPath()
	registry, err := LocalProjectsPath(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(registry), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(registry, []byte("version: 1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if cfg, err = LoadReadOnlyPath(path); err != nil {
		t.Fatal(err)
	}
	c, err := PrepareProjectLayers(path, cfg, func(*ProjectLayers) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	if c.Changed() {
		t.Fatal("an edit that changes nothing reports a change for a leftover stub")
	}
	if err := c.Write(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(registry); err != nil {
		t.Fatalf("a no-op edit removed the stub: %v", err)
	}
}

// The delete refuses a registry that changed after the edit was prepared, as
// the write does, so another process's project is never lost.
func TestLocalProjectsStaleRegistryIsNotDeleted(t *testing.T) {
	cfg, root, err := loadWithProjects(t, "", "app", "web")
	if err != nil {
		t.Fatal(err)
	}
	path, app := ConfigPath(), filepath.Join(root, "app")
	cfg = saveLocal(t, path, cfg, app)
	c, err := PrepareProjectLayers(path, cfg, func(l *ProjectLayers) error { l.ClearLocal(app); return nil })
	if err != nil {
		t.Fatal(err)
	}
	web := filepath.Join(root, "web")
	saveLocal(t, path, cfg, web) // another process registers web meanwhile
	if err := c.Write(); err == nil {
		t.Fatal("deleted a registry that changed after the removal was prepared")
	}
	registry, _ := LocalProjectsPath(path)
	if data, err := os.ReadFile(registry); err != nil || !bytes.Contains(data, []byte(web)) {
		t.Fatalf("the other process's project is gone (%v):\n%s", err, data)
	}
}

func TestValidateProjectsForSaveRejectsInvalidSharedOverride(t *testing.T) {
	root := t.TempDir()
	off := false
	for _, tc := range []struct {
		want           string
		skills, agents *ResourceTargetConfig
	}{
		{"invalid target naming", &ResourceTargetConfig{TargetNaming: "typo"}, nil},
		{"agents.enabled", nil, &ResourceTargetConfig{Enabled: &off}},
		{"invalid include pattern", &ResourceTargetConfig{Include: []string{"["}}, nil},
		{"invalid exclude pattern", nil, &ResourceTargetConfig{Exclude: []string{"["}}},
	} {
		t.Run(tc.want, func(t *testing.T) {
			local := ManagedProject{Targets: []string{"claude"}, Skills: &ResourceTargetConfig{}}
			shared := ManagedProject{Targets: local.Targets, Skills: tc.skills, Agents: tc.agents}
			cfg := Config{
				Projects:       map[string]ManagedProject{root: local},
				projectOverlay: &projectOverlay{shared: map[string]ManagedProject{root: shared}},
			}
			if err := cfg.ValidateProjectsForSave(true); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected shared project error containing %q, got %v", tc.want, err)
			}
		})
	}
}
