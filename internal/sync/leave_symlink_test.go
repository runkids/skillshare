package sync

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/resource"
)

// leftoverTarget returns a source with a.md, b.md and c.md, a link to a file
// elsewhere, and the folder link that symlink mode leaves behind.
func leftoverTarget(t *testing.T) (source, target string) {
	t.Helper()
	root := t.TempDir()
	source, target = filepath.Join(root, "source"), filepath.Join(root, "target")
	writeSourceFile(t, filepath.Join(source, "a.md"))
	writeSourceFile(t, filepath.Join(source, "b.md"))
	shared := filepath.Join(root, "shared.md")
	writeSourceFile(t, shared)
	symlinkOrSkip(t, shared, filepath.Join(source, "c.md"))
	symlinkOrSkip(t, source, target)
	return source, target
}

// syncWithoutB syncs the target in mode with b.md excluded, as agents and as
// extras, and returns how many files each run placed.
var syncWithoutB = map[string]func(t *testing.T, source, target, mode string, dryRun bool) int{
	"agents": func(t *testing.T, source, target, mode string, dryRun bool) int {
		var agents []resource.DiscoveredResource
		for _, name := range []string{"a", "b", "c"} {
			agents = append(agents, resource.DiscoveredResource{Name: name, FlatName: name + ".md", RelPath: name + ".md", AbsPath: filepath.Join(source, name+".md")})
		}
		r := RunAgentSync([]AgentTarget{{Name: "claude", Path: target, Config: config.ResourceTargetConfig{Mode: mode, Exclude: []string{"b"}}}}, agents,
			AgentRunOptions{Source: source, DryRun: dryRun, ResolveExtension: func(string) (*ExtensionSpec, error) { return nil, nil }})[0]
		if r.Err != nil || r.SyncErr != nil {
			t.Fatal(r.Err, r.SyncErr)
		}
		return len(r.Linked)
	},
	"extras": func(t *testing.T, source, target, mode string, dryRun bool) int {
		r, err := SyncExtraTarget(config.ExtraConfig{Name: "rules"}, config.ExtraTargetConfig{Exclude: []string{"b.md"}}, source, target, mode, nil, ExtraSyncOptions{DryRun: dryRun})
		if err != nil || len(r.Errors) > 0 {
			t.Fatal(err, r)
		}
		return r.Synced
	},
}

func dirNames(t *testing.T, dir string) (names []string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != ManifestFile {
			names = append(names, e.Name())
		}
	}
	return names
}

func TestLeaveSymlinkMode_TargetGetsItsOwnFolder(t *testing.T) {
	for kind, run := range syncWithoutB {
		for _, mode := range []string{"merge", "copy"} {
			t.Run(kind+"/"+mode, func(t *testing.T) {
				source, target := leftoverTarget(t)

				placed := run(t, source, target, mode, false)

				if got := dirNames(t, target); placed != 2 || !slices.Equal(got, []string{"a.md", "c.md"}) {
					t.Errorf("target holds %v (%d placed), want a.md and c.md", got, placed)
				}
				if got := dirNames(t, source); !slices.Equal(got, []string{"a.md", "b.md", "c.md"}) {
					t.Errorf("source holds %v", got)
				}
			})
		}
	}
}

func TestLeaveSymlinkMode_DryRunKeepsTheLinkAndCountsTheSame(t *testing.T) {
	for kind, run := range syncWithoutB {
		for _, mode := range []string{"merge", "copy"} {
			t.Run(kind+"/"+mode, func(t *testing.T) {
				source, target := leftoverTarget(t)

				if placed := run(t, source, target, mode, true); placed != 2 {
					t.Errorf("placed %d, want 2", placed)
				}
				if !LinksTo(target, source) {
					t.Error("a dry run removed the link")
				}
			})
		}
	}
}

