package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"skillshare/internal/audit"
	"skillshare/internal/check"
	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/testutil"
)

func TestBatchUpdateTrackedAgents_ConfiguredHosts(t *testing.T) {
	for _, tt := range []struct {
		host, username, tokenVar string
		opts                     install.ParseOptions
	}{
		{"cnb.corp.example", "cnb", "CNB_TOKEN", install.ParseOptions{CNBHosts: []string{"cnb.corp.example"}}},
		{"gitea.corp.example", "x-access-token", "GITEA_TOKEN", install.ParseOptions{GiteaHosts: []string{"gitea.corp.example"}}},
	} {
		t.Run(tt.host, func(t *testing.T) {
			base := t.TempDir()
			remote := testutil.SetupBareRemoteRepo(t, base)
			testutil.SeedRemoteBranch(t, base, remote, "main", map[string]string{"reviewer.md": "# Original agent\n"})
			root := filepath.Join(base, "agents")
			checkout := filepath.Join(root, "_repo")
			// The private transport replaces global Git config; keep checkout
			// line endings stable when it disables the Windows autocrlf default.
			testutil.RunGit(t, "", "clone", "--config", "core.autocrlf=false", remote, checkout)
			before := testutil.RunGit(t, checkout, "rev-parse", "HEAD")
			const updated = "# Updated reviewer\nReview changes carefully.\n"
			seed := filepath.Join(base, "seed-main")
			if err := os.WriteFile(filepath.Join(seed, "reviewer.md"), []byte(updated), 0o644); err != nil {
				t.Fatal(err)
			}
			testutil.RunGit(t, seed, "add", ".")
			testutil.RunGit(t, seed, "commit", "-m", "update reviewer")
			testutil.RunGit(t, seed, "push", "origin", "HEAD:main")
			t.Setenv(tt.tokenVar, "tracked-agent-update-token")
			testutil.ServePrivateGit(t, remote, tt.username, "tracked-agent-update-token")
			cloneURL := "https://" + tt.host + "/org/repo.git"
			testutil.RunGit(t, checkout, "remote", "set-url", "origin", cloneURL)
			store := install.NewMetadataStore()
			store.Set("_repo", &install.MetadataEntry{Source: cloneURL, Kind: "agent", Tracked: true, Branch: "main"})
			if err := store.Save(root); err != nil {
				t.Fatal(err)
			}
			agents := []check.AgentCheckResult{{Name: "_repo/reviewer.md", RepoPath: checkout, RepoURL: cloneURL}}
			items, count, failed := batchUpdateAgents(root, agents, &updateAgentArgs{}, "", false, tt.opts)
			if count != 1 || failed != 0 {
				t.Fatalf("tracked agent update: updated=%d, failed=%d, items=%+v", count, failed, items)
			}
			if body, err := os.ReadFile(filepath.Join(checkout, "reviewer.md")); err != nil || string(body) != updated {
				t.Fatalf("updated agent content = %q, error = %v", body, err)
			}
			if after := testutil.RunGit(t, checkout, "rev-parse", "HEAD"); after == before {
				t.Fatal("tracked checkout did not advance to the updated revision")
			}
		})
	}
}

