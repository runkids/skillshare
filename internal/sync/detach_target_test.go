package sync

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"

	"skillshare/internal/config"
)

func TestDetachSkillsTarget_DryRun(t *testing.T) {
	for _, mode := range []string{"whole-folder", "merge", "copy"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			source := filepath.Join(root, "source")
			target := filepath.Join(root, "tool", "skills")
			writeDetachFile(t, filepath.Join(source, "alpha", "SKILL.md"), "source")
			writeDetachFile(t, filepath.Join(root, "tool", "agents", "helper.md"), "agent")
			want := DetachReport{Removed: []string{target}}
			if mode == "whole-folder" {
				if err := os.Symlink(source, target); err != nil {
					t.Fatal(err)
				}
			} else {
				manifest := filepath.Join(target, ManifestFile)
				alpha := filepath.Join(target, "alpha")
				local := filepath.Join(target, "notes.txt")
				writeDetachFile(t, manifest, "manifest")
				writeDetachFile(t, local, "local")
				want = DetachReport{Removed: []string{manifest}, Retained: []string{local}}
				if mode == "merge" {
					external := filepath.Join(target, "external")
					outside := filepath.Join(root, "source-other", "alpha")
					writeDetachFile(t, filepath.Join(outside, "SKILL.md"), "external")
					if err := os.Symlink(outside, external); err != nil {
						t.Fatal(err)
					}
					want.Retained = []string{external, local}
					if err := os.Symlink(filepath.Join(source, "alpha"), alpha); err != nil {
						t.Fatal(err)
					}
					missing := filepath.Join(target, "missing")
					if err := os.Symlink(filepath.Join(source, "missing"), missing); err != nil {
						t.Fatal(err)
					}
					want.Removed = append(want.Removed, alpha, missing)
					want.CopiedBack = []string{alpha}
				} else {
					writeDetachFile(t, filepath.Join(alpha, "SKILL.md"), "edited copy")
					want.Retained = []string{alpha, local}
				}
			}
			before := snapshotDetachTree(t, root)
			preview, err := DetachSkillsTarget(target, DetachOptions{Source: source, DryRun: true})
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(preview, want) {
				t.Errorf("preview = %+v, want %+v", preview, want)
			}
			if after := snapshotDetachTree(t, root); !reflect.DeepEqual(before, after) {
				t.Errorf("dry-run changed source/target/agents tree: before=%v after=%v", before, after)
			}
			applied, err := DetachSkillsTarget(target, DetachOptions{Source: source})
			if err != nil || !reflect.DeepEqual(applied, preview) {
				t.Errorf("apply = %+v, %v; want preview %+v", applied, err, preview)
			}
		})
	}
}

func TestDetachSkillsTarget_CopyFailureKeepsLinks(t *testing.T) {
	root := t.TempDir()
	source, target := filepath.Join(root, "source"), filepath.Join(root, "target")
	writeDetachFile(t, filepath.Join(source, "alpha", "SKILL.md"), "source")
	writeDetachFile(t, filepath.Join(target, ManifestFile), "manifest")
	// Existing copy behavior fails when it tries to open a dangling nested link.
	if err := os.Symlink(filepath.Join(root, "missing"), filepath.Join(source, "alpha", "broken")); err != nil {
		t.Fatal(err)
	}
	alpha := filepath.Join(target, "alpha")
	if err := os.Symlink(filepath.Join(source, "alpha"), alpha); err != nil {
		t.Fatal(err)
	}
	writeDetachFile(t, filepath.Join(source, "aaa", "SKILL.md"), "first")
	if err := os.Symlink(filepath.Join(source, "aaa"), filepath.Join(target, "aaa")); err != nil {
		t.Fatal(err)
	}
	before := snapshotDetachTree(t, root)
	report, err := DetachSkillsTarget(target, DetachOptions{Source: source})
	if err == nil {
		t.Fatal("expected copy failure")
	}
	if !reflect.DeepEqual(report, DetachReport{}) {
		t.Errorf("unexpected completed work: %+v", report)
	}
	after := snapshotDetachTree(t, root)
	// Creating and cleaning up the staging directory changes the target mtime.
	delete(before, target)
	delete(after, target)
	if !reflect.DeepEqual(before, after) {
		t.Errorf("copy failure changed tree: %v", after)
	}
}

