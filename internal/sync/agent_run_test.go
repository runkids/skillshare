package sync

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/resource"
)

func noExtension(string) (*ExtensionSpec, error) { return nil, nil }

func TestRunAgentSync_LinksAndPrunesOrphans(t *testing.T) {
	sourceDir := t.TempDir()
	targetDir := t.TempDir()
	os.WriteFile(filepath.Join(sourceDir, "tutor.md"), []byte("# Tutor"), 0644)
	if err := os.Symlink(filepath.Join(sourceDir, "old.md"), filepath.Join(targetDir, "old.md")); err != nil {
		t.Fatal(err)
	}
	agents := []resource.DiscoveredResource{{FlatName: "tutor.md", RelPath: "tutor.md", AbsPath: filepath.Join(sourceDir, "tutor.md")}}

	results := RunAgentSync([]AgentTarget{{Name: "claude", Path: targetDir}}, agents,
		AgentRunOptions{Source: sourceDir, ResolveExtension: noExtension})

	r := results[0]
	if !r.Synced || r.Mode != "merge" || !slices.Equal(r.Linked, []string{"tutor.md"}) || !slices.Equal(r.Pruned, []string{"old.md"}) {
		t.Fatalf("unexpected result: %+v", r)
	}
}

func TestRunAgentSync_TargetWithoutPathIsNotSynced(t *testing.T) {
	results := RunAgentSync([]AgentTarget{{Name: "custom"}}, nil,
		AgentRunOptions{Source: t.TempDir(), ResolveExtension: noExtension})

	if r := results[0]; r.Synced || r.Err != nil || r.SyncErr != nil {
		t.Fatalf("expected untouched result, got %+v", r)
	}
}

func TestRunAgentSync_InvalidFilterFailsOnlyThatTarget(t *testing.T) {
	sourceDir := t.TempDir()
	os.WriteFile(filepath.Join(sourceDir, "tutor.md"), []byte("# Tutor"), 0644)
	agents := []resource.DiscoveredResource{{FlatName: "tutor.md", RelPath: "tutor.md", AbsPath: filepath.Join(sourceDir, "tutor.md")}}
	targets := []AgentTarget{
		{Name: "bad", Path: t.TempDir(), Config: config.ResourceTargetConfig{Include: []string{"["}}},
		{Name: "good", Path: t.TempDir()},
	}

	results := RunAgentSync(targets, agents, AgentRunOptions{Source: sourceDir, ResolveExtension: noExtension})

	if r := results[0]; r.Synced || r.Err == nil || !strings.HasPrefix(r.Err.Error(), "invalid agent filter: ") {
		t.Fatalf("expected filter error, got %+v", r)
	}
	if r := results[1]; !r.Synced || len(r.Linked) != 1 {
		t.Fatalf("expected good target synced, got %+v", r)
	}
}

func TestRunAgentSync_PruneErrorBecomesWarning(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows reports reading a file as a directory as not-exist, which prune ignores")
	}
	// A dry run skips creating the target, so prune reads a path that is a file.
	targetPath := filepath.Join(t.TempDir(), "agents")
	os.WriteFile(targetPath, []byte("not a directory"), 0644)

	results := RunAgentSync([]AgentTarget{{Name: "claude", Path: targetPath}}, nil,
		AgentRunOptions{Source: t.TempDir(), DryRun: true, ResolveExtension: noExtension})

	r := results[0]
	if r.PruneErr == nil || !slices.ContainsFunc(r.Warnings, func(w string) bool {
		return strings.HasPrefix(w, "claude: agents prune failed: ")
	}) {
		t.Fatalf("expected prune failure warning, got %+v", r)
	}
}

