package sync

import (
	"os"
	"path/filepath"
	"testing"

	"skillshare/internal/config"
)

// foreignLink puts a link to a file outside the source at the name the source's
// a.md syncs to, and returns both paths.
func foreignLink(t *testing.T, tgtDir, content string) (link, own string) {
	t.Helper()
	own = filepath.Join(t.TempDir(), "own.md")
	if err := os.WriteFile(own, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	link = filepath.Join(tgtDir, "a.md")
	if err := os.Symlink(own, link); err != nil {
		t.Skipf("file links unavailable: %v", err)
	}
	return link, own
}

func leadsTo(t *testing.T, link, want string) {
	t.Helper()
	if got, err := os.Readlink(link); err != nil || got != want {
		t.Errorf("%s leads to %q (%v), want %q", link, got, err, want)
	}
}

func eachExtraWriter(t *testing.T, run func(t *testing.T, mode string, spec *ExtensionSpec)) {
	for name, tt := range map[string]struct {
		mode string
		spec *ExtensionSpec
	}{
		"merge":     {"merge", nil},
		"copy":      {"copy", nil},
		"extension": {"copy", &ExtensionSpec{Name: "cat", Run: []string{"cat"}}},
	} {
		t.Run(name, func(t *testing.T) {
			run(t, tt.mode, tt.spec)
		})
	}
}

func TestSyncExtra_KeepsALinkThatLeadsElsewhere(t *testing.T) {
	eachExtraWriter(t, func(t *testing.T, mode string, spec *ExtensionSpec) {
		for _, dryRun := range []bool{true, false} {
			src, tgt := setupExtrasTest(t, map[string]string{"a.md": "source"})
			link, own := foreignLink(t, tgt, "mine")

			res, err := syncExtraDir(src, tgt, mode, config.ExtraTargetConfig{}, spec, ExtraSyncOptions{DryRun: dryRun})
			if err != nil {
				t.Fatal(err)
			}
			if res.Skipped != 1 || res.Synced != 0 {
				t.Errorf("dry run %v: Skipped=%d Synced=%d, want 1/0", dryRun, res.Skipped, res.Synced)
			}
			leadsTo(t, link, own)
		}
	})
}

func TestSyncExtra_ForceReplacesTheLinkButNotItsFile(t *testing.T) {
	eachExtraWriter(t, func(t *testing.T, mode string, spec *ExtensionSpec) {
		src, tgt := setupExtrasTest(t, map[string]string{"a.md": "source"})
		link, own := foreignLink(t, tgt, "mine")

		res, err := syncExtraDir(src, tgt, mode, config.ExtraTargetConfig{}, spec, ExtraSyncOptions{Force: true})
		if err != nil || res.Synced != 1 {
			t.Fatalf("result %+v, err %v", res, err)
		}
		if got, _ := os.ReadFile(link); string(got) != "source" {
			t.Errorf("target reads %q, want the source's content", got)
		}
		if got, _ := os.ReadFile(own); string(got) != "mine" {
			t.Errorf("the file the link led to reads %q", got)
		}
		if got := driftBackups(t, link); len(got) != 1 || got[0] != "symlink: "+own+"\n" {
			t.Errorf("backups = %q, want the replaced link", got)
		}
	})
}

func TestSyncExtra_ReplacesABrokenLink(t *testing.T) {
	eachExtraWriter(t, func(t *testing.T, mode string, spec *ExtensionSpec) {
		src, tgt := setupExtrasTest(t, map[string]string{"a.md": "source"})
		link, own := foreignLink(t, tgt, "mine")
		os.Remove(own)

		if _, err := syncExtraDir(src, tgt, mode, config.ExtraTargetConfig{}, spec, ExtraSyncOptions{}); err != nil {
			t.Fatal(err)
		}
		if got, _ := os.ReadFile(link); string(got) != "source" {
			t.Errorf("target reads %q, want the source's content", got)
		}
	})
}

// The source's a.md is itself a link, and the target links to the same file.
// That link can be the user's, so merge mode leaves it and calls it synced.
func TestSyncExtra_MergeLeavesALinkToTheFileTheSourceLinksTo(t *testing.T) {
	src, tgt := setupExtrasTest(t, nil)
	link, own := foreignLink(t, tgt, "shared")
	if err := os.Symlink(own, filepath.Join(src, "a.md")); err != nil {
		t.Fatal(err)
	}

	res, err := syncExtraDir(src, tgt, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{})
	if err != nil || res.Synced != 1 || res.Skipped != 0 {
		t.Fatalf("result %+v, err %v", res, err)
	}
	leadsTo(t, link, own)
	if got := CheckSyncStatus([]string{"a.md"}, src, tgt, "merge", false, nil); got != "synced" {
		t.Errorf("status = %q, want synced", got)
	}
}

// A link with the source's content is still the user's, so removing a copy
// target must not take it for a copy.
func TestManagedExtraTargetFiles_LeavesOutALinkThatLeadsElsewhere(t *testing.T) {
	src, tgt := setupExtrasTest(t, map[string]string{"a.md": "same"})
	foreignLink(t, tgt, "same")

	managed, changed, err := ManagedExtraTargetFiles(config.ExtraTargetConfig{Mode: "copy"}, src, tgt, "")
	if err != nil {
		t.Fatal(err)
	}
	if managed["a.md"] || len(changed) != 1 {
		t.Errorf("managed %v, changed %v; want the link in changed", managed, changed)
	}
}
