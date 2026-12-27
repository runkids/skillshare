package sync

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/resource"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/utils"
)

// Restore writes where another tool's link leads, even before that directory
// exists, so the link is kept rather than replaced.
func TestResolveTargetRoot_BrokenLinkLeadsToItsDestination(t *testing.T) {
	tmp := t.TempDir()
	dest := filepath.Join(tmp, "dotfiles", "skills")
	link := filepath.Join(tmp, "target")
	if err := os.Symlink(dest, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	if got, want := ResolveTargetRoot(link, filepath.Join(tmp, "source")), sourcewalk.Canonical(dest); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

// A folder reached through another tool's link is the directory it leads to,
// so removing the target keeps the links another target still uses there.
func TestSkillsFolderKeptBy_FollowsExternalLink(t *testing.T) {
	tmp := t.TempDir()
	shared, link := filepath.Join(tmp, "agents-skills"), filepath.Join(tmp, "gemini-skills")
	if err := os.MkdirAll(shared, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(shared, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	targets := map[string]config.TargetConfig{
		"universal": {Skills: &config.ResourceTargetConfig{Path: shared}},
		"gemini":    {Skills: &config.ResourceTargetConfig{Path: link}},
	}
	if got := SkillsFolderKeptBy(targets, "gemini", nil, filepath.Join(tmp, "source")); got != "universal" {
		t.Errorf("got %q, want universal", got)
	}
}

// Symlink-mode folders all lead to the source; each is its own link, so
// none keeps another.
func TestSkillsFolderKeptBy_SourceLinksAreNotShared(t *testing.T) {
	tmp := t.TempDir()
	source := filepath.Join(tmp, "source")
	if err := os.MkdirAll(source, 0o755); err != nil {
		t.Fatal(err)
	}
	one, two := filepath.Join(tmp, "one"), filepath.Join(tmp, "two")
	for _, link := range []string{one, two} {
		if err := os.Symlink(source, link); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
	}
	targets := map[string]config.TargetConfig{
		"one": {Skills: &config.ResourceTargetConfig{Path: one}},
		"two": {Skills: &config.ResourceTargetConfig{Path: two}},
	}
	if got := SkillsFolderKeptBy(targets, "one", nil, source); got != "" {
		t.Errorf("got %q, want none", got)
	}
}

// The other way round: name's folder is plain, and another target's folder
// links to it, so removing name must keep that target's links.
func TestSkillsFolderKeptBy_PlainFolderReachedByLink(t *testing.T) {
	tmp := t.TempDir()
	shared, link := filepath.Join(tmp, "agents-skills"), filepath.Join(tmp, "gemini-skills")
	if err := os.MkdirAll(shared, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(shared, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	targets := map[string]config.TargetConfig{
		"universal": {Skills: &config.ResourceTargetConfig{Path: shared}},
		"gemini":    {Skills: &config.ResourceTargetConfig{Path: link}},
	}
	if got := SkillsFolderKeptBy(targets, "universal", nil, filepath.Join(tmp, "source")); got != "gemini" {
		t.Errorf("got %q, want gemini", got)
	}
}

func TestSyncTarget_BrokenTargetLinkReportsDestination(t *testing.T) {
	tmp := t.TempDir()
	source := filepath.Join(tmp, "source")
	skillDir := filepath.Join(source, "my-skill")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("# Skill\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	gone := filepath.Join(tmp, "dotfiles", "gone")
	targetLink := filepath.Join(tmp, "claude-skills")
	if err := os.Symlink(gone, targetLink); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	target := config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: targetLink}}
	targetWithSlash := config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: targetLink + string(filepath.Separator)}}

	cases := []struct {
		name string
		fn   func() error
	}{
		{"merge", func() error { _, err := SyncTargetMerge("claude", target, source, false, false, ""); return err }},
		{"merge dry-run", func() error { _, err := SyncTargetMerge("claude", target, source, true, false, ""); return err }},
		{"merge trailing slash", func() error {
			_, err := SyncTargetMerge("claude", targetWithSlash, source, false, false, "")
			return err
		}},
		{"copy", func() error { _, err := SyncTargetCopy("claude", target, source, false, false); return err }},
		{"copy dry-run", func() error { _, err := SyncTargetCopy("claude", target, source, true, false); return err }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.fn()
			if err == nil {
				t.Fatal("expected error for broken target symlink, got nil")
			}
			msg := err.Error()
			if strings.Contains(msg, "file exists") {
				t.Errorf("unexpected mkdir file exists error: %s", msg)
			}
			if !strings.Contains(msg, "broken link") || !strings.Contains(msg, utils.FoldHomePath(gone)) || !strings.Contains(msg, "does not exist") {
				t.Errorf("error should explain broken link and missing destination %q, got: %s", gone, msg)
			}
		})
	}
}

// Agents and extras folders are linked into dotfiles too, by themselves or
// through a folder above them.
func TestSyncResources_BrokenTargetLinkReportsDestination(t *testing.T) {
	tmp := t.TempDir()
	source, gone, link := filepath.Join(tmp, "source"), filepath.Join(tmp, "gone"), filepath.Join(tmp, "link")
	if err := os.MkdirAll(source, 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(source, "a.md")
	if err := os.WriteFile(file, []byte("# A\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(gone, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	agents := []resource.DiscoveredResource{{FlatName: "a.md", RelPath: "a.md", AbsPath: file}}
	spec := &ExtensionSpec{Name: "x"}
	empty := t.TempDir()
	below := filepath.Join(link, "sub")
	syncFile := func(mode string, dry bool) error {
		_, err := SyncExtraFile(NewExtraFile(source, "a.md", link, "", mode), dry, "")
		return err
	}

	for name, run := range map[string]func(dryRun bool) error{
		"agents merge": func(dry bool) error { _, err := SyncAgents(agents, source, link, "merge", dry, false); return err },
		"agents copy":  func(dry bool) error { _, err := SyncAgents(agents, source, link, "copy", dry, false); return err },
		"agents extension": func(dry bool) error {
			_, err := SyncAgentsTransform(agents, source, link, "copy", spec, dry, false)
			return err
		},
		"extras merge": func(dry bool) error {
			_, err := syncExtraDir(source, link, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{DryRun: dry})
			return err
		},
		"extras copy, folder above": func(dry bool) error {
			_, err := syncExtraDir(source, below, "copy", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{DryRun: dry})
			return err
		},
		"extras extension": func(dry bool) error {
			_, err := syncExtraDir(source, link, "copy", config.ExtraTargetConfig{}, spec, ExtraSyncOptions{DryRun: dry})
			return err
		},
		"skills symlink mode, folder above": func(dry bool) error {
			target := config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: below, Mode: "symlink"}}
			return SyncTarget(target, SkillRunOptions{Source: source, DryRun: dry})
		},
		"agents symlink mode, folder above": func(dry bool) error {
			_, err := SyncAgents(agents, source, below, "symlink", dry, false)
			return err
		},
		"extras symlink mode, folder above": func(dry bool) error {
			_, err := syncExtraDir(source, below, "symlink", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{DryRun: dry})
			return err
		},
		"extras file, copy":    func(dry bool) error { return syncFile("copy", dry) },
		"extras file, link":    func(dry bool) error { return syncFile("merge", dry) },
		"extras file, import":  func(dry bool) error { return syncFile("import", dry) },
		"extras file, prepend": func(dry bool) error { return syncFile("prepend", dry) },
		// Nothing to place, but pruning must not take the user's link either.
		"extras merge, empty source": func(dry bool) error {
			_, err := syncExtraDir(empty, link, "merge", config.ExtraTargetConfig{}, nil, ExtraSyncOptions{DryRun: dry, Force: true})
			return err
		},
	} {
		for _, dry := range []bool{true, false} {
			if err := run(dry); err == nil || !strings.Contains(err.Error(), utils.FoldHomePath(link)+" leads to "+utils.FoldHomePath(gone)+", which does not exist") {
				t.Errorf("%s (dry run %v): got %v", name, dry, err)
			}
		}
	}
	if dest, err := os.Readlink(link); err != nil || dest != gone {
		t.Fatalf("the user's link changed: %q, %v", dest, err)
	}
}