func TestIsSecurityError(t *testing.T) {
	tests := []struct {
		err  error
		want bool
	}{
		{nil, false},
		{fmt.Errorf("connection timeout"), false},
		{fmt.Errorf("skill not found"), false},
		{fmt.Errorf("has uncommitted changes"), false},

		// Sentinel-based detection
		{fmt.Errorf("security audit failed: scan error: %w", audit.ErrBlocked), true},
		{fmt.Errorf("post-update audit failed: scan error — rolled back: %w", audit.ErrBlocked), true},
		{fmt.Errorf("rollback failed: permission denied: %w", audit.ErrBlocked), true},
		{audit.ErrBlocked, true},

		// Wrapped sentinel
		{fmt.Errorf("outer: %w", fmt.Errorf("inner: %w", audit.ErrBlocked)), true},

		// An install audit that could not run blocks the update too
		{fmt.Errorf("outer: %w", install.ErrAuditScanFailed), true},

		// Non-sentinel errors with similar text should NOT match
		{fmt.Errorf("security audit something"), false},
		{fmt.Errorf("was rolled back successfully"), false},
	}

	for _, tt := range tests {
		name := "nil"
		if tt.err != nil {
			name = tt.err.Error()
			if len(name) > 60 {
				name = name[:60]
			}
		}
		t.Run(name, func(t *testing.T) {
			got := isSecurityError(tt.err)
			if got != tt.want {
				t.Errorf("isSecurityError(%v) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}

func TestParseUpdateArgs_ThresholdAlias(t *testing.T) {
	opts, showHelp, err := parseUpdateArgs([]string{"--all", "-T", "h"})
	if err != nil {
		t.Fatalf("parseUpdateArgs returned error: %v", err)
	}
	if showHelp {
		t.Fatal("expected showHelp=false")
	}
	if opts.threshold != audit.SeverityHigh {
		t.Fatalf("expected threshold=%s, got %s", audit.SeverityHigh, opts.threshold)
	}
}

func TestParseUpdateArgs_InvalidThreshold(t *testing.T) {
	_, showHelp, err := parseUpdateArgs([]string{"--all", "--threshold", "urgent"})
	if err == nil {
		t.Fatal("expected error for invalid threshold")
	}
	if showHelp {
		t.Fatal("expected showHelp=false on invalid threshold")
	}
}

// --- updatableItems tests ---

// setupTrackedRepo creates a fake tracked repo (_-prefixed dir with .git).
func setupTrackedRepo(t *testing.T, sourceDir, name string) {
	t.Helper()
	repoDir := filepath.Join(sourceDir, name)
	os.MkdirAll(filepath.Join(repoDir, ".git"), 0755)
	os.WriteFile(filepath.Join(repoDir, "SKILL.md"), []byte("# "+name), 0644)
}

// setupUpdatableSkill creates a skill with .skillshare-meta.json containing a Source.
func setupUpdatableSkill(t *testing.T, sourceDir, name string) {
	t.Helper()
	dir := filepath.Join(sourceDir, name)
	os.MkdirAll(dir, 0755)
	os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("# "+name), 0644)
	store, _ := install.LoadMetadata(sourceDir)
	store.Set(name, &install.MetadataEntry{Source: "github.com/test/" + name, Type: "github"})
	store.Save(sourceDir)
}

func setupSyncedRepo(t *testing.T, src, name string) {
	t.Helper()
	setupUpdatableSkill(t, src, name)
	store, _ := install.LoadMetadata(src)
	store.Get(name).Type = "" // a tracked repo's record has none
	if err := store.Save(src); err != nil {
		t.Fatal(err)
	}
}

func TestUpdatableItems_GlobRepoWithoutTrackedFlag(t *testing.T) {
	src := t.TempDir()
	setupSyncedRepo(t, src, "_team")
	matches := newUpdatableItems(src).byGlob("_t*")
	if len(matches) != 1 || !matches[0].isRepo || matches[0].name != "_team" {
		t.Fatalf("expected only the missing repo, got %+v", matches)
	}
}

func TestUpdatableItems_GlobMatchesTrackedRepos(t *testing.T) {
	src := t.TempDir()
	setupTrackedRepo(t, src, "_team-auth")
	setupTrackedRepo(t, src, "_team-db")
	setupTrackedRepo(t, src, "_other-repo")

	matches := newUpdatableItems(src).byGlob("_team-*")
	if len(matches) != 2 {
		t.Fatalf("expected 2 matches, got %d", len(matches))
	}
	for _, m := range matches {
		if !m.isRepo {
			t.Errorf("%s should be marked as repo", m.name)
		}
	}
}

func TestUpdatableItems_GlobMatchesUpdatableSkills(t *testing.T) {
	src := t.TempDir()
	setupUpdatableSkill(t, src, "core-auth")
	setupUpdatableSkill(t, src, "core-db")
	setupUpdatableSkill(t, src, "utils")

	items := newUpdatableItems(src)
	matches := items.byGlob("core-*")
	if len(matches) != 2 {
		t.Fatalf("expected 2 matches, got %d", len(matches))
	}
	for _, m := range matches {
		named, err := items.byBasename(m.name)
		if err != nil || named.meta == nil || m.meta == nil || named.meta.Source != m.meta.Source {
			t.Errorf("expected matching metadata for %s by name and glob, err = %v", m.name, err)
		}
		if m.isRepo {
			t.Errorf("%s should not be marked as repo", m.name)
		}
	}
}

func TestUpdatableItems_GlobCaseInsensitive(t *testing.T) {
	src := t.TempDir()
	setupUpdatableSkill(t, src, "Core-Auth")
	setupUpdatableSkill(t, src, "core-db")

	matches := newUpdatableItems(src).byGlob("CORE-*")
	if len(matches) != 2 {
		t.Fatalf("expected 2 case-insensitive matches, got %d", len(matches))
	}
}

func TestUpdatableItems_GlobNoMatch(t *testing.T) {
	src := t.TempDir()
	setupUpdatableSkill(t, src, "utils")

	matches := newUpdatableItems(src).byGlob("core-*")
	if len(matches) != 0 {
		t.Errorf("expected 0 matches, got %d", len(matches))
	}
}

func TestUpdatableItems_GlobSortedByName(t *testing.T) {
	src := t.TempDir()
	setupUpdatableSkill(t, src, "z-skill")
	setupUpdatableSkill(t, src, "a-skill")
	setupUpdatableSkill(t, src, "m-skill")

	matches := newUpdatableItems(src).byGlob("*-skill")
	if len(matches) != 3 {
		t.Fatalf("expected 3 matches, got %d", len(matches))
	}
	if matches[0].name > matches[1].name || matches[1].name > matches[2].name {
		t.Errorf("results not sorted: %s, %s, %s", matches[0].name, matches[1].name, matches[2].name)
	}
}

// A skill named like a pattern must not send its update to the skill the pattern
// matches: with --force that skill's edits would be lost.
func TestExpandUpdateGlob_ExactNameWins(t *testing.T) {
	src := t.TempDir()
	for _, name := range []string{"team/b[2]", "team/b2", "x/c[1]", "y/c[1]", "x/c1", "d1", "e[1]", "e1"} {
		setupUpdatableSkill(t, src, name)
	}
	setupTrackedRepo(t, src, "org/_r[1]")
	setupTrackedRepo(t, src, "_r1")
	setupUpdatableSkill(t, src, "f1")
	setupUpdatableSkill(t, src, "h1")
	if err := os.MkdirAll(filepath.Join(src, "team", "h[1]"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "team", "h[1]", "SKILL.md"), []byte("# h"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "f[1]"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(src, "d[1]"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "d[1]", "SKILL.md"), []byte("# d"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		pattern, want, warning string
	}{
		{"b[2]", "team/b[2]", ""},
		{"team/b[2]/", "team/b[2]", ""}, // as shell completion writes it
		{"e[1]", "e[1]", ""},
		{"_r[1]", "org/_r[1]", ""},
		{"r[1]", "org/_r[1]", ""},
		{"c[1]", "", "matches multiple items"},
		{"d[1]", "", "local skill, nothing to update"},
		{"h[1]", "", "not found as tracked repo or skill with metadata"}, // team/h[1] has no record
		{"f[1]", "f1", ""},                                               // f[1] is a file, not a skill
		{"[bd][12]", "d1 team/b2", ""},
		{"*/..", "", "no skills match pattern"}, // not the whole source
	} {
		var warnings, got []string
		for _, m := range newUpdatableItems(src).expandUpdateGlob(tc.pattern, &warnings) {
			got = append(got, m.name)
		}
		if strings.Join(got, " ") != tc.want {
			t.Errorf("%s matched %v, want %q", tc.pattern, got, tc.want)
		}
		if w := strings.Join(warnings, "; "); (w == "") != (tc.warning == "") || !strings.Contains(w, tc.warning) {
			t.Errorf("%s: warnings = %q, want %q", tc.pattern, w, tc.warning)
		}
	}
}

// Issue 1449: check and update read the source again for every name.
func TestUpdatableItems_ReadsTheSourceOnce(t *testing.T) {
	src := t.TempDir()
	setupTrackedRepo(t, src, "org/_team")
	setupUpdatableSkill(t, src, "frontend/ui")
	setupUpdatableSkill(t, src, "backend/ui")
	setupUpdatableSkill(t, src, "frontend/forms")
	setupSyncedRepo(t, src, "org/_synced")

	items := newUpdatableItems(src)
	if items.store == nil || items.loaded {
		t.Fatal("expected metadata without loading tracked repos and skills")
	}
	if m, err := items.byBasename("forms"); err != nil || m.name != "frontend/forms" {
		t.Fatalf("forms = %+v, %v", m, err)
	}
	if err := os.RemoveAll(src); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"frontend/ui": "frontend/ui", "backend/ui/": "backend/ui", "team": "org/_team", "org/_team": "org/_team"} {
		m, err := items.byBasename(name)
		if err != nil || m.name != want || m.path != filepath.Join(src, want) || m.isRepo != (want == "org/_team") {
			t.Errorf("%s = %+v, %v; want %s", name, m, err, want)
		}
		if !m.isRepo && (m.meta == nil || m.meta.Source != "github.com/test/"+want) {
			t.Errorf("%s: install record = %+v, want the one of %s", name, m.meta, want)
		}
	}
	if m, err := items.byBasename("synced"); err != nil || !m.isRepo || m.name != "org/_synced" {
		t.Errorf("synced = %+v, %v", m, err)
	}
	if got := items.byGlob("_syn*"); len(got) != 1 || got[0].name != "org/_synced" {
		t.Errorf("_syn* = %+v", got)
	}
	if _, err := items.byBasename("ui"); err == nil || !strings.Contains(err.Error(), "matches multiple items") {
		t.Errorf("ui: err = %v, want both skills listed", err)
	}
	if _, err := items.byBasename("missing"); err == nil {
		t.Error("missing: want an error")
	}
	if got := items.byGlob("u*"); len(got) != 2 || got[0].meta == nil || got[1].meta == nil {
		t.Errorf("u* = %+v, want both ui skills with cached metadata", got)
	}
}

// An unprefixed git checkout is not a tracked repo: a group walk updates it as
// the regular skill its metadata describes, beside the _-prefixed repos (#476).
func TestResolveGroupUpdatable_UnprefixedCheckoutIsRegularSkill(t *testing.T) {
	src := t.TempDir()
	setupTrackedRepo(t, src, "org/_team")
	setupUpdatableSkill(t, src, "org/solo")
	// A submodule or worktree has a .git file, not a directory.
	if err := os.WriteFile(filepath.Join(src, "org", "solo", ".git"), []byte("gitdir: ../../elsewhere\n"), 0644); err != nil {
		t.Fatal(err)
	}

	matches, err := resolveGroupUpdatable("org", src)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]updateTarget{}
	for _, m := range matches {
		got[filepath.ToSlash(m.name)] = m
	}
	if len(got) != 2 || !got["org/_team"].isRepo || got["org/solo"].isRepo || got["org/solo"].meta == nil {
		t.Fatalf("matches = %+v, want org/_team as repo and org/solo as skill with metadata", matches)
	}
}

func TestIsGroupDir_UnprefixedCheckoutIsGroup(t *testing.T) {
	src := t.TempDir()
	os.MkdirAll(filepath.Join(src, "bundle", ".git"), 0755)
	setupTrackedRepo(t, src, "_team")
	store, _ := install.LoadMetadata(src)

	if !isGroupDir("bundle", src, store) {
		t.Error("an unprefixed checkout is a group, not a tracked repo")
	}
	if isGroupDir("_team", src, store) {
		t.Error("a _-prefixed checkout is a tracked repo, not a group")
	}
}

func TestCompactBlockedUpdateMessage_ShowsScanFailure(t *testing.T) {
	msg := "audit scan failed: load rules: bad regex\n\nFix the cause or use --skip-audit to bypass scanning"
	if got := compactBlockedUpdateMessage(msg); got != "audit scan failed: load rules: bad regex" {
		t.Fatalf("compactBlockedUpdateMessage() = %q", got)
	}
}

// markBundleSkill records name as owned by the unpacked plugin bundle "demo".
func markBundleSkill(t *testing.T, sourceDir, name string) {
	t.Helper()
	store, err := install.LoadMetadata(sourceDir)
	if err != nil {
		t.Fatal(err)
	}
	store.Get(name).Bundle = "demo"
	if err := store.Save(sourceDir); err != nil {
		t.Fatal(err)
	}
}

func wantBundleRefusal(t *testing.T, output string, err error) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), `unpacked plugin "demo"`) || !strings.Contains(err.Error(), "skillshare plugin update demo") {
		t.Fatalf("err = %v, want a refusal naming bundle demo\n%s", err, output)
	}
}

func TestUpdate_RefusesABundleSkillByName(t *testing.T) {
	for _, project := range []bool{false, true} {
		for _, name := range []string{"a", "./a"} {
			t.Run(fmt.Sprintf("project=%v %s", project, name), func(t *testing.T) {
				f := newDiscoverFixture(t, project, []string{"a"}, "")
				markBundleSkill(t, f.source, "a")

				output, err := f.update(t, name)

				// Like a name that is not found, the refusal is a warning; with
				// nothing left to update the command fails.
				if err == nil || !strings.Contains(output, `unpacked plugin "demo"`) || !strings.Contains(output, "skillshare plugin update demo") {
					t.Fatalf("err = %v, want a failed update that names bundle demo\n%s", err, output)
				}
			})
		}
	}
}

func TestResolveGroupUpdatable_SkipsBundleSkills(t *testing.T) {
	src := t.TempDir()
	setupUpdatableSkill(t, src, "org/solo")
	setupUpdatableSkill(t, src, "org/bundled")
	markBundleSkill(t, src, "org/bundled")

	matches, err := resolveGroupUpdatable("org", src)
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 1 || filepath.ToSlash(matches[0].name) != "org/solo" {
		t.Fatalf("matches = %+v, want only org/solo", matches)
	}
}

func TestUpdateTargetForDir_FolderInstall(t *testing.T) {
	for name, tc := range map[string]struct {
		change  func(t *testing.T, dir string, entry *install.MetadataEntry)
		want    bool
		warning string
	}{
		"unchanged": {func(*testing.T, string, *install.MetadataEntry) {}, true, ""},
		"installed with a .git file": {func(t *testing.T, dir string, entry *install.MetadataEntry) {
			if err := os.WriteFile(filepath.Join(dir, "alpha", ".git"), []byte("gitdir: /elsewhere"), 0o644); err != nil {
				t.Fatal(err)
			}
			entry.FileHashes["alpha/.git"] = "sha256:x"
		}, true, ""},
		"bundle":              {func(_ *testing.T, _ string, entry *install.MetadataEntry) { entry.Bundle = "demo" }, false, ""},
		"missing tracked one": {func(_ *testing.T, _ string, entry *install.MetadataEntry) { entry.Tracked = true }, false, ""},
		"unreadable": {func(t *testing.T, dir string, _ *install.MetadataEntry) {
			if runtime.GOOS == "windows" || os.Geteuid() == 0 {
				t.Skip("needs a folder that cannot be read")
			}
			locked := filepath.Join(dir, "alpha")
			if err := os.Chmod(locked, 0); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
		}, false, "pack was not updated: it cannot be read: "},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			dir := filepath.Join(root, "pack")
			if err := os.MkdirAll(filepath.Join(dir, "alpha"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "alpha", "SKILL.md"), []byte("# Alpha"), 0o644); err != nil {
				t.Fatal(err)
			}
			store := install.NewMetadataStore()
			entry := &install.MetadataEntry{Source: "/src/pack", FileHashes: map[string]string{"alpha/SKILL.md": "sha256:x"}}
			store.Set("pack", entry)
			tc.change(t, dir, entry)

			var refused refusedFolders
			_, ok, warning := refused.updateTargetForDir(root, dir, store, nil, nil, install.ParseOptions{})
			if ok != tc.want || !strings.HasPrefix(warning, tc.warning) || (warning == "") != (tc.warning == "") {
				t.Errorf("updateTargetForDir = %v, %q; want %v, %q", ok, warning, tc.want, tc.warning)
			}
		})
	}
}