// The source entry is a symlink to a directory. Copying it has to follow the
// link: opening the link itself fails with "is a directory".
func TestDetachSkillsTarget_FollowsLinkedSourceDirectory(t *testing.T) {
	root := t.TempDir()
	real := filepath.Join(root, "real", "ego-browser")
	writeDetachFile(t, filepath.Join(real, "SKILL.md"), "notes")
	source := filepath.Join(root, "source")
	linked := filepath.Join(source, "ego-browser")
	if err := os.MkdirAll(source, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, linked); err != nil {
		t.Skipf("symlinks not supported: %v", err)
	}
	target := filepath.Join(root, "target")
	entry := filepath.Join(target, "ego-browser")
	if err := os.Symlink(linked, entry); err != nil {
		t.Fatal(err)
	}

	report, err := DetachSkillsTarget(target, DetachOptions{Source: source})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(entry); err != nil {
		t.Fatalf("copied entry: %v", err)
	}
	if info, err := os.Lstat(filepath.Join(entry, "SKILL.md")); err != nil || info.Mode()&os.ModeSymlink != 0 {
		t.Fatalf("copied SKILL.md = %v, %v; want a regular file", info, err)
	}
	assertDetachContent(t, filepath.Join(entry, "SKILL.md"), "notes")
	if !reflect.DeepEqual(report.CopiedBack, []string{entry}) {
		t.Errorf("copied back = %v, want %v", report.CopiedBack, []string{entry})
	}
	if _, err := os.Lstat(linked); err != nil {
		t.Fatalf("source link removed: %v", err)
	}
}

func TestRestoreFolderLink_MissingSourceRemovesLink(t *testing.T) {
	root := t.TempDir()
	source, target := filepath.Join(root, "source"), filepath.Join(root, "target")
	if err := os.Symlink(source, target); err != nil {
		t.Fatal(err)
	}
	if err := RestoreFolderLink(target, source); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(target); !os.IsNotExist(err) {
		t.Errorf("dangling link still there: %v", err)
	}
}

func TestDetachSkillsTarget_MissingAndPlainFile(t *testing.T) {
	for _, dryRun := range []bool{false, true} {
		t.Run(fmt.Sprintf("dryRun=%v", dryRun), func(t *testing.T) {
			root := t.TempDir()
			opts := DetachOptions{Source: filepath.Join(root, "source"), DryRun: dryRun}
			missing := filepath.Join(root, "missing")
			if report, err := DetachSkillsTarget(missing, opts); err != nil || !reflect.DeepEqual(report, DetachReport{}) {
				t.Fatalf("missing target = %+v, %v", report, err)
			}
			file := filepath.Join(root, "file")
			writeDetachFile(t, file, "local")
			if report, err := DetachSkillsTarget(filepath.Join(file, "skills"), opts); err != nil || !reflect.DeepEqual(report, DetachReport{}) {
				t.Fatalf("target below a file = %+v, %v", report, err)
			}
			report, err := DetachSkillsTarget(file, opts)
			if err != nil || !reflect.DeepEqual(report, DetachReport{Retained: []string{file}}) {
				t.Fatalf("plain file = %+v, %v", report, err)
			}
			assertDetachContent(t, file, "local")
		})
	}
}

func TestDetachSkillsTarget_CleanupFailureReportsCompletedWork(t *testing.T) {
	root := t.TempDir()
	source, target := filepath.Join(root, "source"), filepath.Join(root, "target")
	manifest, local := filepath.Join(target, ManifestFile), filepath.Join(target, "0-local")
	writeDetachFile(t, manifest, "manifest")
	writeDetachFile(t, local, "local")
	for _, name := range []string{"alpha", "beta"} {
		writeDetachFile(t, filepath.Join(source, name, "SKILL.md"), name)
		if err := os.Symlink(filepath.Join(source, name), filepath.Join(target, name)); err != nil {
			t.Fatal(err)
		}
	}
	original := removeTargetPath
	removeTargetPath = func(path string) error {
		if path == filepath.Join(target, "beta") {
			return errors.New("remove denied")
		}
		return original(path)
	}
	t.Cleanup(func() { removeTargetPath = original })
	report, err := DetachSkillsTarget(target, DetachOptions{Source: source})
	if err == nil {
		t.Fatal("expected cleanup failure")
	}
	want := DetachReport{
		Removed:    []string{manifest, filepath.Join(target, "alpha")},
		CopiedBack: []string{filepath.Join(target, "alpha")}, Retained: []string{local},
	}
	if !reflect.DeepEqual(report, want) {
		t.Errorf("completed work = %+v, want %+v", report, want)
	}
	assertDetachContent(t, filepath.Join(target, "alpha", "SKILL.md"), "alpha")
	if info, statErr := os.Lstat(filepath.Join(target, "beta")); statErr != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("failed link should remain: %v", statErr)
	}
}

