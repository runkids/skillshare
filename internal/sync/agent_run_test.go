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

func TestSelectTargetAgentsOpenCodeAccount(t *testing.T) {
	agents := []resource.DiscoveredResource{
		{RelPath: "review.md", NonMappingTools: true},
		{RelPath: "restricted.md", NonMappingTools: true, Targets: []string{"claude"}},
		{RelPath: "native.md"},
	}
	target := config.TargetConfig{Agent: "opencode"}
	selected, warnings := SelectTargetAgents(agents, "work", target.AgentsConfig())
	if len(selected) != 1 || selected[0].RelPath != "native.md" || len(warnings) != 1 || !strings.Contains(warnings[0], "review.md") {
		t.Fatalf("account selection: %v %v", selected, warnings)
	}
	target.Agents = &config.ResourceTargetConfig{Extension: "convert"}
	selected, warnings = SelectTargetAgents(agents, "work", target.AgentsConfig())
	if len(selected) != 2 || selected[0].RelPath != "review.md" || len(warnings) != 0 {
		t.Fatalf("extension selection: %v %v", selected, warnings)
	}
}

func TestRunAgentSync_FlatNameCollision(t *testing.T) {
	source := t.TempDir()
	if err := os.Mkdir(filepath.Join(source, "team"), 0755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"team/guide.md", "team__guide.md"} {
		if err := os.WriteFile(filepath.Join(source, name), []byte(name), 0644); err != nil {
			t.Fatal(err)
		}
	}
	agents, err := (resource.AgentKind{}).Discover(source)
	if err != nil || len(agents) != 2 {
		t.Fatalf("discovery: %v, %v", agents, err)
	}
	opts := AgentRunOptions{Source: source, ResolveExtension: noExtension, Force: true}
	for _, mode := range []string{"copy", "merge"} {
		target := AgentTarget{Name: "claude", Path: t.TempDir(), Config: config.ResourceTargetConfig{Mode: mode}}
		for _, dry := range []bool{true, false} {
			opts.DryRun = dry
			r := RunAgentSync([]AgentTarget{target}, agents, opts)[0]
			if r.Err == nil || !strings.Contains(r.Err.Error(), "team/guide.md") || !strings.Contains(r.Err.Error(), "team__guide.md") || r.Synced {
				t.Errorf("%s dry=%v: expected both paths in conflict, got %+v", mode, dry, r)
			}
			if entries, err := os.ReadDir(target.Path); err != nil || len(entries) != 0 {
				t.Fatalf("target changed: %v %v", entries, err)
			}
		}
	}
	link := filepath.Join(t.TempDir(), "agents")
	if err := os.Symlink(source, link); err == nil {
		target := AgentTarget{Name: "claude", Path: link, Config: config.ResourceTargetConfig{Mode: "symlink"}}
		if r := RunAgentSync([]AgentTarget{target}, agents, opts)[0]; !r.Synced {
			t.Fatalf("directory link preserves both paths: %+v", r)
		}
		target.Config.Mode = "copy"
		if r := RunAgentSync([]AgentTarget{target}, agents, opts)[0]; r.Err == nil || !AgentsFolderLinked(link, source) {
			t.Fatalf("collision must not detach the existing source link: %+v", r)
		}
	}

	// Only one source reaches this target after frontmatter filtering.
	agents[0].Targets = []string{"codex"}
	target := AgentTarget{Name: "claude", Path: t.TempDir(), Config: config.ResourceTargetConfig{Mode: "copy"}}
	if r := RunAgentSync([]AgentTarget{target}, agents, opts)[0]; !r.Synced || len(r.Linked) != 1 {
		t.Fatalf("filtered target: %+v", r)
	}
}

func TestRunAgentSync_FlatNameCollisionAfterConversion(t *testing.T) {
	agents := []resource.DiscoveredResource{
		{FlatName: "team__guide.MD", RelPath: "team/guide.MD"},
		{FlatName: "team__guide.md", RelPath: "team__guide.md"},
	}
	target := AgentTarget{Name: "codex", Path: t.TempDir(), Config: config.ResourceTargetConfig{Mode: "copy", Extension: "convert"}}
	opts := AgentRunOptions{Source: t.TempDir(), DryRun: true, ResolveExtension: func(string) (*ExtensionSpec, error) {
		return &ExtensionSpec{OutputExt: "toml"}, nil
	}}
	if r := RunAgentSync([]AgentTarget{target}, agents, opts)[0]; r.Err == nil || !strings.Contains(r.Err.Error(), "team__guide.toml") {
		t.Fatalf("expected a conflict on the converted path: %+v", r)
	}
}