func TestResolveGroupUpdatable_SkipsStagingDirs(t *testing.T) {
	src := t.TempDir()
	os.MkdirAll(filepath.Join(src, "org", "_repo", ".git"), 0755)
	os.MkdirAll(filepath.Join(src, "org", ".skillshare-pack.old.dnrfdebdvb94", "_repo", ".git"), 0755)

	matches, err := resolveGroupUpdatable("org", src)
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 1 || filepath.ToSlash(matches[0].name) != "org/_repo" {
		t.Errorf("matches = %+v, want only org/_repo", matches)
	}
}

func TestResolveInstallSource_RefusesABundleSkill(t *testing.T) {
	f := newDiscoverFixture(t, false, []string{"a"}, "")
	markBundleSkill(t, f.source, "a")

	_, _, err := resolveInstallSource("a", install.InstallOptions{Update: true}, &config.Config{Source: f.source})

	wantBundleRefusal(t, "", err)
}

// A nested bundle skill name also parses as a GitHub owner/repo shorthand.
func TestResolveInstallSource_RefusesANestedBundleSkill(t *testing.T) {
	src := t.TempDir()
	setupUpdatableSkill(t, src, "org/solo")
	markBundleSkill(t, src, "org/solo")

	_, _, err := resolveInstallSource("org/solo", install.InstallOptions{Update: true}, &config.Config{Source: src})

	wantBundleRefusal(t, "", err)
}