func snapshotDetachTree(t *testing.T, root string) map[string]string {
	t.Helper()
	result := make(map[string]string)
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		value := fmt.Sprintf("%v/%d", info.Mode(), info.ModTime().UnixNano())
		if info.Mode()&os.ModeSymlink != 0 {
			dest, err := os.Readlink(path)
			if err != nil {
				return err
			}
			value += "/" + dest
		} else if !info.IsDir() {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			value += "/" + string(data)
		}
		result[path] = value
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

// These cases pin target removal's copy-back semantics, which differ from
// turning skills off (DetachSkills).
func TestDetachSkillsTarget_Parity(t *testing.T) {
	for _, mode := range []string{"whole-folder", "merge", "copy"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			source := filepath.Join(root, "source")
			target := filepath.Join(root, "tool", "skills")
			agent := filepath.Join(root, "tool", "agents", "helper.md")
			writeDetachFile(t, filepath.Join(source, "alpha", "nested", "SKILL.md"), "source content")
			writeDetachFile(t, agent, "agent content")
			if mode == "whole-folder" {
				if err := os.Symlink(source, target); err != nil {
					t.Fatal(err)
				}
			} else {
				writeDetachFile(t, filepath.Join(target, ".skillshare-manifest.json"), `{"managed":{"alpha":"symlink"}}`)
				writeDetachFile(t, filepath.Join(target, "local", "SKILL.md"), "local content")
				writeDetachFile(t, filepath.Join(target, "notes.txt"), "local notes")
				if mode == "merge" {
					if err := os.Symlink(filepath.Join(source, "alpha"), filepath.Join(target, "alpha")); err != nil {
						t.Fatal(err)
					}
					// A relative link to a missing source is removed without a copy.
					if err := os.Symlink(filepath.Join("..", "..", "source", "missing"), filepath.Join(target, "missing")); err != nil {
						t.Fatal(err)
					}
					outside := filepath.Join(root, "source-other", "external")
					writeDetachFile(t, filepath.Join(outside, "SKILL.md"), "external content")
					if err := os.Symlink(outside, filepath.Join(target, "external")); err != nil {
						t.Fatal(err)
					}
				} else {
					writeDetachFile(t, filepath.Join(target, "alpha", "nested", "SKILL.md"), "edited copy")
				}
			}

			if _, err := DetachSkillsTarget(target, DetachOptions{Source: source}); err != nil {
				t.Fatal(err)
			}
			assertDetachContent(t, agent, "agent content")
			assertDetachContent(t, filepath.Join(source, "alpha", "nested", "SKILL.md"), "source content")
			if mode == "whole-folder" {
				assertDetachAbsent(t, target)
				return
			}
			assertDetachAbsent(t, filepath.Join(target, ".skillshare-manifest.json"))
			assertDetachContent(t, filepath.Join(target, "local", "SKILL.md"), "local content")
			assertDetachContent(t, filepath.Join(target, "notes.txt"), "local notes")
			want := "edited copy"
			if mode == "merge" {
				want = "source content"
				assertDetachAbsent(t, filepath.Join(target, "missing"))
				if info, err := os.Lstat(filepath.Join(target, "external")); err != nil || info.Mode()&os.ModeSymlink == 0 {
					t.Fatalf("external link changed: %v", err)
				}
			}
			assertDetachContent(t, filepath.Join(target, "alpha", "nested", "SKILL.md"), want)
			if info, err := os.Lstat(filepath.Join(target, "alpha")); err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
				t.Fatalf("alpha should be a real directory: %v", err)
			}
		})
	}
}

func writeDetachFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func assertDetachContent(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || string(got) != want {
		t.Fatalf("%s: got %q, %v; want %q", path, got, err, want)
	}
}

func assertDetachAbsent(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("%s should be absent, got %v", path, err)
	}
}

// Another tool's link stays; what sync wrote through it goes, as in a plain
// folder: the manifest, and each skill link replaced by a copy.
func TestDetachSkillsTarget_ExternalRootLinkCleanedThrough(t *testing.T) {
	root := t.TempDir()
	source, other, target := filepath.Join(root, "source"), filepath.Join(root, "other"), filepath.Join(root, "target")
	writeDetachFile(t, filepath.Join(source, "alpha", "SKILL.md"), "source")
	writeDetachFile(t, filepath.Join(other, ManifestFile), "manifest")
	if err := os.Symlink(filepath.Join(source, "alpha"), filepath.Join(other, "alpha")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := os.Symlink(other, target); err != nil {
		t.Fatal(err)
	}

	report, err := DetachSkillsTarget(target, DetachOptions{Source: source})
	if err != nil {
		t.Fatal(err)
	}
	alpha := filepath.Join(target, "alpha")
	want := DetachReport{Removed: []string{filepath.Join(target, ManifestFile), alpha}, CopiedBack: []string{alpha}}
	if !reflect.DeepEqual(report, want) {
		t.Errorf("report = %+v, want %+v", report, want)
	}
	if info, err := os.Lstat(target); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("the target link should stay: %v", err)
	}
	if info, err := os.Lstat(filepath.Join(other, "alpha")); err != nil || !info.IsDir() {
		t.Errorf("alpha should be a copy behind the link: %v", err)
	}
}

func TestUnavailableSources(t *testing.T) {
	root := t.TempDir()
	source, target := filepath.Join(root, "source"), filepath.Join(root, "target")
	writeDetachFile(t, filepath.Join(source, "alpha", "SKILL.md"), "alpha")
	writeDetachFile(t, filepath.Join(target, "mine", "SKILL.md"), "mine")
	link := func(dest, path string) {
		t.Helper()
		if err := os.Symlink(dest, path); err != nil {
			t.Fatal(err)
		}
	}
	link(filepath.Join(source, "alpha"), filepath.Join(target, "alpha"))
	link(filepath.Join(source, "deleted"), filepath.Join(target, "deleted"))
	link(filepath.Join(root, "elsewhere"), filepath.Join(target, "elsewhere"))
	writeDetachFile(t, filepath.Join(root, "drive", "kept", "SKILL.md"), "kept")
	link(filepath.Join(root, "drive"), filepath.Join(source, "_drive"))
	link(filepath.Join(source, "_drive", "deleted"), filepath.Join(target, "_drive__deleted"))
	if got := UnavailableSources(target, source); len(got) != 0 {
		t.Errorf("a deleted skill or another tool's link counted: %v", got)
	}

	for _, drive := range []string{"_one", "_two"} {
		link(filepath.Join(root, "unmounted", drive), filepath.Join(source, drive))
		link(filepath.Join(source, drive, "a"), filepath.Join(target, drive+"__a"))
		link(filepath.Join(source, drive, "b"), filepath.Join(target, drive+"__b"))
	}
	want := []string{filepath.Join(source, "_one"), filepath.Join(source, "_two")}
	if got := UnavailableSources(target, source); !slices.Equal(got, want) {
		t.Errorf("linked folders: got %v, want %v", got, want)
	}

	if err := os.Rename(source, source+"-unmounted"); err != nil {
		t.Fatal(err)
	}
	if got := UnavailableSources(target, source); !slices.Equal(got, []string{source}) {
		t.Errorf("missing source: got %v", got)
	}
}

