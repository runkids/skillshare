package sync

import (
	"os"
	"path/filepath"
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
				if err := CreateSymlink(tgt, src, root); err != nil {
					t.Fatal(err)
				}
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

func TestLeaveSymlinkModeUnrelatedLink(t *testing.T) {
	src, other := setupExtrasTest(t, map[string]string{"guide.md": "guide"})
	tgt := filepath.Join(filepath.Dir(src), "target")
	if err := CreateSymlink(tgt, other, ""); err != nil {
		t.Fatal(err)
	}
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
	src, _ := setupExtrasTest(t, map[string]string{"guide.md": "guide"})
	root := filepath.Dir(src)
	tgt := filepath.Join(root, "target")
	if err := CreateSymlink(tgt, src, ""); err != nil {
		t.Fatal(err)
	}
	spec := &ExtensionSpec{Run: []string{"cat"}, Dir: root, Name: "id", OutputExt: "md"}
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