// A bundle skill in a folder is refused by its bare name too.
func TestResolveInstallSource_RefusesABundleSkillInAFolderByName(t *testing.T) {
	src := t.TempDir()
	setupUpdatableSkill(t, src, "org/solo")
	markBundleSkill(t, src, "org/solo")

	_, _, err := resolveInstallSource("solo", install.InstallOptions{Update: true}, &config.Config{Source: src})

	wantBundleRefusal(t, "", err)
}

// What owner/name means in an update depends on what is installed and on the
// flags: the installed skill, or the GitHub repository.
func TestResolveInstallSource_UpdateByPathOrRepository(t *testing.T) {
	src := t.TempDir()
	setupUpdatableSkill(t, src, "tools/docx")
	setupUpdatableSkill(t, src, "pdf")
	setupUpdatableSkill(t, src, "a/csv")
	setupUpdatableSkill(t, src, "b/csv")
	store, err := install.LoadMetadata(src)
	if err != nil {
		t.Fatal(err)
	}
	docx := store.GetByPath("tools/docx")
	docx.Source, docx.RepoURL, docx.Branch = "github.com/acme/docx", "ssh://git@github.com:22/acme/docx.git", "dev"
	store.GetByPath("a/csv").RepoURL = "ssh://git@github.com/team/csv.git"
	store.GetByPath("b/csv").RepoURL = "https://github.com/acme/csv.git"
	store.Set("tools/kept", &install.MetadataEntry{Group: "tools"})
	if err := store.Save(src); err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		name, arg   string
		opts        install.InstallOptions
		fromRecord  bool
		wantErr     string
		wantInstall string // source.Name when fromRecord
	}{
		{name: "path", arg: "tools/docx", fromRecord: true, wantInstall: "tools/docx"},
		{name: "path with a slash at the end", arg: "tools/docx/", fromRecord: true, wantInstall: "tools/docx"},
		{name: "a skill kept from a removed plugin", arg: "tools/kept", wantErr: "'tools/kept' has no metadata"},
		{name: "wrong folder", arg: "tols/docx", wantErr: "is installed at 'tools/docx'"},
		{name: "wrong folder, several with the name", arg: "tols/csv", wantErr: "'a/csv', 'b/csv'. For the GitHub repository, use its URL: https://github.com/tols/csv.git"},
		{name: "an address, not a folder", arg: "git@github.com:tols/csv"},
		{name: "a bare name of several", arg: "csv", wantErr: "matches several installed skills: a/csv, b/csv"},
		{name: "its own repository", arg: "acme/docx"},
		{name: "the repository of one of several", arg: "acme/csv"},
		{name: "the repository of another, over ssh", arg: "team/csv"},
		{name: "a repository named like a top-level skill", arg: "acme/pdf"},
		{name: "a repository with no such skill", arg: "acme/other"},
		{name: "wrong folder, but a place is named", arg: "tols/docx", opts: install.InstallOptions{Into: "new"}},
		{name: "a skill picked from the repository", arg: "tools/docx", opts: install.InstallOptions{Skills: []string{"x"}}},
		{name: "agents of the repository", arg: "tools/docx", opts: install.InstallOptions{Kind: "agent"}},
		{name: "the repository tracked", arg: "tools/docx", opts: install.InstallOptions{Track: true}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tt.opts.Update = true
			source, fromRecord, err := resolveInstallSource(tt.arg, tt.opts, &config.Config{Source: src})
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil || fromRecord != tt.fromRecord {
				t.Fatalf("from the record = %v, err = %v; want %v", fromRecord, err, tt.fromRecord)
			}
			if fromRecord && (source.Name != tt.wantInstall || source.Branch != "dev") {
				t.Errorf("name = %q, branch = %q; want %q on dev", source.Name, source.Branch, tt.wantInstall)
			}
		})
	}
}

