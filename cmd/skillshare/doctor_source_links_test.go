package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/resource"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/sync"
)

func TestCheckUndeclaredSourceLinks_FirstLevelOnlyAndSymlinkedRoot(t *testing.T) {
	base := t.TempDir()
	source := filepath.Join(base, "source")
	skill := filepath.Join(source, "real-skill")
	if err := os.MkdirAll(skill, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skill, "SKILL.md"), []byte("# Real skill"), 0644); err != nil {
		t.Fatal(err)
	}
	external := t.TempDir()
	if err := os.WriteFile(filepath.Join(external, "file.md"), []byte("content"), 0644); err != nil {
		t.Fatal(err)
	}
	links := map[string]string{
		".hidden-link": external,
		"broken-link":  filepath.Join(base, "missing"),
		"dir-link":     external,
		"file-link":    filepath.Join(external, "file.md"),
	}
	for name, target := range links {
		if err := os.Symlink(target, filepath.Join(source, name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(external, filepath.Join(skill, "nested-link")); err != nil {
		t.Fatal(err)
	}
	rootLink := filepath.Join(base, "source-link")
	if err := os.Symlink(source, rootLink); err != nil {
		t.Fatal(err)
	}

	result := &doctorResult{}
	output := captureStdout(t, func() { checkUndeclaredSourceLinks(rootLink, sourcewalk.Options{}, result) })
	if result.errors != 0 || result.warnings != 0 {
		t.Errorf("source links must be informational: %+v", result)
	}
	if len(result.checks) != len(links) {
		t.Fatalf("got %d checks, want %d: %+v", len(result.checks), len(links), result.checks)
	}
	for _, check := range result.checks {
		name := strings.SplitN(check.Message, ":", 2)[0]
		if _, ok := links[name]; !ok {
			t.Errorf("unexpected link reported: %+v", check)
		}
		delete(links, name)
		if check.Name != "undeclared_source_links" || check.Status != checkInfo {
			t.Errorf("unexpected link check: %+v", check)
		}
		if !strings.Contains(output, check.Message) {
			t.Errorf("text output missing %q: %s", check.Message, output)
		}
	}
	if strings.Contains(output, "nested-link") || strings.Contains(output, ".skillfollow") {
		t.Errorf("unexpected source link output: %s", output)
	}
	for _, name := range []string{"dir-link", "broken-link"} {
		if !strings.Contains(output, name+": not followed by discovery; its contents are invisible to skillshare. Set follow_source_links: true to follow it") {
			t.Errorf("%s: missing follow_source_links hint: %s", name, output)
		}
	}
	jsonOutput := buildDoctorOutput(result)
	if jsonOutput.Summary.Info != 4 || jsonOutput.Summary.Warnings != 0 || jsonOutput.Summary.Errors != 0 {
		t.Errorf("unexpected JSON summary: %+v", jsonOutput.Summary)
	}
}

func TestCheckUndeclaredSourceLinks_NoLinksIsSilent(t *testing.T) {
	source := t.TempDir()
	if err := os.Mkdir(filepath.Join(source, "real-skill"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "real-skill", "SKILL.md"), []byte("# Real skill"), 0644); err != nil {
		t.Fatal(err)
	}
	result := &doctorResult{}
	output := captureStdout(t, func() { checkUndeclaredSourceLinks(source, sourcewalk.Options{}, result) })
	if output != "" || len(result.checks) != 0 || result.errors != 0 || result.warnings != 0 {
		t.Errorf("no-link source changed doctor output: %q, %+v", output, result)
	}
}

func TestCheckUndeclaredSourceLinks_FollowEnabled(t *testing.T) {
	base := t.TempDir()
	source := filepath.Join(base, "source")
	if err := os.MkdirAll(source, 0755); err != nil {
		t.Fatal(err)
	}
	checkout := filepath.Join(base, "checkout")
	if err := os.MkdirAll(filepath.Join(checkout, "foo"), 0755); err != nil {
		t.Fatal(err)
	}
	for name, target := range map[string]string{
		"_dev-skills": checkout,
		"gone":        filepath.Join(base, "missing"),
		"loop":        base,
	} {
		if err := os.Symlink(target, filepath.Join(source, name)); err != nil {
			t.Fatal(err)
		}
	}

	result := &doctorResult{}
	walk := sourcewalk.Options{Follow: sourcewalk.NewFollow(source, nil)}
	output := captureStdout(t, func() { checkUndeclaredSourceLinks(source, walk, result) })
	for _, want := range []string{
		"_dev-skills: followed as a directory (follow_source_links)",
		"gone: not followed: target is missing",
		"loop: not followed: target is the source or a parent of it",
	} {
		if !strings.Contains(output, want) {
			t.Errorf("output missing %q: %s", want, output)
		}
	}
	if strings.Contains(output, "invisible") {
		t.Errorf("enabled follow must not claim links are invisible: %s", output)
	}
	if result.warnings != 2 {
		t.Errorf("want a warning per skipped link, got %+v", result)
	}
}

func TestDoctorBrokenLinksUseSourceDestination(t *testing.T) {
	for _, relative := range []bool{false, true} {
		for _, broken := range []bool{false, true} {
			t.Run(fmt.Sprintf("relative=%t/broken=%t", relative, broken), func(t *testing.T) {
				base := t.TempDir()
				source, target := filepath.Join(base, "source"), filepath.Join(base, "target")
				for _, dir := range []string{source, target} {
					if err := os.MkdirAll(dir, 0755); err != nil {
						t.Fatal(err)
					}
				}
				if err := os.Symlink(filepath.Join(base, "unmounted"), filepath.Join(source, "_dev-skills")); err != nil {
					t.Fatal(err)
				}
				destination := filepath.Join(source, "_dev-skills", "foo")
				if relative {
					var err error
					destination, err = filepath.Rel(target, destination)
					if err != nil {
						t.Fatal(err)
					}
				}
				if err := os.Symlink(destination, filepath.Join(target, "frontmatter-name")); err != nil {
					t.Fatal(err)
				}
				if broken {
					// Its basename resembles a flattened followed skill, but its source is unrelated.
					if err := os.Symlink(filepath.Join(source, "missing"), filepath.Join(target, "_dev-skills__unrelated")); err != nil {
						t.Fatal(err)
					}
				}
				cfg := &config.Config{Source: source, FollowSourceLinks: true, Targets: map[string]config.TargetConfig{"test": {Skills: &config.ResourceTargetConfig{Path: target, TargetNaming: "standard"}}}}
				walk := cfg.SkillsWalk()
				if _, err := sourcewalk.ReadDir(source, walk); err != nil {
					t.Fatal(err)
				}
				result := &doctorResult{}
				output := captureStdout(t, func() { checkBrokenSymlinks(cfg, walk.Follow, result, nil, false) })
				// Sync prunes nothing while a source link is unavailable, so the
				// unrelated broken link is kept too, not an error.
				expectedWarnings := 1
				if broken {
					expectedWarnings = 2
				}
				if result.errors != 0 || result.warnings != expectedWarnings || !strings.Contains(output, "kept until it is back: frontmatter-name") {
					t.Fatalf("misclassified link destinations: %q %+v", output, result)
				}
				if strings.Contains(output, "prune the broken links") {
					t.Fatalf("unavailable link suggested pruning: %s", output)
				}
				if broken && !strings.Contains(output, "kept while a source link is unavailable: _dev-skills__unrelated") {
					t.Fatalf("unrelated link not kept: %s", output)
				}
			})
		}
	}
}

// Sync keeps a broken link skillshare did not create, so doctor must not call
// it an error that `skillshare sync` clears.
func TestCheckBrokenSymlinksSeparatesLinksSkillshareDidNotCreate(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	gone := filepath.Join(t.TempDir(), "gone")
	for _, name := range []string{"ours", "theirs"} {
		if err := os.Symlink(filepath.Join(gone, name), filepath.Join(target, name)); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
	}
	if err := sync.WriteManifest(target, &sync.Manifest{Managed: map[string]string{"ours": "symlink"}}); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Source: source, Targets: map[string]config.TargetConfig{"test": {Skills: &config.ResourceTargetConfig{Path: target}}}}
	result := &doctorResult{}

	output := captureStdout(t, func() { checkBrokenSymlinks(cfg, cfg.SkillsWalk().Follow, result, nil, false) })

	if result.errors != 1 || result.warnings != 1 ||
		!strings.Contains(output, "1 broken symlink: ours") ||
		!strings.Contains(output, "1 broken link skillshare did not create, kept: theirs") {
		t.Fatalf("misclassified broken links: %q %+v", output, result)
	}
}

// Sync prunes nothing while a followed source link is unavailable, so doctor
// must not send the user to sync to remove a removed skill's link.
func TestCheckBrokenSymlinksKeepsLinksWhileSourceIncomplete(t *testing.T) {
	source, target := t.TempDir(), t.TempDir()
	if err := os.Symlink(filepath.Join(t.TempDir(), "unmounted"), filepath.Join(source, "_dev")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := os.Symlink(filepath.Join(source, "removed"), filepath.Join(target, "removed")); err != nil {
		t.Fatal(err)
	}
	if err := sync.WriteManifest(target, &sync.Manifest{Managed: map[string]string{"removed": "symlink"}}); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{Source: source, FollowSourceLinks: true, Targets: map[string]config.TargetConfig{"test": {Skills: &config.ResourceTargetConfig{Path: target}}}}
	walk := cfg.SkillsWalk()
	if _, err := sourcewalk.ReadDir(source, walk); err != nil {
		t.Fatal(err)
	}
	result := &doctorResult{}

	output := captureStdout(t, func() { checkBrokenSymlinks(cfg, walk.Follow, result, nil, true) })

	if result.errors != 0 || result.warnings != 1 || strings.Contains(output, "prune the broken links") ||
		!strings.Contains(output, "kept while a source link is unavailable: removed") {
		t.Fatalf("doctor should keep the link while the source is incomplete: %q %+v", output, result)
	}
}

// Sync prunes a broken link under a name the manifest records once no skill
// maps to that name, also when the record is a copy. Doctor must send the user
// to sync for it, and keep calling the link on a current skill's name theirs.
func TestCheckBrokenSymlinksFollowsWhatSyncPrunes(t *testing.T) {
	for _, mode := range []string{"merge", "copy"} {
		t.Run(mode, func(t *testing.T) {
			source, target := t.TempDir(), t.TempDir()
			gone := filepath.Join(t.TempDir(), "gone")
			for _, name := range []string{"removed", "current"} {
				if err := os.Symlink(filepath.Join(gone, name), filepath.Join(target, name)); err != nil {
					t.Skipf("symlinks unavailable: %v", err)
				}
			}
			if err := sync.WriteManifest(target, &sync.Manifest{Managed: map[string]string{"removed": "abc123", "current": "abc123"}}); err != nil {
				t.Fatal(err)
			}
			cfg := &config.Config{Source: source, Targets: map[string]config.TargetConfig{"test": {Skills: &config.ResourceTargetConfig{Path: target, Mode: mode}}}}
			discovered := []sync.DiscoveredSkill{{SourcePath: filepath.Join(source, "current"), RelPath: "current", FlatName: "current"}}
			result := &doctorResult{}

			output := captureStdout(t, func() { checkBrokenSymlinks(cfg, cfg.SkillsWalk().Follow, result, discovered, true) })

			if result.errors != 1 || result.warnings != 1 ||
				!strings.Contains(output, "1 broken symlink: removed") ||
				!strings.Contains(output, "1 broken link skillshare did not create, kept: current") {
				t.Fatalf("misclassified broken links: %q %+v", output, result)
			}
		})
	}
}

func TestCheckAgentsSource_ReportsLinkedFoldersAndKeepsLinkedFiles(t *testing.T) {
	base := t.TempDir()
	agentsDir := filepath.Join(base, "agents")
	if err := os.MkdirAll(agentsDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(agentsDir, "local.md"), []byte("# Local agent"), 0644); err != nil {
		t.Fatal(err)
	}
	external := filepath.Join(base, "team")
	if err := os.MkdirAll(external, 0755); err != nil {
		t.Fatal(err)
	}
	externalFile := filepath.Join(external, "t.md")
	if err := os.WriteFile(externalFile, []byte("# Team agent"), 0644); err != nil {
		t.Fatal(err)
	}

	// Linked directory and broken link are not followed by agent discovery.
	if err := os.Symlink(external, filepath.Join(agentsDir, "team")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := os.Symlink(filepath.Join(base, "missing"), filepath.Join(agentsDir, "gone")); err != nil {
		t.Fatal(err)
	}
	// Linked .md file is discovered by filepath.Walk, so it counts as an agent
	// and must not be reported as unfollowed.
	if err := os.Symlink(externalFile, filepath.Join(agentsDir, "linked-agent.md")); err != nil {
		t.Fatal(err)
	}

	// Symlinked agents root itself should also work cleanly.
	agentsRootLink := filepath.Join(base, "agents-root-link")
	if err := os.Symlink(agentsDir, agentsRootLink); err != nil {
		t.Fatal(err)
	}

	cfg := &config.Config{AgentsSource: agentsRootLink}
	result := &doctorResult{}
	output := captureStdout(t, func() { checkAgentsSource(cfg, result) })

	if result.errors != 0 || result.warnings != 0 {
		t.Fatalf("agent source links must be informational: %+v", result)
	}
	if !strings.Contains(output, "2 agents") {
		t.Errorf("expected 2 agents (local.md + linked-agent.md), got:\n%s", output)
	}
	wantLinks := map[string]bool{
		"team: not followed by agent discovery; its contents are invisible to skillshare": false,
		"gone: not followed by agent discovery; its contents are invisible to skillshare": false,
	}
	for _, check := range result.checks {
		if check.Name != "agents_source_links" {
			continue
		}
		if check.Status != checkInfo {
			t.Errorf("unexpected status for agents_source_links: %+v", check)
		}
		if _, ok := wantLinks[check.Message]; !ok {
			t.Errorf("unexpected agents_source_links message: %+v", check)
		}
		wantLinks[check.Message] = true
		if !strings.Contains(output, check.Message) {
			t.Errorf("text output missing %q:\n%s", check.Message, output)
		}
	}
	for msg, seen := range wantLinks {
		if !seen {
			t.Errorf("missing agents_source_links check %q", msg)
		}
	}
	if strings.Contains(output, "linked-agent.md") {
		t.Errorf("linked .md file must not be reported as unfollowed:\n%s", output)
	}
}

// Discovery lists a link named *.md as an agent even when its target is missing
// or a folder, so doctor must count it and not call it invisible.
func TestCheckAgentsSource_CountsMarkdownLinksLikeDiscovery(t *testing.T) {
	base := t.TempDir()
	agentsDir := filepath.Join(base, "agents")
	team := filepath.Join(base, "team")
	for _, dir := range []string{agentsDir, team} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	for name, target := range map[string]string{"gone.md": filepath.Join(base, "missing.md"), "folder.md": team} {
		if err := os.Symlink(target, filepath.Join(agentsDir, name)); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
	}
	discovered, err := resource.AgentKind{}.Discover(agentsDir)
	if err != nil {
		t.Fatal(err)
	}

	output := captureStdout(t, func() { checkAgentsSource(&config.Config{AgentsSource: agentsDir}, &doctorResult{}) })

	if want := plural(len(discovered), "agent"); len(discovered) != 2 || !strings.Contains(output, want) {
		t.Errorf("discovery finds %d agents, doctor says:\n%s", len(discovered), output)
	}
	if strings.Contains(output, "Agents link") {
		t.Errorf("discovered .md links must not be reported as invisible:\n%s", output)
	}
}

func TestCheckAgentsSource_NoLinksIsSilent(t *testing.T) {
	agentsDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(agentsDir, "local.md"), []byte("# Local agent"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{AgentsSource: agentsDir}
	result := &doctorResult{}
	output := captureStdout(t, func() { checkAgentsSource(cfg, result) })

	if strings.Contains(output, "Agents link") || strings.Contains(output, "invisible to skillshare") {
		t.Errorf("unexpected link hint when no links exist:\n%s", output)
	}
	for _, check := range result.checks {
		if check.Name == "agents_source_links" {
			t.Errorf("unexpected agents_source_links check: %+v", check)
		}
	}
}
