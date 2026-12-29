package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/audit"
	"skillshare/internal/sourcewalk"
)

// forceInstall installs a local skill at sourceDir/demo, then reinstalls it
// with --force from src.
func forceInstall(t *testing.T, src string) (string, error) {
	t.Helper()
	first := t.TempDir()
	if err := os.WriteFile(filepath.Join(first, "SKILL.md"), []byte("---\nname: demo\n---\nold\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sourceDir := t.TempDir()
	dest := filepath.Join(sourceDir, "demo")
	if _, err := Install(&Source{Type: SourceTypeLocalPath, Path: first, Name: "demo", Raw: first}, dest, InstallOptions{SourceDir: sourceDir, SkipAudit: true}); err != nil {
		t.Fatal(err)
	}
	_, err := Install(&Source{Type: SourceTypeLocalPath, Path: src, Name: "demo", Raw: src}, dest, InstallOptions{SourceDir: sourceDir, SkipAudit: true, Force: true})
	return dest, err
}

func TestInstall_ForceKeepsSkillWhenReinstallFails(t *testing.T) {
	dest, err := forceInstall(t, filepath.Join(t.TempDir(), "missing"))
	if err == nil {
		t.Fatal("expected the reinstall from a missing folder to fail")
	}

	if got, _ := os.ReadFile(filepath.Join(dest, "SKILL.md")); !strings.Contains(string(got), "old") {
		t.Fatalf("SKILL.md = %q, want the installed skill kept", got)
	}
}

func TestInstall_ForceReplacesSkillWithoutLeftovers(t *testing.T) {
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "SKILL.md"), []byte("---\nname: demo\n---\nnew\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	dest, err := forceInstall(t, src)
	if err != nil {
		t.Fatal(err)
	}

	if got, _ := os.ReadFile(filepath.Join(dest, "SKILL.md")); !strings.Contains(string(got), "new") {
		t.Fatalf("SKILL.md = %q, want the new version", got)
	}
	if old, _ := filepath.Glob(filepath.Join(filepath.Dir(dest), ".skillshare-demo.old.*")); len(old) != 0 {
		t.Fatalf("previous version left at %v", old)
	}
}

func TestInstallFromDiscovery_ForceKeepsSkillWhenReinstallFails(t *testing.T) {
	url, _, _ := setupPinRemote(t)
	source, err := ParseSource(url)
	if err != nil {
		t.Fatal(err)
	}
	discovery, err := DiscoverFromGit(source)
	if err != nil {
		t.Fatal(err)
	}
	defer CleanupDiscovery(discovery)
	skill := discovery.Skills[0]
	sourceDir := t.TempDir()
	dest := filepath.Join(sourceDir, "demo")
	if _, err := InstallFromDiscovery(discovery, skill, dest, InstallOptions{SourceDir: sourceDir, SkipAudit: true}); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(filepath.Join(dest, "SKILL.md"))
	// The copy fails when the skill is gone from the clone.
	if err := os.RemoveAll(filepath.Join(discoverySourceRoot(discovery), skill.Path)); err != nil {
		t.Fatal(err)
	}

	if _, err := InstallFromDiscovery(discovery, skill, dest, InstallOptions{SourceDir: sourceDir, SkipAudit: true, Force: true}); err == nil {
		t.Fatal("expected the reinstall to fail")
	}

	if got, _ := os.ReadFile(filepath.Join(dest, "SKILL.md")); len(before) == 0 || string(got) != string(before) {
		t.Fatalf("SKILL.md = %q, want the installed %q kept", got, before)
	}
}

// A whole-repository install clones in place and audits the clone; when the
// audit cannot run, the restored skill must keep its own metadata.
func TestInstall_ForceWholeRepoScanErrorKeepsMetadata(t *testing.T) {
	repo := initTestRepo(t)
	if err := os.WriteFile(filepath.Join(repo, "SKILL.md"), []byte("---\nname: whole\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitAdd(t, repo, ".")
	gitCommit(t, repo, "v1")
	source, err := ParseSource(fileURL(repo))
	if err != nil {
		t.Fatal(err)
	}
	sourceDir := t.TempDir()
	dest := filepath.Join(sourceDir, "whole")
	if _, err := Install(source, dest, InstallOptions{SourceDir: sourceDir}); err != nil {
		t.Fatal(err)
	}
	installed := LoadMetadataOrNew(sourceDir).Get("whole").Version
	if err := os.WriteFile(filepath.Join(repo, "notes.md"), []byte("v2"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitAdd(t, repo, ".")
	gitCommit(t, repo, "v2")
	cfgDir := t.TempDir()
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(cfgDir, "config.yaml"))
	if err := os.WriteFile(filepath.Join(cfgDir, "audit-rules.yaml"), []byte("rules:\n  - id: bad-regex\n    severity: HIGH\n    pattern: custom\n    message: bad\n    regex: '[invalid'\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	audit.ResetGlobalCache()
	t.Cleanup(audit.ResetGlobalCache)
	if source, err = ParseSource(fileURL(repo)); err != nil {
		t.Fatal(err)
	}

	if _, err := Install(source, dest, InstallOptions{SourceDir: sourceDir, Force: true, AuditOverride: true}); err == nil {
		t.Fatal("expected the scan error to fail the reinstall")
	}

	if got := LoadMetadataOrNew(sourceDir).Get("whole").Version; got != installed {
		t.Fatalf("metadata version = %q, want the restored install's %q", got, installed)
	}
}

// `install ./ -p --force` copies a folder that holds the skills source; the
// previous version set aside there must not be copied into the new one.
func TestInstall_ForceDoesNotCopyItsBackup(t *testing.T) {
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "SKILL.md"), []byte("---\nname: demo\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sourceDir := filepath.Join(src, "installed")
	dest := filepath.Join(sourceDir, "demo")
	source := &Source{Type: SourceTypeLocalPath, Path: src, Name: "demo", Raw: src}
	if _, err := Install(source, dest, InstallOptions{SourceDir: sourceDir, SkipAudit: true}); err != nil {
		t.Fatal(err)
	}

	if _, err := Install(source, dest, InstallOptions{SourceDir: sourceDir, SkipAudit: true, Force: true}); err != nil {
		t.Fatal(err)
	}

	if copied, _ := filepath.Glob(filepath.Join(dest, "installed", ".skillshare-demo.old.*")); len(copied) != 0 {
		t.Fatalf("backup copied into the new version: %v", copied)
	}
}

// A record that cannot be read blocks only the replacement of the skill it lies in.
func TestInstallForce_UnreadableRecordElsewhere(t *testing.T) {
	root, upstream, drive := t.TempDir(), t.TempDir(), filepath.Join(t.TempDir(), "drive")
	writeTree(t, upstream, map[string]string{"SKILL.md": "new"})
	writeTree(t, root, map[string]string{"tools/SKILL.md": "old"})
	writeTree(t, drive, map[string]string{"team/kid/SKILL.md": "kid"})
	if err := os.Symlink(drive, filepath.Join(root, "work")); err != nil {
		t.Skipf("directory symlink unavailable: %v", err)
	}
	store := NewMetadataStore()
	store.Set("tools", &MetadataEntry{Source: upstream, Type: "local"})
	store.Set("work/team/kid", &MetadataEntry{Source: "kid", Type: "local", Group: "work/team"})
	if err := store.Save(root); err != nil {
		t.Fatal(err)
	}
	follow := sourcewalk.NewFollow(root, nil)
	if err := os.RemoveAll(drive); err != nil {
		t.Fatal(err)
	}
	src := &Source{Type: SourceTypeLocalPath, Path: upstream, Raw: upstream, Name: "tools"}
	if _, err := Install(src, filepath.Join(root, "tools"), InstallOptions{SourceDir: root, SourceFollow: follow, Force: true}); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(root, "tools", "SKILL.md")); err != nil || string(got) != "new" {
		t.Errorf("tools = %q, %v", got, err)
	}
}

func TestInstallNestedSkill(t *testing.T) {
	for _, mode := range []string{"direct", "discovery", "missing", "preview", "alias", "update", "dot-group"} {
		t.Run(mode, func(t *testing.T) {
			root, upstream := t.TempDir(), t.TempDir()
			group := "group"
			if mode == "dot-group" {
				group = ""
			}
			parent := filepath.ToSlash(filepath.Join(group, "tools"))
			dest := filepath.Join(root, group, "tools")
			writeTree(t, upstream, map[string]string{"SKILL.md": "new"})
			writeTree(t, dest, map[string]string{"SKILL.md": "old"})
			store := NewMetadataStore()
			store.Set(parent, &MetadataEntry{Source: upstream, Type: "local"})
			child := &MetadataEntry{Group: "group/tools"}
			if mode == "update" {
				child.Bundle = "papers"
			}
			if mode == "dot-group" {
				store.Set("tools/notes", &MetadataEntry{Group: "./tools", Bundle: "papers"})
			} else {
				store.Set("notes", child)
			}
			if mode == "missing" {
				// An intermediate directory may have become a regular file.
				store.Set("group/tools/sub/old", &MetadataEntry{})
				writeTree(t, dest, map[string]string{"sub": "file"})
			}
			if err := store.Save(root); err != nil {
				t.Fatal(err)
			}
			if mode != "missing" {
				writeTree(t, dest, map[string]string{"notes/SKILL.md": "edited"})
			}
			src := &Source{Type: SourceTypeLocalPath, Path: upstream, Raw: upstream, Name: "tools"}
			opts := InstallOptions{SourceDir: root, Into: group}
			discover := func() error {
				_, err := InstallFromDiscovery(&DiscoveryResult{Source: src, RepoPath: upstream}, SkillInfo{Name: "tools", Path: "."}, dest, opts)
				return err
			}
			switch mode {
			case "preview":
				opts.DryRun = true
				if _, err := Install(src, dest, opts); err != nil {
					t.Errorf("direct preview: %v", err)
				}
				if err := discover(); err != nil {
					t.Errorf("discovery preview: %v", err)
				}
				return
			case "alias":
				if err := os.Symlink("group", filepath.Join(root, "alias")); err != nil {
					t.Skipf("directory symlink unavailable: %v", err)
				}
				opts.SourceFollow = sourcewalk.NewFollow(root, nil)
				opts.Into = "alias"
				dest = filepath.Join(root, "alias", "tools")
			}
			opts.Update = mode == "update" || mode == "dot-group"
			opts.Force = !opts.Update
			for _, dry := range []bool{true, false} {
				opts.DryRun = dry
				var err error
				if mode == "discovery" {
					err = discover()
				} else {
					_, err = Install(src, dest, opts)
				}
				if mode == "missing" {
					if err != nil {
						t.Fatal(err)
					}
					continue
				}
				if err == nil || !strings.Contains(err.Error(), parent+"/notes") {
					t.Fatalf("dry=%v: expected nested skill refusal, got %v", dry, err)
				}
				if opts.Update {
					if !strings.Contains(err.Error(), "papers") || !strings.Contains(err.Error(), "--into") {
						t.Errorf("expected plugin relocation instructions, got %v", err)
					}
				} else if !strings.Contains(err.Error(), "skillshare move") {
					t.Errorf("expected move instructions, got %v", err)
				}
				if got, err := os.ReadFile(filepath.Join(dest, "SKILL.md")); err != nil || string(got) != "old" {
					t.Fatalf("parent = %q, %v", got, err)
				}
				if got, err := os.ReadFile(filepath.Join(dest, "notes", "SKILL.md")); err != nil || string(got) != "edited" {
					t.Fatalf("child = %q, %v", got, err)
				}
			}
		})
	}
}

// move refuses a tracked repo, so the refusal names another way out.
func TestInstallForce_TrackedRepoInside(t *testing.T) {
	root, upstream := t.TempDir(), t.TempDir()
	writeTree(t, upstream, map[string]string{"SKILL.md": "new"})
	writeTree(t, root, map[string]string{"tools/SKILL.md": "old", "tools/_repo/SKILL.md": "repo"})
	store := NewMetadataStore()
	store.Set("tools", &MetadataEntry{Source: upstream, Type: "local"})
	store.Set("tools/_repo", &MetadataEntry{Source: "o/repo", Tracked: true, Group: "tools"})
	if err := store.Save(root); err != nil {
		t.Fatal(err)
	}
	src := &Source{Type: SourceTypeLocalPath, Path: upstream, Raw: upstream, Name: "tools"}
	_, err := Install(src, filepath.Join(root, "tools"), InstallOptions{SourceDir: root, Force: true})
	if err == nil || !strings.Contains(err.Error(), "uninstall it") || strings.Contains(err.Error(), "skillshare move") {
		t.Fatalf("error = %v, want uninstall instructions", err)
	}
}