// check <bundle-skill> names the bundle instead of saying the skill is not found.
func TestCheckFiltered_NamesTheBundleOfABundleSkill(t *testing.T) {
	src := t.TempDir()
	setupUpdatableSkill(t, src, "a")
	markBundleSkill(t, src, "a")

	for _, name := range []string{"a", "./a"} {
		var err error
		out := captureStdoutStderr(t, func() { err = runCheckFiltered(src, "", &checkOptions{names: []string{name}}) })

		if !strings.Contains(out, "skillshare plugin check demo") {
			t.Errorf("%s: err = %v, want a pointer to plugin check demo\n%s", name, err, out)
		}
	}
}

// An update that fails after it started keeps its counts and names the error.
func TestUpdateOutputJSON_ReportsTheError(t *testing.T) {
	output := captureStdout(t, func() {
		_ = updateOutputJSON(&updateResult{updated: 1}, false, false, time.Now(), fmt.Errorf("1 repo failed"))
	})
	var out updateJSONOutput
	if err := json.Unmarshal([]byte(output), &out); err != nil {
		t.Fatalf("invalid output: %v\n%s", err, output)
	}
	if out.Error != "1 repo failed" || out.Updated != 1 {
		t.Errorf("error = %q, updated = %d; want the error and the count\n%s", out.Error, out.Updated, output)
	}
}