// A link that another tool made to its own folder is not symlink mode's.
func TestLeaveSymlinkMode_KeepsALinkToAnotherFolder(t *testing.T) {
	for kind, run := range syncWithoutB {
		t.Run(kind, func(t *testing.T) {
			source, _ := leftoverTarget(t)
			dotfiles, target := t.TempDir(), filepath.Join(t.TempDir(), "target")
			symlinkOrSkip(t, dotfiles, target)

			run(t, source, target, "merge", false)

			if !LinksTo(target, dotfiles) {
				t.Error("the user's link is gone")
			}
			if got := dirNames(t, dotfiles); !slices.Equal(got, []string{"a.md", "c.md"}) {
				t.Errorf("the linked folder holds %v, want a.md and c.md", got)
			}
		})
	}
}

// With source -> target -> dotfiles, the target link is the only way from the
// source to its files.
func TestSync_RefusesTargetLinkTheSourceGoesThrough(t *testing.T) {
	root := t.TempDir()
	source, target := filepath.Join(root, "source"), filepath.Join(root, "target")
	writeSourceFile(t, filepath.Join(root, "dotfiles", "a.md"))
	symlinkOrSkip(t, filepath.Join(root, "dotfiles"), target)
	symlinkOrSkip(t, target, source)
	readable := func(mode string) {
		t.Helper()
		if _, err := os.ReadFile(filepath.Join(source, "a.md")); err != nil {
			t.Fatalf("%s: the source lost its files: %v", mode, err)
		}
	}

	// Symlink mode has nothing to do: relative links must not rewrite this one.
	if _, err := SyncAgents(nil, source, target, "symlink", false, true, root); err != nil {
		t.Errorf("agents symlink: %v", err)
	}
	readable("agents symlink")
	if _, err := SyncExtraTarget(config.ExtraConfig{Name: "rules"}, config.ExtraTargetConfig{}, source, target, "symlink", nil, ExtraSyncOptions{Force: true, ProjectRoot: root}); err != nil {
		t.Errorf("extras symlink: %v", err)
	}
	readable("extras symlink")

	noExtension := func(string) (*ExtensionSpec, error) { return nil, nil }
	agentOpts := AgentRunOptions{Source: source, Force: true, ResolveExtension: noExtension}
	for _, mode := range []string{"merge", "copy", "symlink"} {
		tc := config.TargetConfig{Skills: &config.ResourceTargetConfig{Path: target, Mode: mode}}
		if r := SyncSkillTarget(SkillTarget{Name: "claude", Target: tc, Mode: mode}, nil, SkillRunOptions{Source: source, Force: true}); r.Err == nil {
			t.Errorf("skills %s: want an error", mode)
		}
		if r := RunAgentSync([]AgentTarget{{Name: "claude", Path: target, Config: config.ResourceTargetConfig{Mode: mode}}}, nil, agentOpts); r[0].SyncErr == nil && mode != "symlink" {
			t.Errorf("agents %s: want an error", mode)
		}
		if _, err := SyncExtraTarget(config.ExtraConfig{Name: "rules"}, config.ExtraTargetConfig{}, source, target, mode, nil, ExtraSyncOptions{Force: true}); err == nil && mode != "symlink" {
			t.Errorf("extras %s: want an error", mode)
		}
		readable(mode)
		// A source path is kept as typed, with its trailing slash.
		if _, err := SyncExtraTarget(config.ExtraConfig{Name: "rules"}, config.ExtraTargetConfig{}, source+"/", target, mode, nil, ExtraSyncOptions{Force: true}); err == nil && mode != "symlink" {
			t.Errorf("extras %s, trailing slash: want an error", mode)
		}
		readable(mode + ", trailing slash")
	}
}

func TestCheckSyncStatus_LeftoverFolderLinkIsDrift(t *testing.T) {
	source, target := leftoverTarget(t)
	if got := CheckSyncStatus([]string{"a.md"}, source, target, "copy", false, nil); got != "drift" {
		t.Errorf("got %q, want drift: the next sync replaces the link", got)
	}
}
