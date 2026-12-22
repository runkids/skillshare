package sync

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/resource"
)

func TestLeaveSymlinkMode(t *testing.T) {
	for _, mode := range []string{"merge", "copy"} {
		for _, kind := range []string{"agents", "extras"} {
			t.Run(kind+"/"+mode, func(t *testing.T) {
				src, tgt := setupExtrasTest(t, map[string]string{"top.md": "top", "team/guide.md": "guide", "team/draft.md": "draft"})
				root := filepath.Dir(src)
				if err := os.Remove(tgt); err != nil {
					t.Fatal(err)
				}
				dirLink(t, tgt, src)
				name := "guide.md"
				if kind == "agents" {
					name = "team__guide.md"
				}
				for _, dry := range []bool{true, false} {
					if kind == "agents" {
						agents := []resource.DiscoveredResource{{FlatName: "top.md", AbsPath: filepath.Join(src, "top.md")}, {FlatName: name, AbsPath: filepath.Join(src, "team/guide.md")}}
						r, err := SyncAgents(agents, src, tgt, mode, dry, false, root)
						if err != nil || len(r.Linked) != 2 {
							t.Errorf("dry=%v: %+v, %v", dry, r, err)
						}
					} else {
						target := config.ExtraTargetConfig{Flatten: true, Exclude: []string{"draft*"}}
						r, err := syncExtraDir(src, tgt, mode, target, nil, ExtraSyncOptions{DryRun: dry, ProjectRoot: root})
						if err != nil || r.Synced != 2 || len(r.Errors) > 0 {
							t.Errorf("dry=%v: %+v, %v", dry, r, err)
						}
					}
					if LinksTo(tgt, src) != dry {
						t.Fatalf("unexpected target link state, dry=%v", dry)
					}
					if entries, err := os.ReadDir(src); err != nil || len(entries) != 2 {
						t.Fatalf("source changed: %v, %v", entries, err)
					}
				}
				for _, file := range []string{"draft.md", "team"} {
					if _, err := os.Lstat(filepath.Join(tgt, file)); !os.IsNotExist(err) {
						t.Errorf("unexpected %s: %v", file, err)
					}
				}
				out := filepath.Join(tgt, name)
				if data, err := os.ReadFile(out); err != nil || string(data) != "guide" {
					t.Fatalf("output: %q, %v", data, err)
				}
				if LinksTo(out, filepath.Join(src, "team/guide.md")) != (mode == "merge" && canCreateFileLink()) {
					t.Error("wrong output mode")
				}
			})
		}
	}
}

func TestLeaveSymlinkModeForce(t *testing.T) {
	for _, mode := range []string{"merge", "copy"} {
		for _, kind := range []string{"agents", "extras"} {
			t.Run(kind+"/"+mode, func(t *testing.T) {
				src, _ := setupExtrasTest(t, map[string]string{"top.md": "top"})
				tgt := filepath.Join(filepath.Dir(src), "target")
				dirLink(t, tgt, src)
				file := filepath.Join(src, "top.md")
				if kind == "agents" {
					agents := []resource.DiscoveredResource{{FlatName: "top.md", AbsPath: file}}
					if _, err := SyncAgents(agents, src, tgt, mode, false, true); err != nil {
						t.Fatal(err)
					}
				} else {
					r, err := syncExtraDir(src, tgt, mode, config.ExtraTargetConfig{}, nil, ExtraSyncOptions{Force: true})
					if err != nil || len(r.Errors) > 0 {
						t.Fatalf("sync: %+v, %v", r, err)
					}
				}
				if info, err := os.Lstat(file); err != nil || !info.Mode().IsRegular() {
					t.Fatalf("expected regular source file: %v, %v", info, err)
				}
				if data, err := os.ReadFile(file); err != nil || string(data) != "top" {
					t.Fatalf("source: %q, %v", data, err)
				}
			})
		}
	}
}

func TestLeaveSymlinkModeUnrelatedLink(t *testing.T) {
	src, other := setupExtrasTest(t, map[string]string{"guide.md": "guide"})
	tgt := filepath.Join(filepath.Dir(src), "target")
	dirLink(t, tgt, other)
	agents := []resource.DiscoveredResource{{FlatName: "guide.md", AbsPath: filepath.Join(src, "guide.md")}}
	if _, err := SyncAgents(agents, src, tgt, "copy", false, false); err != nil {
		t.Fatal(err)
	}
	if _, err := syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{}); err != nil {
		t.Fatal(err)
	}
	if !LinksTo(tgt, other) {
		t.Fatal("unrelated link replaced")
	}
}