// An agent update that fails keeps its items and names the error.
func TestUpdateAgentsOutputJSON_ReportsTheError(t *testing.T) {
	items := []agentUpdateItem{{Name: "tutor", Status: "failed"}}
	output := captureStdout(t, func() {
		_ = updateAgentsOutputJSON(items, false, time.Now(), fmt.Errorf("1 agent(s) could not be checked"))
	})
	var out struct {
		Agents []agentUpdateItem `json:"agents"`
		Error  string            `json:"error"`
	}
	if err := json.Unmarshal([]byte(output), &out); err != nil {
		t.Fatalf("invalid output: %v\n%s", err, output)
	}
	if out.Error != "1 agent(s) could not be checked" || len(out.Agents) != 1 {
		t.Errorf("error = %q, agents = %d; want the error and the item\n%s", out.Error, len(out.Agents), output)
	}
}

func TestBatchUpdateReportsNestedSkill(t *testing.T) {
	root := t.TempDir()
	setupUpdatableSkill(t, root, "tools")
	setupUpdatableSkill(t, root, "tools/notes")
	upstream := filepath.Join(t.TempDir(), "tools")
	writeTestFile(t, upstream, "SKILL.md", "# tools")
	store, err := install.LoadMetadata(root)
	if err != nil {
		t.Fatal(err)
	}
	store.Set("tools", &install.MetadataEntry{Source: upstream, Type: "local"})
	if err := store.Save(root); err != nil {
		t.Fatal(err)
	}
	target := updateTarget{name: "tools", path: filepath.Join(root, "tools"), meta: store.Get("tools")}
	uc := &updateContext{sourcePath: root, opts: &updateOptions{}}
	result, err := executeBatchUpdate(uc, []updateTarget{target})
	if err == nil || result.skipped != 1 || len(result.items) != 1 || result.items[0].Status != "failed" || !strings.Contains(result.items[0].Error, "tools/notes") {
		t.Errorf("result = %+v, err = %v", result, err)
	}
}