func TestRunAgentSync_WarnsAboutFiltersThatSelectNothing(t *testing.T) {
	sourceDir := t.TempDir()
	os.WriteFile(filepath.Join(sourceDir, "tutor.md"), []byte("# Tutor"), 0644)
	agents := []resource.DiscoveredResource{{FlatName: "tutor.md", RelPath: "tutor.md", AbsPath: filepath.Join(sourceDir, "tutor.md")}}
	targets := []AgentTarget{
		{Name: "typo", Path: t.TempDir(), Config: config.ResourceTargetConfig{Include: []string{"tutr"}}},
		{Name: "excluded", Path: t.TempDir(), Config: config.ResourceTargetConfig{Include: []string{"tutor"}, Exclude: []string{"t*"}}},
		{Name: "linked", Path: t.TempDir(), Config: config.ResourceTargetConfig{Mode: "symlink", Include: []string{"tutor"}, Exclude: []string{"t*"}}},
	}

	results := RunAgentSync(targets, agents, AgentRunOptions{Source: sourceDir, ResolveExtension: noExtension})

	want := []string{
		`typo: agents include filter "tutr" matches no agent in the source, so it adds nothing to this target`,
		"excluded: agents exclude filter removes every agent the include filter selects, so this target gets no agents",
	}
	for i, w := range want {
		if !slices.Contains(results[i].Warnings, w) {
			t.Fatalf("%s: warnings = %q, want %q", results[i].Name, results[i].Warnings, w)
		}
	}
	// Symlink mode links the whole folder and ignores filters. It may still warn
	// about the file-link fallback on Windows, so only filter warnings count.
	for _, w := range results[2].Warnings {
		if strings.Contains(w, "filter") {
			t.Fatalf("symlink target warns about its filters: %q", w)
		}
	}
}

func TestRunAgentSync_FlatNameConflict(t *testing.T) {
	src := t.TempDir()
	const name = "team__guide.md"
	if err := os.Mkdir(filepath.Join(src, "team"), 0755); err != nil {
		t.Fatal(err)
	}
	var agents []resource.DiscoveredResource
	for _, rel := range []string{"team/guide.md", name} {
		path := filepath.Join(src, rel)
		if err := os.WriteFile(path, []byte(rel), 0644); err != nil {
			t.Fatal(err)
		}
		agents = append(agents, resource.DiscoveredResource{FlatName: name, RelPath: rel, AbsPath: path})
	}
	run := func(ac config.ResourceTargetConfig, dir string, wantWarnings int) AgentTargetResult {
		t.Helper()
		r := RunAgentSync([]AgentTarget{{Name: "claude", Path: dir, Config: ac}}, agents, AgentRunOptions{Source: src, ResolveExtension: func(ext string) (*ExtensionSpec, error) {
			if ext == "" {
				return nil, nil
			}
			return &ExtensionSpec{Name: ext, Dir: src, Run: []string{"cat"}}, nil
		}})[0]
		if !r.Synced || r.SyncErr != nil || len(r.Warnings) != wantWarnings {
			t.Fatalf("unexpected result: %+v", r)
		}
		return r
	}
	dir := t.TempDir()
	link := filepath.Join(dir, name)
	if err := os.Symlink(agents[0].AbsPath, link); err != nil {
		t.Fatal(err)
	}
	run(config.ResourceTargetConfig{}, dir, 1)
	if dest, err := os.Readlink(link); err != nil || dest != agents[0].AbsPath {
		t.Fatalf("existing link: %q, %v", dest, err)
	}
	extDir := t.TempDir()
	run(config.ResourceTargetConfig{Mode: "copy", Extension: "id"}, extDir, 1)
	if _, err := os.Lstat(filepath.Join(extDir, name)); !os.IsNotExist(err) {
		t.Fatalf("unexpected extension output: %v", err)
	}
	run(config.ResourceTargetConfig{Mode: "symlink"}, filepath.Join(t.TempDir(), "agents"), 0)
	run(config.ResourceTargetConfig{Exclude: []string{"team__guide"}}, t.TempDir(), 0)
	agents[1].Targets = []string{"cursor"}
	if r := run(config.ResourceTargetConfig{}, t.TempDir(), 0); len(r.Linked) != 1 {
		t.Fatalf("filtered result: %+v", r)
	}
}
