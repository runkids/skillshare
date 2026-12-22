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

func TestRunAgentSync_CopyPrunesMergeLinks(t *testing.T) {
	src, dst, other := t.TempDir(), t.TempDir(), t.TempDir()
	for _, path := range []string{filepath.Join(src, "paused.md"), filepath.Join(other, "external.md"), filepath.Join(dst, "local.md")} {
		if err := os.WriteFile(path, []byte("# Agent"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	for name, dir := range map[string]string{"paused.md": src, "gone.md": src, "external.md": other} {
		if err := os.Symlink(filepath.Join(dir, name), filepath.Join(dst, name)); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
	}

	target := AgentTarget{Name: "claude", Path: dst, Config: config.ResourceTargetConfig{Mode: "copy"}}
	for _, dry := range []bool{true, false} {
		r := RunAgentSync([]AgentTarget{target}, nil, AgentRunOptions{Source: src, DryRun: dry, ResolveExtension: noExtension})[0]
		if !slices.Equal(r.Pruned, []string{"gone.md", "paused.md"}) || r.PruneErr != nil {
			t.Fatalf("dry run %v: unexpected result: %+v", dry, r)
		}
		for _, name := range []string{"gone.md", "paused.md", "external.md", "local.md"} {
			_, err := os.Lstat(filepath.Join(dst, name))
			if !dry && slices.Contains(r.Pruned, name) {
				if !os.IsNotExist(err) {
					t.Errorf("%s should be gone, got %v", name, err)
				}
			} else if err != nil {
				t.Error(err)
			}
		}
	}
}

func TestRunAgentSync_CopyLeavesSourceAlias(t *testing.T) {
	t.Run("linked target", func(t *testing.T) { checkSourceAlias(t, false) })
	t.Run("linked source", func(t *testing.T) { checkSourceAlias(t, true) })
}

func checkSourceAlias(t *testing.T, linkedSource bool) {
	t.Helper()
	src, dst := t.TempDir(), filepath.Join(t.TempDir(), "agents")
	real := filepath.Join(src, "real.md")
	if err := os.WriteFile(real, []byte("# Agent"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("real.md", filepath.Join(src, "alias.md")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := os.Symlink(src, dst); err != nil {
		t.Fatal(err)
	}
	if linkedSource {
		src, dst = dst, src
	}
	target := AgentTarget{Name: "claude", Path: dst, Config: config.ResourceTargetConfig{Mode: "copy"}}
	agents := []resource.DiscoveredResource{{FlatName: "real.md", AbsPath: filepath.Join(src, "real.md")}}
	if PrunesAgentLink("copy", filepath.Join(dst, "alias.md"), src) {
		t.Error("diff would prune the source alias")
	}
	if _, orphans := ExtensionOutputStatus(dst, src, agents); len(orphans) != 0 {
		t.Errorf("extension diff would prune %v", orphans)
	}
	for _, dry := range []bool{true, false} {
		r := RunAgentSync([]AgentTarget{target}, agents, AgentRunOptions{Source: src, DryRun: dry, ResolveExtension: noExtension})[0]
		if linkedSource {
			if r.Synced || r.SyncErr == nil || !strings.Contains(r.SyncErr.Error(), "same folder as the source") {
				t.Errorf("dry run %v: expected shared folder refusal: %+v", dry, r)
			}
		} else if !r.Synced || r.SyncErr != nil {
			t.Errorf("dry run %v: unexpected result: %+v", dry, r)
		}
		if r.PruneErr != nil || len(r.Pruned) != 0 {
			t.Errorf("dry run %v: unexpected result: %+v", dry, r)
		}
		if dest, err := os.Readlink(filepath.Join(src, "alias.md")); err != nil || dest != "real.md" {
			t.Fatalf("source alias changed: %q, %v", dest, err)
		}
	}
}
