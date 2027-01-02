package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/oplog"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/uninstall"
)

func TestNormalizeUninstallName_WindowsNestedPath(t *testing.T) {
	got := normalizeUninstallNameForSeparator(`coding\_skill`, '\\')
	if got != "coding/_skill" {
		t.Fatalf("normalizeUninstallNameForSeparator() = %q, want %q", got, "coding/_skill")
	}
}

func TestUninstall_ResultOutput(t *testing.T) {
	targets := []*uninstallTarget{{name: "_record", declaration: true}, {name: "plain"}, {name: "_restored", declaration: true}}
	results := []uninstall.Result{{}, {}, {Err: uninstall.ErrCheckoutRestored}}
	succeeded, failed := collectUninstallResults(targets, results, nil)
	removed, records := uninstallNames(succeeded)
	output := captureStdout(t, func() {
		_ = uninstallOutputJSON(removed, records, failed, 0, false, time.Now(), nil)
	})
	var body struct {
		Removed, Failed []string
		RecordOnly      []string `json:"record_only"`
	}
	if err := json.Unmarshal([]byte(output), &body); err != nil || !reflect.DeepEqual(body.Removed, []string{"_record", "plain"}) || !reflect.DeepEqual(body.RecordOnly, []string{"_record"}) || len(body.Failed) != 1 || !strings.Contains(body.Failed[0], "_restored: "+uninstall.ErrCheckoutRestored.Error()) {
		t.Fatalf("wrong translated results: %s %v", output, err)
	}
	// The log translates the same successful subset; refused records are absent.
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	cfgPath := filepath.Join(t.TempDir(), "config.yaml")
	for _, dryRun := range []bool{true, false} {
		count := len(succeeded)
		if dryRun {
			count = 0
		}
		logUninstallOp(cfgPath, []string{"_record", "plain", "_restored"}, count, records, dryRun, false, time.Now(), nil)
		entries, err := oplog.Read(cfgPath, oplog.OpsFile, 1)
		if err != nil || len(entries) != 1 {
			t.Fatalf("read uninstall log: %v %v", entries, err)
		}
		args := entries[0].Args
		if !reflect.DeepEqual(args["record_only"], []any{"_record"}) || (args["dry_run"] == true) != dryRun {
			t.Fatalf("wrong uninstall log: %+v", entries[0])
		}
		if dryRun && args["succeeded"] != nil {
			t.Fatalf("preview claims completed removal: %+v", entries[0])
		}
	}
}

func TestNormalizeUninstallName_UnixPreservesLiteralBackslash(t *testing.T) {
	got := normalizeUninstallNameForSeparator(`coding\_skill`, '/')
	if got != `coding\_skill` {
		t.Fatalf("normalizeUninstallNameForSeparator() = %q, want %q", got, `coding\_skill`)
	}
}

// --- resolveUninstallByGlob tests ---