// A linked folder that is there but cannot be read fails the copy, which removes
// nothing; reporting it as missing would suggest a force that fails as well.
// The mount point of a drive that is not connected can stay behind as an empty
// folder. Without the drive's skills it counts as missing, and is not copied.
func TestUnavailableSources_EmptyLinkedFolder(t *testing.T) {
	for _, mode := range []string{"merge", "symlink"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			source, target, drive := filepath.Join(root, "source"), filepath.Join(root, "target"), filepath.Join(root, "drive")
			linked := filepath.Join(source, "_drive")
			writeDetachFile(t, filepath.Join(source, "alpha", "SKILL.md"), "alpha")
			writeDetachFile(t, filepath.Join(root, "notes.md"), "notes")
			links := map[string]string{linked: drive, filepath.Join(source, "notes.md"): filepath.Join(root, "notes.md"), target: source}
			if mode == "merge" {
				delete(links, target)
				if err := os.Mkdir(target, 0755); err != nil {
					t.Fatal(err)
				}
				links[filepath.Join(target, "alpha")] = filepath.Join(source, "alpha")
				links[filepath.Join(target, "_drive")] = linked
			}
			if err := os.Mkdir(drive, 0755); err != nil {
				t.Fatal(err)
			}
			for path, dest := range links {
				if err := os.Symlink(dest, path); err != nil {
					t.Fatal(err)
				}
			}

			if got := UnavailableSources(target, source); !slices.Equal(got, []string{linked}) {
				t.Errorf("got %v, want the empty folder", got)
			}
			var err error
			if mode == "symlink" {
				err = RestoreFolderLink(target, source)
			} else {
				_, err = DetachSkillsTarget(target, DetachOptions{Source: source})
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err := os.Lstat(filepath.Join(target, "_drive")); !os.IsNotExist(err) {
				t.Errorf("the empty folder was copied: %v", err)
			}
			if got, _ := os.ReadFile(filepath.Join(target, "alpha", "SKILL.md")); string(got) != "alpha" {
				t.Errorf("alpha was not copied back: %q", got)
			}
		})
	}
}

// A drive can also be mounted on an ordinary folder in the source.
func TestUnavailableSources_EmptyFolder(t *testing.T) {
	for _, mode := range []string{"merge", "symlink"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			source, target, mount := filepath.Join(root, "source"), filepath.Join(root, "target"), filepath.Join(root, "source", "nas")
			writeDetachFile(t, filepath.Join(source, "alpha", "SKILL.md"), "alpha")
			if err := os.Mkdir(mount, 0755); err != nil {
				t.Fatal(err)
			}
			if mode == "symlink" {
				if err := os.Symlink(source, target); err != nil {
					t.Fatal(err)
				}
			} else if err := errors.Join(os.Mkdir(target, 0755), os.Symlink(filepath.Join(mount, "one"), filepath.Join(target, "nas__one"))); err != nil {
				t.Fatal(err)
			}
			if got := UnavailableSources(target, source); !slices.Equal(got, []string{mount}) {
				t.Errorf("got %v, want the empty folder", got)
			}
		})
	}
}

func TestIsUnusedSource(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "app", ".skillshare", "skills")
	global := filepath.Join(root, "skillshare", "skills")
	for _, dir := range []string{project, global} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	projectConfig := filepath.Join(filepath.Dir(project), "config.yaml")
	writeDetachFile(t, projectConfig, "targets:\n  - claude\n")
	writeDetachFile(t, filepath.Join(filepath.Dir(global), "config.yaml"), "source: "+global+"\n")
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(filepath.Dir(global), "config.yaml"))
	if !isUnusedSource(project + string(filepath.Separator)) {
		t.Error("a new project's source counts as a missing drive")
	}
	if isUnusedSource(global) {
		t.Error("an empty global source counts as unused")
	}
	writeDetachFile(t, projectConfig, "targets:\n  - claude\nskills:\n  - name: alpha\n    source: github.com/user/repo\n")
	if isUnusedSource(project) {
		t.Error("a project that lists skills has an unused source")
	}
}

func TestUnavailableSources_UnreadableLinkedFolder(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs folder permissions")
	}
	root := t.TempDir()
	source, target, linked := filepath.Join(root, "source"), filepath.Join(root, "target"), filepath.Join(root, "linked")
	for _, dir := range []string{source, target, linked} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(target, "_linked")
	if err := errors.Join(os.Symlink(linked, filepath.Join(source, "_linked")), os.Symlink(filepath.Join(source, "_linked"), link), os.Chmod(linked, 0)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(linked, 0755) })

	if got := UnavailableSources(target, source); len(got) != 0 {
		t.Errorf("an unreadable folder counted as missing: %v", got)
	}
	if _, err := DetachSkillsTarget(target, DetachOptions{Source: source}); err == nil {
		t.Error("want the failed copy")
	}
	if _, err := os.Readlink(link); err != nil {
		t.Errorf("the link is gone: %v", err)
	}
}