// Skills from one repository are updated together, through another path than local ones.
func TestBatchUpdateReportsNestedSkill_SameRepo(t *testing.T) {
	root, repo := t.TempDir(), t.TempDir()
	writeTestFile(t, filepath.Join(repo, "tools"), "SKILL.md", "# new")
	testutil.RunGit(t, repo, "init", "-q")
	testutil.ConfigureGitUser(t, repo)
	testutil.RunGit(t, repo, "add", ".")
	testutil.RunGit(t, repo, "commit", "-qm", "add")
	setupUpdatableSkill(t, root, "tools")
	setupUpdatableSkill(t, root, "tools/notes")
	store, err := install.LoadMetadata(root)
	if err != nil {
		t.Fatal(err)
	}
	url := "file://" + filepath.ToSlash(repo)
	store.Set("tools", &install.MetadataEntry{Source: url + "//tools", Type: "git-https", RepoURL: url, Subdir: "tools", Version: "old"})
	if err := store.Save(root); err != nil {
		t.Fatal(err)
	}
	target := updateTarget{name: "tools", path: filepath.Join(root, "tools"), meta: store.Get("tools")}
	result, err := executeBatchUpdate(&updateContext{sourcePath: root, opts: &updateOptions{}}, []updateTarget{target})
	if err == nil || result.skipped != 1 || len(result.items) != 1 || !strings.Contains(result.items[0].Error, "tools/notes") {
		t.Errorf("result = %+v, err = %v", result, err)
	}
}

func TestUpdateSkipsUnownedNamesake(t *testing.T) {
	root := t.TempDir()
	testutil.SetIsolatedXDG(t, root)
	t.Setenv("SKILLSHARE_CONFIG", filepath.Join(root, "config.yaml"))
	src := filepath.Join(root, "skills")
	if err := (&config.Config{Source: src}).Save(); err != nil {
		t.Fatal(err)
	}
	setupUpdatableSkill(t, src, "notes")
	writeSkill(t, filepath.Join(src, "tools"), "notes")
	matches, err := resolveGroupUpdatable("tools", src)
	if err != nil || len(matches) != 0 {
		t.Errorf("group matches = %v, err = %v", matches, err)
	}
	output := captureStdoutStderr(t, func() {
		if err := cmdUpdate([]string{"-g", "--all", "--dry-run"}); err != nil {
			t.Errorf("update --all: %v", err)
		}
	})
	if !strings.Contains(output, "notes") || strings.Contains(output, filepath.Join("tools", "notes")) {
		t.Errorf("expected only top-level notes: %s", output)
	}
	output = captureStdoutStderr(t, func() {
		if err := cmdUpdate([]string{"-g", "tools/notes", "--force", "--dry-run"}); err == nil {
			t.Error("named update accepted an unowned skill")
		}
	})
	if !strings.Contains(output, "'tools/notes' not found as tracked repo or skill with metadata") {
		t.Errorf("unexpected named update response: %s", output)
	}
}