func TestResolveUninstallByGlob_MatchesDirs(t *testing.T) {
	src := t.TempDir()
	for _, name := range []string{"core-auth", "core-db", "utils"} {
		os.MkdirAll(filepath.Join(src, name), 0755)
	}

	targets, err := resolveUninstallByGlob("core-*", src, sourcewalk.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(targets) != 2 {
		t.Fatalf("expected 2 matches, got %d", len(targets))
	}
	names := map[string]bool{}
	for _, tgt := range targets {
		names[tgt.name] = true
	}
	if !names["core-auth"] || !names["core-db"] {
		t.Errorf("expected core-auth and core-db, got %v", names)
	}
}

func TestResolveUninstallByGlob_DetectsTrackedRepos(t *testing.T) {
	src := t.TempDir()
	// Tracked repo (has .git)
	repoDir := filepath.Join(src, "_team-skills")
	os.MkdirAll(filepath.Join(repoDir, ".git"), 0755)
	// Regular skill
	os.MkdirAll(filepath.Join(src, "_team-docs"), 0755)

	targets, err := resolveUninstallByGlob("_team-*", src, sourcewalk.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(targets) != 2 {
		t.Fatalf("expected 2 matches, got %d", len(targets))
	}
	for _, tgt := range targets {
		if tgt.name == "_team-skills" && !tgt.isTrackedRepo {
			t.Error("_team-skills should be detected as tracked repo")
		}
		if tgt.name == "_team-docs" && tgt.isTrackedRepo {
			t.Error("_team-docs should not be detected as tracked repo")
		}
	}
}

func TestResolveUninstallByGlob_CaseInsensitive(t *testing.T) {
	src := t.TempDir()
	os.MkdirAll(filepath.Join(src, "Core-Auth"), 0755)
	os.MkdirAll(filepath.Join(src, "core-db"), 0755)

	targets, err := resolveUninstallByGlob("core-*", src, sourcewalk.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(targets) != 2 {
		t.Fatalf("expected 2 case-insensitive matches, got %d", len(targets))
	}
}

func TestResolveUninstallByGlob_NoMatch(t *testing.T) {
	src := t.TempDir()
	os.MkdirAll(filepath.Join(src, "utils"), 0755)

	targets, err := resolveUninstallByGlob("core-*", src, sourcewalk.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(targets) != 0 {
		t.Errorf("expected 0 matches, got %d", len(targets))
	}
}

func TestResolveUninstallByGlob_SkipsFiles(t *testing.T) {
	src := t.TempDir()
	os.MkdirAll(filepath.Join(src, "core-skill"), 0755)
	os.WriteFile(filepath.Join(src, "core-file.txt"), []byte("not a dir"), 0644)

	targets, err := resolveUninstallByGlob("core-*", src, sourcewalk.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(targets) != 1 {
		t.Fatalf("expected 1 match (dirs only), got %d", len(targets))
	}
	if targets[0].name != "core-skill" {
		t.Errorf("expected core-skill, got %s", targets[0].name)
	}
}

func TestResolveUninstallTarget_TrackedNames(t *testing.T) {
	for _, tc := range []struct {
		name, input, existing, want string
		repo                        bool
	}{
		{"nested shorthand", "org/team", "", "org/_team", true},
		{"nested explicit", "org/_team", "", "org/_team", true},
		{"trailing slash", "org/team/", "", "org/_team", true},
		{"nested skill wins", "org/team", "org/team", "org/team", false},
		{"nested folder wins", "org/folder", "org/folder", "org/folder", false},
		{"top-level skill wins", "team", "team", "team", false},
		{"top-level shorthand", "team", "", "_team", true},
		{"top-level explicit", "_team", "", "_team", true},
		{"plain git checkout", "plain", "plain/.git", "plain", false},
		{"explicit root skill", "./team", "team", "team", false},
		{"explicit root repo", "./_team/", "", "_team", true},
		{"explicit root folder", "./org", "", "org", false},
		{"dot before a path", "./org/_team", "", "org/_team", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := t.TempDir()
			for _, name := range []string{"_team/.git", "org/_team/.git", "org/_folder/.git", tc.existing} {
				if name != "" {
					if err := os.MkdirAll(filepath.Join(src, name), 0755); err != nil {
						t.Fatal(err)
					}
				}
			}
			if tc.existing == "org/team" || tc.existing == "team" {
				if err := os.WriteFile(filepath.Join(src, tc.existing, "SKILL.md"), []byte("# Skill"), 0644); err != nil {
					t.Fatal(err)
				}
			}
			got, err := resolveUninstallTarget(tc.input, src, "source", sourcewalk.Options{})
			if err != nil {
				t.Fatal(err)
			}
			if got.name != tc.want || got.path != filepath.Join(src, tc.want) || got.isTrackedRepo != tc.repo {
				t.Fatalf("target = %+v, want name %q, tracked %v", got, tc.want, tc.repo)
			}
		})
	}
}

func TestResolveUninstallTarget_ExplicitRootIgnoresNestedItems(t *testing.T) {
	src := t.TempDir()
	if err := os.MkdirAll(filepath.Join(src, "org", "notes"), 0755); err != nil {
		t.Fatal(err)
	}
	if got, err := resolveUninstallTarget("./notes", src, "source", sourcewalk.Options{}); err == nil {
		t.Fatalf("./notes resolved to %q", got.name)
	}
}

func TestResolveUninstallTarget_AmbiguousNestedName(t *testing.T) {
	src := t.TempDir()
	for _, name := range []string{"a/_team/.git", "b/_team/.git"} {
		if err := os.MkdirAll(filepath.Join(src, name), 0755); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := resolveUninstallTarget("team", src, "source", sourcewalk.Options{}); err == nil {
		t.Fatal("ambiguous shorthand must fail")
	}
}

func TestResolveUninstallName_DeclarationWiring(t *testing.T) {
	src := t.TempDir()
	store := install.NewMetadataStore()
	store.Set("_team", &install.MetadataEntry{Source: "unreachable", Tracked: true})
	mode := &uninstallMode{sourceDir: src, sourceLabel: "source", store: store, gitignoreEntry: func(*uninstallTarget) string { return "must-not-collect" }}
	got, err := resolveUninstallName("_team", mode)
	if err != nil {
		t.Fatal(err)
	}
	item := mode.items([]*uninstallTarget{got})[0]
	if !item.MetadataOnly || item.Repo || item.Gitignore != "" || item.Name != "_team" || item.Path != filepath.Join(src, "_team") {
		t.Fatalf("wrong shared item translation: %+v", item)
	}
	if summary := summarizeUninstallTargets([]*uninstallTarget{got}); summary.trackedRepos != 1 || summary.groups != 0 {
		t.Fatalf("wrong declaration summary: %+v", summary)
	}
}

// A group holding a bundle skill is replaced by its other skills, and the bundle
// skill is named in the refusals; a bundle that is no longer declared frees it.
func TestUninstallMode_WithoutBundleSkills(t *testing.T) {
	src := t.TempDir()
	for _, rel := range []string{"aws/owned", "aws/plain", "solo"} {
		dir := filepath.Join(src, filepath.FromSlash(rel))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("# x"), 0o644)
	}
	store := install.NewMetadataStore()
	store.Set("aws/owned", &install.MetadataEntry{Source: "x", Bundle: "demo"})
	declared := true
	mode := &uninstallMode{sourceDir: src, store: store, bundleDeclared: func(string) bool { return declared }}
	targets := []*uninstallTarget{{name: "aws", path: filepath.Join(src, "aws")}, {name: "solo", path: filepath.Join(src, "solo")}}

	kept, refused := mode.withoutBundleSkills(targets)
	var names []string
	for _, k := range kept {
		names = append(names, k.name)
	}
	if !reflect.DeepEqual(names, []string{"aws/plain", "solo"}) || len(refused) != 1 || refused[0].Name != "aws/owned" || refused[0].Bundle != "demo" {
		t.Fatalf("kept %v, refused %+v; want aws/plain and solo kept, aws/owned refused", names, refused)
	}

	declared = false
	if kept, refused = mode.withoutBundleSkills(targets); len(kept) != 2 || len(refused) != 0 || kept[0].name != "aws" {
		t.Fatalf("undeclared bundle: kept %d, refused %+v; want both targets untouched", len(kept), refused)
	}
}

func TestResolveGroupSkills_GroupRoot(t *testing.T) {
	for _, tc := range []struct {
		name, group string
		skill       bool
		want        string
	}{
		{"named skill", "", true, "pack/nested"},
		{"legacy record in another group", "team", false, "pack/nested"},
		{"installed folder", "", false, "pack"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := t.TempDir()
			writeSkill(t, filepath.Join(source, "pack"), "nested")
			store := install.NewMetadataStore()
			if tc.skill {
				writeSkill(t, source, "pack")
			} else {
				store.Entries["pack"] = &install.MetadataEntry{Source: "./pack", Group: tc.group}
			}
			targets, err := resolveGroupSkills("pack", source, store)
			if err != nil {
				t.Fatal(err)
			}
			if len(targets) != 1 || targets[0].name != tc.want {
				t.Fatalf("expected only %s, got %v", tc.want, targets)
			}
		})
	}
}

func TestUninstallResolvers_SkipStagingDirsAndDependencies(t *testing.T) {
	src := t.TempDir()
	for _, dir := range []string{
		"group/guide",
		"group/guide/node_modules/pkg",
		"group/.skillshare-guide.old.dnrfdebdvb94",
		".skillshare-group.old.dnrfdebdvb94/guide",
	} {
		os.MkdirAll(filepath.Join(src, dir), 0755)
		os.WriteFile(filepath.Join(src, dir, "SKILL.md"), []byte("---\nname: guide\n---\n"), 0644)
	}

	if rel, err := resolveNestedSkillDir(src, "pkg", "source", sourcewalk.Options{}); err == nil {
		t.Errorf("dependency matched by name: %q", rel)
	}
	if rel, err := resolveNestedSkillDir(src, "guide", "source", sourcewalk.Options{}); err != nil || rel != "group/guide" {
		t.Errorf("by name: got %q, %v; want group/guide", rel, err)
	}
	if rel, err := resolveNestedSkillDir(src, ".skillshare-guide.old.dnrfdebdvb94", "source", sourcewalk.Options{}); err != nil || rel != "group/.skillshare-guide.old.dnrfdebdvb94" {
		t.Errorf("leftover by its own name: got %q, %v", rel, err)
	}
	const staged = "group/.skillshare-pack.old.dnrfdebdvb94"
	writeSkill(t, filepath.Join(src, staged), "nested")
	store := install.NewMetadataStore()
	store.Entries[staged] = &install.MetadataEntry{Source: "./pack", Group: "group"}
	if targets, err := resolveGroupSkills("group", src, store); err != nil || len(targets) != 1 || targets[0].name != "group/guide" {
		t.Errorf("by group: got %d targets, %v; want 1", len(targets), err)
	}
	if targets, err := resolveUninstallByGlob("*", src, sourcewalk.Options{}); err != nil || len(targets) != 1 {
		t.Errorf("by glob: got %d targets, %v; want 1", len(targets), err)
	}
	if names := countGroupSkills(filepath.Join(src, "group")); len(names) != 1 {
		t.Errorf("group count: got %v, want guide", names)
	}
}

// Only a named skill without a folder gets a record for the uninstall.
func TestAddUninstalledEntries(t *testing.T) {
	source := t.TempDir()
	if err := os.Mkdir(filepath.Join(source, "present"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := &config.ProjectConfig{Skills: []config.SkillEntry{
		{Name: "missing", Source: "a"}, {Name: "present", Source: "b"}, {Name: "helper", Kind: "agent", Source: "c"}, {Name: "other", Source: "d"},
	}}

	store := install.NewMetadataStore()
	added := addUninstalledEntries(store, cfg, source, []string{"missing", "present", "helper"})

	if want := []string{"missing"}; !slices.Equal(added, want) || !slices.Equal(store.List(), want) {
		t.Errorf("added %v, records %v; want %v", added, store.List(), want)
	}
}