func TestDetachAgentsTarget_Links(t *testing.T) {
	external := filepath.Join(t.TempDir(), "personal.md")
	writeDetachFile(t, external, "personal")
	for _, tc := range []struct {
		name, dest string
		keep       bool
	}{
		{"gone.md", "../source/gone.md", false},
		{"team__nested.MD", "../source/team/nested.MD", false},
		{"alias.md", "../real.md", true},
		{"alias.md", "../source/alias.md", false},
		{"personal.md", external, true},
		{"mine.md", "reviewer.md", true},
		{"mine.md", "../source/reviewer.md", true},
		{"mine.txt", "../source/mine.txt", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			source, target := filepath.Join(root, "source"), filepath.Join(root, "agents")
			for _, name := range []string{"source/team/nested.MD", "source/reviewer.md", "source/mine.txt", "real.md"} {
				writeDetachFile(t, filepath.Join(root, name), "original")
			}
			mustLink(t, "../real.md", filepath.Join(source, "alias.md"))
			mustLink(t, external, filepath.Join(source, "personal.md"))
			mustLink(t, "../source/reviewer.md", filepath.Join(target, "reviewer.md"))
			manifest := filepath.Join(target, ManifestFile)
			writeDetachFile(t, manifest, `{"managed":{"alpha":"checksum"}}`)
			link := filepath.Join(target, tc.name)
			mustLink(t, tc.dest, link)
			detachAgentsNow(t, target, source)
			assertDetachContent(t, manifest, `{"managed":{"alpha":"checksum"}}`)
			if tc.keep {
				if got, err := os.Readlink(link); err != nil || got != filepath.FromSlash(tc.dest) {
					t.Fatalf("user link: %q, %v", got, err)
				}
			} else if tc.name == "gone.md" {
				assertDetachAbsent(t, link)
			} else {
				if _, err := os.Readlink(link); err == nil {
					t.Fatal("agent still linked")
				}
				assertDetachContent(t, link, "original")
				if info, err := os.Stat(link); err != nil || info.Mode().Perm()&0111 != 0 {
					t.Fatalf("expected non-executable agent, got %v, %v", info, err)
				}
			}
		})
	}
}

// Nothing changes until Apply, so a removal that fails leaves the links as they were.
func TestPrepareAgentDetach_WaitsForApply(t *testing.T) {
	for _, mode := range []string{"per file", "folder"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			source, target := filepath.Join(root, "source"), filepath.Join(root, "tool", "agents")
			writeDetachFile(t, filepath.Join(source, "reviewer.md"), "original")
			links := map[string]string{target: source}
			if mode == "per file" {
				links = map[string]string{
					filepath.Join(target, "reviewer.md"): filepath.Join("..", "..", "source", "reviewer.md"),
					filepath.Join(target, "gone.md"):     filepath.Join(source, "gone.md"),
				}
			}
			for link, dest := range links {
				mustLink(t, dest, link)
			}
			assertLinks := func() {
				t.Helper()
				for link, dest := range links {
					if got, err := os.Readlink(link); err != nil || got != dest {
						t.Fatalf("link %s = %q, %v; want %q", link, got, err, dest)
					}
				}
			}
			opts := DetachOptions{Source: source}
			dropped, err := PrepareAgentDetach(target, opts)
			if err != nil {
				t.Fatal(err)
			}
			assertLinks()
			dropped.Discard()
			assertLinks()

			// Two targets naming one folder each prepare it.
			first, err := PrepareAgentDetach(target, opts)
			if err != nil {
				t.Fatal(err)
			}
			second, err := PrepareAgentDetach(target, opts)
			if err != nil {
				t.Fatal(err)
			}
			for _, d := range []*AgentDetach{first, second} {
				changed, err := d.Apply()
				if err != nil || changed != (d == first) {
					t.Fatalf("apply = %v, %v", changed, err)
				}
				d.Discard()
			}
			assertDetachContent(t, filepath.Join(target, "reviewer.md"), "original")
			assertDetachAbsent(t, filepath.Join(target, "gone.md"))
			for _, dir := range []string{target, filepath.Dir(target)} {
				if left, _ := filepath.Glob(filepath.Join(dir, ".agents-*")); len(left) > 0 {
					t.Fatalf("staging left behind: %v", left)
				}
			}
		})
	}
}