func TestUpdateBatchLockedCheckout(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	repo := filepath.Join(sb.SourcePath, "_locked")
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0755); err != nil {
		t.Fatal(err)
	}
	unlock, err := install.LockCheckout(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()

	src := filepath.Join(sb.Root, "notes")
	dst := filepath.Join(sb.SourcePath, "notes")
	sb.WriteFile(filepath.Join(src, "SKILL.md"), "# Latest")
	sb.WriteFile(filepath.Join(dst, "SKILL.md"), "# Original")
	uc := &updateContext{sourcePath: sb.SourcePath, opts: &updateOptions{skipAudit: true}}
	targets := []updateTarget{
		{name: "_locked", path: repo, isRepo: true},
		{name: "notes", path: dst, meta: &install.MetadataEntry{Source: src}},
	}
	// Advance the checkout lock timeout on a virtual clock.
	synctest.Test(t, func(t *testing.T) {
		result, err := executeBatchUpdate(uc, targets)
		if err == nil || len(result.items) != 2 || result.items[0].Status != "failed" || !strings.Contains(result.items[0].Error, "still updating") {
			t.Errorf("expected lock failure, got items %+v, err %v", result.items, err)
		}
		if result.updated != 1 || sb.ReadFile(filepath.Join(dst, "SKILL.md")) != "# Latest" {
			t.Error("notes should still update")
		}
	})
}

// A folder the user names wins over the one the skill is in.
func TestUseRecordedFolder(t *testing.T) {
	for into, want := range map[string]string{"": "org/tools", "new": "new"} {
		source, opts := &install.Source{Name: "org/tools/docx"}, install.InstallOptions{Into: into}

		useRecordedFolder(source, &opts)

		if source.Name != "docx" || opts.Into != want {
			t.Errorf("--into %q: name = %q, into = %q; want docx in %q", into, source.Name, opts.Into, want)
		}
	}
}

func TestIsGroupDir_ExplicitRootWithoutSkillFile(t *testing.T) {
	src := t.TempDir()
	if err := os.Mkdir(filepath.Join(src, "notes"), 0o755); err != nil {
		t.Fatal(err)
	}
	store := install.NewMetadataStore()
	store.Set("notes", &install.MetadataEntry{Source: "github.com/example/notes"})

	if isGroupDir("./notes", src, store) {
		t.Error("./notes is an installed skill even without SKILL.md")
	}
}

// ./name is the item at the top of the source, never a namesake in a folder.
func TestUpdatableItems_ExplicitRoot(t *testing.T) {
	src := t.TempDir()
	for _, name := range []string{"notes", "team/notes", "team/nested"} {
		setupUpdatableSkill(t, src, name)
	}
	for _, name := range []string{"_notes", "_docs", "team/_docs"} {
		setupTrackedRepo(t, src, name)
	}
	setupSyncedRepo(t, src, "_absent")
	setupSyncedRepo(t, src, "team/_absent")
	setupSyncedRepo(t, src, "team/_elsewhere")

	for input, want := range map[string]string{
		"./notes": "notes", ".//notes/": "notes", "./_notes": "_notes", "./docs": "_docs", "./absent": "_absent",
		"./nested": "", "./elsewhere": "",
	} {
		m, err := newUpdatableItems(src).byBasename(input)
		if (err != nil) != (want == "") || m.name != want {
			t.Errorf("%s = %q, %v; want %q", input, m.name, err, want)
		}
		if want == "notes" && m.meta == nil {
			t.Errorf("%s has no install record, so an update would overwrite local edits", input)
		}
	}
}

// Project update resolves names on its own, so the same rule is checked there.
func TestUpdateProject_ExplicitRootIgnoresNestedItems(t *testing.T) {
	f := newDiscoverFixture(t, true, nil, "")
	setupSyncedRepo(t, f.source, "team/_absent")
	setupUpdatableSkill(t, f.source, "team/core-one")

	for name, want := range map[string]string{"./absent": "skill 'absent' not found", "./core-*": "no skills match pattern"} {
		if output, err := f.update(t, name, "--dry-run"); err == nil || !strings.Contains(output, want) {
			t.Errorf("%s: err = %v, want %q\n%s", name, err, want, output)
		}
	}
}

func TestSuggestedName(t *testing.T) {
	src := t.TempDir()
	for _, name := range []string{"notes", "team/notes", "solo"} {
		setupUpdatableSkill(t, src, name)
	}

	for name, want := range map[string]string{"notes": "./notes", "team/notes": "team/notes", "solo": "solo"} {
		if got := suggestedName(src, name, nil); got != want {
			t.Errorf("suggestedName(%s) = %s, want %s", name, got, want)
		}
	}
}