func TestLeaveSymlinkModeExtraTransform(t *testing.T) {
	src, tgt, spec := transformFixture(t)
	spec.OutputExt = "md"
	if err := os.Remove(tgt); err != nil {
		t.Fatal(err)
	}
	dirLink(t, tgt, src)
	for _, dry := range []bool{true, false} {
		r, err := syncExtraDir(src, tgt, "copy", config.ExtraTargetConfig{}, spec, ExtraSyncOptions{DryRun: dry})
		if err != nil || r.Synced != 1 || len(r.Errors) != 0 || LinksTo(tgt, src) != dry {
			t.Fatalf("dry=%v: %+v, %v", dry, r, err)
		}
	}
	if _, err := os.Lstat(filepath.Join(src, ManifestFile)); !os.IsNotExist(err) {
		t.Fatalf("unexpected source manifest: %v", err)
	}
}

func TestRunAgentSync_LeaveSymlinkModePruning(t *testing.T) {
	for _, mode := range []string{"merge", "copy"} {
		t.Run(mode, func(t *testing.T) {
			src, tgt, spec := transformFixture(t)
			if err := os.Remove(tgt); err != nil {
				t.Fatal(err)
			}
			dirLink(t, tgt, src)
			opts := AgentRunOptions{Source: src, ResolveExtension: noExtension}
			if mode == "merge" {
				if err := os.Symlink(filepath.Join(src, "missing.md"), filepath.Join(src, "old.md")); err != nil {
					t.Fatal(err)
				}
			} else {
				opts.ResolveExtension = func(string) (*ExtensionSpec, error) { return spec, nil }
			}
			agents := []resource.DiscoveredResource{{FlatName: "a.md", RelPath: "a.md", AbsPath: filepath.Join(src, "a.md")}}
			targets := []AgentTarget{{Name: "claude", Path: tgt, Config: config.ResourceTargetConfig{Mode: mode}}}
			run := func(dry bool) []string {
				t.Helper()
				opts.DryRun = dry
				r := RunAgentSync(targets, agents, opts)[0]
				if !r.Synced || r.Err != nil || r.SyncErr != nil || r.PruneErr != nil {
					t.Fatalf("dry=%v: %+v", dry, r)
				}
				return r.Pruned
			}
			if preview, actual := run(true), run(false); !slices.Equal(preview, actual) || len(actual) != 0 {
				t.Fatalf("preview pruned %v, sync pruned %v", preview, actual)
			}
		})
	}
}

func TestLeaveSymlinkModeSourceUsesTarget(t *testing.T) {
	for _, layout := range []struct {
		name            string
		alias, indirect bool
	}{
		{name: "same path"},
		{name: "source links to target", indirect: true},
		{name: "same link through alias", alias: true},
		{name: "source links to target through alias", alias: true, indirect: true},
	} {
		t.Run(layout.name, func(t *testing.T) {
			real, _, _ := transformFixture(t)
			tgt := filepath.Join(filepath.Dir(real), "target")
			dirLink(t, tgt, real)
			src := tgt
			if layout.alias {
				alias := filepath.Join(t.TempDir(), "alias")
				dirLink(t, alias, filepath.Dir(tgt))
				src = filepath.Join(alias, filepath.Base(tgt))
			}
			if layout.indirect {
				dest := src
				src = filepath.Join(filepath.Dir(real), "source")
				dirLink(t, src, dest)
			}
			for _, dry := range []bool{true, false} {
				empty, err := preparePerFileTarget(src, tgt, dry)
				if err != nil || empty || !LinksTo(tgt, real) {
					t.Errorf("dry=%v: empty=%v, err=%v, target preserved=%v", dry, empty, err, LinksTo(tgt, real))
				}
			}
		})
	}
}

func TestLeaveSymlinkModeDryRun(t *testing.T) {
	src, tgt, spec := transformFixture(t)
	if err := os.Remove(tgt); err != nil {
		t.Fatal(err)
	}
	dirLink(t, tgt, src)
	const warning = "would replace the folder link with a real folder"
	exclude := []string{"a*"}
	agents := []resource.DiscoveredResource{{FlatName: "a.md", RelPath: "a.md", AbsPath: filepath.Join(src, "a.md")}}
	opts := AgentRunOptions{Source: src, DryRun: true, ResolveExtension: noExtension}
	for _, mode := range []string{"copy", "merge", "symlink"} {
		target := AgentTarget{Name: "claude", Path: tgt, Config: config.ResourceTargetConfig{Mode: mode, Exclude: exclude}}
		r := RunAgentSync([]AgentTarget{target}, agents, opts)[0]
		if !r.Synced || r.SyncErr != nil || (mode != "symlink" && len(r.Linked) != 0) || slices.Contains(r.Warnings, "claude: agents "+warning) != (mode != "symlink") {
			t.Errorf("agents %s: %+v", mode, r)
		}
	}
	for _, ext := range []*ExtensionSpec{nil, spec} {
		r, err := syncExtraDir(src, tgt, "copy", config.ExtraTargetConfig{Exclude: exclude}, ext, ExtraSyncOptions{DryRun: true})
		if err != nil || r.Synced != 0 || !slices.Contains(r.Warnings, warning) {
			t.Errorf("extras transform=%v: %+v, %v", ext != nil, r, err)
		}
	}
	if !LinksTo(tgt, src) {
		t.Fatal("dry run replaced the folder link")
	}
}