func detachAgentsNow(t *testing.T, target, source string) {
	t.Helper()
	d, err := PrepareAgentDetach(target, DetachOptions{Source: source})
	if err != nil {
		t.Fatal(err)
	}
	defer d.Discard()
	if _, err := d.Apply(); err != nil {
		t.Fatal(err)
	}
}

func TestAgentsFolderKeptBySource(t *testing.T) {
	for _, layout := range []string{"same link", "real folder"} {
		t.Run(layout, func(t *testing.T) {
			real := t.TempDir()
			target, source := filepath.Join(t.TempDir(), "agents"), filepath.Join(t.TempDir(), "source")
			if layout == "real folder" {
				target = real
			} else {
				mustLink(t, real, target)
			}
			if layout == "same link" {
				source = target
			} else {
				mustLink(t, target, source)
			}
			targets := map[string]config.TargetConfig{"claude": {Agents: &config.ResourceTargetConfig{Path: target}}}
			if _, keeper := AgentsFolderKeptBy(targets, "claude", nil, source, false); keeper != "the agents source" {
				t.Fatalf("keeper = %q", keeper)
			}
		})
	}
}

func TestDetachAgentsTarget_SkipsGit(t *testing.T) {
	source := t.TempDir()
	target := filepath.Join(t.TempDir(), "agents")
	writeDetachFile(t, filepath.Join(source, ".git", "config"), "local")
	writeDetachFile(t, filepath.Join(source, "reviewer.md"), "original")
	mustLink(t, source, target)
	detachAgentsNow(t, target, source)
	assertDetachAbsent(t, filepath.Join(target, ".git"))
	assertDetachContent(t, filepath.Join(target, "reviewer.md"), "original")
}

func TestAgentDetachOfflineSource(t *testing.T) {
	for _, whole := range []bool{true, false} {
		root := t.TempDir()
		source, target := filepath.Join(root, "offline"), filepath.Join(root, "agents")
		link, dest := target, source
		if !whole {
			link, dest = filepath.Join(target, "writer.md"), filepath.Join(source, "writer.md")
		}
		mustLink(t, dest, link)
		for _, dry := range []bool{true, false} {
			if d, err := PrepareAgentDetach(target, DetachOptions{Source: source, DryRun: dry}); err == nil {
				d.Discard()
				t.Fatal("accepted unavailable agent source")
			}
		}
		if _, err := os.Readlink(link); err != nil {
			t.Fatal(err)
		}
		d, err := PrepareAgentDetach(target, DetachOptions{Source: source, Force: true})
		if err != nil {
			t.Fatal(err)
		}
		defer d.Discard()
		if _, err = d.Apply(); err != nil {
			t.Fatal(err)
		}
		assertDetachAbsent(t, link)
	}
}

func TestAgentsFolderKeptByParentAlias(t *testing.T) {
	root, source := t.TempDir(), t.TempDir()
	path := filepath.Join(root, "agents")
	alias := filepath.Join(t.TempDir(), "alias")
	mustLink(t, source, path)
	mustLink(t, root, alias)
	targets := map[string]config.TargetConfig{
		"first":  {Agents: &config.ResourceTargetConfig{Path: path}},
		"second": {Agents: &config.ResourceTargetConfig{Path: filepath.Join(alias, "agents")}},
	}
	if _, keeper := AgentsFolderKeptBy(targets, "first", nil, source, false); keeper != "second" {
		t.Fatalf("same link via parent alias: %q", keeper)
	}
	targets["second"].Agents.Path = filepath.Join(root, "different")
	mustLink(t, source, targets["second"].Agents.Path)
	if _, keeper := AgentsFolderKeptBy(targets, "first", nil, source, false); keeper != "" {
		t.Fatalf("separate links: %q", keeper)
	}
}