func TestRunAgentSync_CopyPrunesPreviousMergeLinks(t *testing.T) {
	source, target, other := t.TempDir(), t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(source, "paused.md"), []byte("paused"), 0644); err != nil {
		t.Fatal(err)
	}
	for name, dir := range map[string]string{"paused.md": source, "gone.md": source, "foreign.md": other} {
		rel, err := filepath.Rel(target, filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(rel, filepath.Join(target, name)); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
	}
	for _, preview := range []bool{true, false} {
		r := RunAgentSync([]AgentTarget{{Name: "claude", Path: target, Config: config.ResourceTargetConfig{Mode: "copy"}}}, nil,
			AgentRunOptions{Source: source, ResolveExtension: noExtension, DryRun: preview})[0]
		if r.PruneErr != nil || !slices.Equal(r.Pruned, []string{"gone.md", "paused.md"}) {
			t.Fatalf("preview=%v: %+v", preview, r)
		}
		for _, name := range []string{"paused.md", "gone.md", "foreign.md"} {
			_, err := os.Lstat(filepath.Join(target, name))
			if preview || name == "foreign.md" {
				if err != nil {
					t.Fatal(err)
				}
			} else if !os.IsNotExist(err) {
				t.Fatalf("expected %s removed, got %v", name, err)
			}
		}
	}
}

func TestCopyKeepsUnrelatedAgentLinks(t *testing.T) {
	source, target, outside := t.TempDir(), t.TempDir(), t.TempDir()
	sub := filepath.Join(outside, "sub")
	if err := os.Mkdir(sub, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outside, "notes.md"), []byte("local"), 0644); err != nil {
		t.Fatal(err)
	}
	current := filepath.Join(source, "current")
	if err := os.Symlink(sub, current); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	// Windows can normalize ".." in absolute destinations when creating
	// the link. Use a relative destination to retain the traversal.
	rel, err := filepath.Rel(target, current)
	if err != nil {
		t.Fatal(err)
	}
	for name, dest := range map[string]string{
		"notes.md": rel + filepath.FromSlash("/../notes.md"),
		"alias.md": filepath.Join(source, "removed.md"),
	} {
		path := filepath.Join(target, name)
		if err := os.Symlink(dest, path); err != nil {
			t.Fatal(err)
		}
		if PrunesAgentLink("copy", path, source) {
			t.Errorf("copy would remove unrelated link %s", name)
		}
	}
}

func TestRunAgentSync_ConvertedMergeLinks(t *testing.T) {
	source, agents, spec := agentTransformFixture(t)
	target := t.TempDir()
	spec.OutputExt = "toml"
	spec.Run = []string{"grep", "body"}
	for _, name := range []string{"failed.md", "blocked.md"} {
		path := filepath.Join(source, name)
		if err := os.WriteFile(path, []byte("other"), 0644); err != nil {
			t.Fatal(err)
		}
		agents = append(agents, resource.DiscoveredResource{FlatName: name, RelPath: name, AbsPath: path})
	}
	for _, a := range agents {
		if err := os.Symlink(a.AbsPath, filepath.Join(target, a.FlatName)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(target, "blocked.toml", "child"), 0755); err != nil {
		t.Fatal(err)
	}
	run := func(dry bool) AgentTargetResult {
		return RunAgentSync([]AgentTarget{{Name: "codex", Path: target, Config: config.ResourceTargetConfig{Mode: "copy", Extension: "test"}}}, agents,
			AgentRunOptions{Source: source, DryRun: dry, ResolveExtension: func(string) (*ExtensionSpec, error) { return spec, nil }})[0]
	}
	_, orphans := AgentExtensionDiff(target, source, spec, agents)
	want := []string{"failed.md", "tutor.md"}
	if r := run(true); !slices.Equal(r.Pruned, want) || !slices.Equal(orphans, want) {
		t.Errorf("preview: %v, diff: %v, want %v", r.Pruned, orphans, want)
	}
	if _, err := os.Readlink(filepath.Join(target, "tutor.md")); err != nil {
		t.Fatal(err)
	}
	if r := run(false); r.SyncErr == nil || !slices.Equal(r.Pruned, []string{"tutor.md"}) {
		t.Fatalf("partial conversion: %+v", r)
	}
	if _, err := os.Lstat(filepath.Join(target, "tutor.md")); !os.IsNotExist(err) {
		t.Fatalf("old link left behind: %v", err)
	}
	if _, err := os.Stat(filepath.Join(target, "tutor.toml")); err != nil {
		t.Fatal(err)
	}
	if r := run(false); len(r.Pruned) != 0 || r.SyncErr == nil {
		t.Fatalf("repeat: %+v", r)
	}
	for _, a := range agents[1:] {
		if _, err := os.Readlink(filepath.Join(target, a.FlatName)); err != nil {
			t.Fatal(err)
		}
	}
	assertSourceUntouched(t, source)
}
