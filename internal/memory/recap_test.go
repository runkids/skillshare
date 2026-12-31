package memory

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"skillshare/internal/gitenv"
)

var recapNow = time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)

func recapGit(t *testing.T, dir string, at time.Time, args ...string) {
	t.Helper()
	cmd := gitenv.Command(append([]string{"-C", dir, "-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false"}, args...)...)
	stamp := at.Format(time.RFC3339)
	cmd.Env = append(cmd.Env, "GIT_AUTHOR_DATE="+stamp, "GIT_COMMITTER_DATE="+stamp, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
}

func recapFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		path := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func recapKinds(report RecapReport) map[string]string {
	kinds := map[string]string{}
	for _, change := range report.Changes {
		kinds[change.Path] = change.Kind
	}
	return kinds
}

func recapLimits(report RecapReport) []string {
	var codes []string
	for _, limit := range report.Limitations {
		codes = append(codes, limit.Code)
	}
	return codes
}

func TestRecapComparesWithGitBaseline(t *testing.T) {
	repo := t.TempDir()
	root := filepath.Join(repo, "docs", "team memory")
	marker := archivedText("2026-12-30", "Fixed upstream", "")
	body := "# Note\nSECRET-BODY-TEXT stays out of the recap.\n"
	// Git quotes this name in its output. Windows does not allow the quotes themselves.
	unusual := "發版 \"q\".md"
	if runtime.GOOS == "windows" {
		unusual = "發版 q.md"
	}
	recapGit(t, repo, recapNow, "init", "-q")
	recapFiles(t, repo, map[string]string{
		"README.md":                       "# Outside the notes\n",
		"docs/outside.md":                 "# Outside\n",
		"docs/team memory/INDEX.md":       "# Index\n",
		"docs/team memory/same.md":        body,
		"docs/team memory/edit.md":        body,
		"docs/team memory/retire.md":      body,
		"docs/team memory/revive.md":      marker + body,
		"docs/team memory/replace.md":     body,
		"docs/team memory/gone.md":        body,
		"docs/team memory/flip.md":        body,
		"docs/team memory/eol.md":         body,
		"docs/team memory/" + unusual:     body,
		"docs/team memory/.hidden/x.md":   body,
		"docs/team memory/deep/nested.md": body,
	})
	recapGit(t, repo, recapNow.AddDate(0, 0, -20), "add", "-A")
	recapGit(t, repo, recapNow.AddDate(0, 0, -20), "commit", "-q", "-m", "baseline")
	// Inside the period: several commits, of which only the net result counts.
	recapFiles(t, repo, map[string]string{
		"README.md":                     "# Changed outside\n",
		"docs/outside.md":               "# Changed outside\n",
		"docs/team memory/edit.md":      body + "More.\n",
		"docs/team memory/flip.md":      marker + body,
		"docs/team memory/new.md":       body,
		"docs/team memory/retire.md":    marker + body,
		"docs/team memory/.hidden/x.md": body + "changed\n",
	})
	recapGit(t, repo, recapNow.AddDate(0, 0, -3), "add", "-A")
	recapGit(t, repo, recapNow.AddDate(0, 0, -3), "commit", "-q", "-m", "first")
	recapFiles(t, repo, map[string]string{
		"docs/team memory/flip.md":       body,
		"docs/team memory/revive.md":     body,
		"docs/team memory/replace.md":    "---\nstatus: deprecated\nsuperseded_by: new.md\n---\n" + body,
		"docs/team memory/" + unusual:    body + "更多。\n",
		"docs/team memory/eol.md":        strings.ReplaceAll(body, "\n", "\r\n"),
		"docs/team memory/draft.md":      body,
		"docs/team memory/deep/extra.md": body,
	})
	if err := os.Remove(filepath.Join(root, "gone.md")); err != nil {
		t.Fatal(err)
	}
	recapGit(t, repo, recapNow.AddDate(0, 0, -1), "add", "-A", "--", "docs/team memory/flip.md", "docs/team memory/deep")
	recapGit(t, repo, recapNow.AddDate(0, 0, -1), "commit", "-q", "-m", "second")

	report, err := Recap(root, "", 7, recapNow)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"edit.md": "edited", "retire.md": "archived", "revive.md": "restored", "replace.md": "superseded",
		"gone.md": "removed", "new.md": "added", "deep/extra.md": "added", unusual: "edited", "draft.md": "uncommitted",
	}
	if got := recapKinds(report); len(got) != len(want) {
		t.Fatalf("changes: %v", got)
	} else {
		for rel, kind := range want {
			if got[rel] != kind {
				t.Errorf("%s = %q, want %q", rel, got[rel], kind)
			}
		}
	}
	if report.Mode != RecapGit || report.Baseline == "" || !strings.HasPrefix(report.BaselineDate, "2026-12-11") || report.Since != "2026-12-24T12:00:00Z" {
		t.Fatalf("baseline: %+v", report)
	}
	if report.Counts["edited"] != 2 || report.Counts["added"] != 2 || report.Counts["uncommitted"] != 1 || report.Counts["archived"] != 1 {
		t.Fatalf("counts: %v", report.Counts)
	}
	if limits := report.Limitations; len(limits) != 1 || limits[0].Code != "uncommitted" || !slices.Equal(limits[0].Paths, []string{"draft.md"}) {
		t.Fatalf("limits: %+v", limits)
	}
	if data, _ := json.Marshal(report); strings.Contains(string(data), "SECRET-BODY-TEXT") {
		t.Fatal("recap holds note text")
	}
	if len(report.Suggestions) == 0 {
		t.Fatal("no review suggestions from the health checks")
	}

	// A baseline note too large to be a note is never read or classified.
	huge := t.TempDir()
	recapGit(t, huge, recapNow, "init", "-q")
	recapFiles(t, huge, map[string]string{"big.md": strings.Repeat("x", MaxNoteBytes+1), "gone-big.md": strings.Repeat("y", MaxNoteBytes+1), "ok.md": "# Ok\n"})
	recapGit(t, huge, recapNow.AddDate(0, 0, -20), "add", "-A")
	recapGit(t, huge, recapNow.AddDate(0, 0, -20), "commit", "-q", "-m", "baseline")
	recapFiles(t, huge, map[string]string{"big.md": "# Now small\n", "ok.md": "# Ok\nmore\n"})
	if err := os.Remove(filepath.Join(huge, "gone-big.md")); err != nil {
		t.Fatal(err)
	}
	large, err := Recap(huge, "", 7, recapNow)
	if err != nil || large.Mode != RecapGit || len(large.Changes) != 1 || large.Changes[0].Path != "ok.md" ||
		len(large.Limitations) != 1 || large.Limitations[0].Code != "baseline_too_large" || !slices.Equal(large.Limitations[0].Paths, []string{"big.md", "gone-big.md"}) {
		t.Fatalf("oversize baseline: %+v %v", large, err)
	}

	// A baseline before every change in the period is not the start of history.
	wide, err := Recap(root, "", 30, recapNow)
	if err != nil || wide.Mode != RecapGit || wide.Baseline != "" || !slices.Contains(recapLimits(wide), "history_starts_in_period") || recapKinds(wide)["same.md"] != "added" || recapKinds(wide)["gone.md"] != "" {
		t.Fatalf("whole history: %+v %v", wide, err)
	}
	// Nothing happened in the last hours of a short period that starts after the last commit.
	quiet := t.TempDir()
	recapGit(t, quiet, recapNow, "init", "-q")
	recapFiles(t, quiet, map[string]string{"INDEX.md": "# Index\n"})
	recapGit(t, quiet, recapNow.AddDate(0, 0, -20), "add", "-A")
	recapGit(t, quiet, recapNow.AddDate(0, 0, -20), "commit", "-q", "-m", "baseline")
	empty, err := Recap(quiet, "", 7, recapNow)
	if err != nil || empty.Mode != RecapGit || len(empty.Changes) != 0 || len(empty.Counts) != 0 {
		t.Fatalf("empty period: %+v %v", empty, err)
	}
}

func TestRecapNeverRunsRepositoryPrograms(t *testing.T) {
	repo := t.TempDir()
	trap := filepath.Join(t.TempDir(), "ran")
	script := filepath.Join(repo, "trap.sh")
	recapGit(t, repo, recapNow, "init", "-q")
	recapFiles(t, repo, map[string]string{
		"note.md":        "# Note\nfirst\n",
		".gitattributes": "*.md diff=trap filter=trap\n",
		"trap.sh":        "#!/bin/sh\necho ran >> '" + trap + "'\ncat\n",
	})
	if err := os.Chmod(script, 0755); err != nil {
		t.Fatal(err)
	}
	recapGit(t, repo, recapNow.AddDate(0, 0, -20), "add", "-A")
	recapGit(t, repo, recapNow.AddDate(0, 0, -20), "commit", "-q", "-m", "baseline")
	for key, value := range map[string]string{
		"diff.trap.textconv": script, "diff.trap.command": script, "filter.trap.clean": script, "filter.trap.smudge": script,
		"core.fsmonitor": script, "core.hooksPath": repo, "remote.origin.url": "ext::" + script,
	} {
		recapGit(t, repo, recapNow, "config", key, value)
	}
	for _, hook := range []string{"post-index-change", "pre-commit", "reference-transaction", "post-checkout"} {
		recapFiles(t, repo, map[string]string{hook: "#!/bin/sh\necho ran >> '" + trap + "'\n"})
		if err := os.Chmod(filepath.Join(repo, hook), 0755); err != nil {
			t.Fatal(err)
		}
	}
	os.Remove(trap)
	recapFiles(t, repo, map[string]string{"note.md": "# Note\nsecond\n"})
	report, err := Recap(repo, "", 7, recapNow)
	if err != nil || report.Mode != RecapGit || recapKinds(report)["note.md"] != "edited" {
		t.Fatalf("report: %+v %v", report, err)
	}
	if data, err := os.ReadFile(trap); err == nil {
		t.Fatalf("a repository program ran: %s", data)
	}
}

func TestRecapWithoutBaselineListsFileTimesOnly(t *testing.T) {
	recent, old := recapNow.Add(-time.Hour), recapNow.AddDate(0, 0, -30)
	stamp := func(root string, files map[string]time.Time) {
		t.Helper()
		for rel, at := range files {
			recapFiles(t, root, map[string]string{rel: "# " + rel + "\nSECRET-BODY-TEXT\n"})
			if err := os.Chtimes(filepath.Join(root, rel), at, at); err != nil {
				t.Fatal(err)
			}
		}
	}
	plain := t.TempDir()
	stamp(plain, map[string]time.Time{"INDEX.md": old, "new.md": recent, "nested/also new.md": recent, "old.md": old})

	untracked := filepath.Join(t.TempDir(), "repo")
	recapFiles(t, untracked, map[string]string{"README.md": "# Repo\n"})
	recapGit(t, untracked, recapNow, "init", "-q")
	recapGit(t, untracked, old, "add", "-A")
	recapGit(t, untracked, old, "commit", "-q", "-m", "baseline")
	notes := filepath.Join(untracked, "memory")
	stamp(notes, map[string]time.Time{"INDEX.md": old, "new.md": recent})

	unborn := t.TempDir()
	recapGit(t, unborn, recapNow, "init", "-q")
	stamp(unborn, map[string]time.Time{"new.md": recent})

	source := t.TempDir()
	recapGit(t, source, recapNow, "init", "-q")
	for i, day := range []int{-2, -1} {
		recapFiles(t, source, map[string]string{"note.md": strings.Repeat("line\n", i+1)})
		recapGit(t, source, recapNow.AddDate(0, 0, day), "add", "-A")
		recapGit(t, source, recapNow.AddDate(0, 0, day), "commit", "-q", "-m", "change")
	}
	shallow := filepath.Join(t.TempDir(), "shallow")
	recapGit(t, source, recapNow, "clone", "-q", "--depth", "1", "file://"+source, shallow)

	partial := t.TempDir()
	recapGit(t, partial, recapNow, "init", "-q")
	recapFiles(t, partial, map[string]string{"note.md": "# Note\n"})
	recapGit(t, partial, old, "add", "-A")
	recapGit(t, partial, old, "commit", "-q", "-m", "baseline")
	recapGit(t, partial, recapNow, "config", "remote.origin.promisor", "true")
	if err := os.Chtimes(filepath.Join(partial, "note.md"), old, old); err != nil {
		t.Fatal(err)
	}

	for name, tc := range map[string]struct {
		root, reason string
		want         []string
	}{
		"no repository":   {plain, "no_git", []string{"nested/also new.md", "new.md"}},
		"untracked notes": {notes, "untracked_root", []string{"new.md"}},
		"no commit yet":   {unborn, "untracked_root", []string{"new.md"}},
		"shallow clone":   {shallow, "shallow_history", nil},
		"partial clone":   {partial, "partial_clone", nil},
		"missing folder":  {filepath.Join(plain, "absent"), "no_git", nil},
	} {
		report, err := Recap(tc.root, "", 7, recapNow)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		var paths []string
		for _, change := range report.Changes {
			if change.Kind != "modified" || change.ModifiedAt == "" {
				t.Errorf("%s: %+v", name, change)
			}
			paths = append(paths, change.Path)
		}
		if name == "shallow clone" {
			paths = nil // a fresh clone stamps every file with the time of the test
		}
		if report.Mode != RecapFileTimes || report.Baseline != "" || !slices.Equal(paths, tc.want) || !slices.Equal(recapLimits(report), []string{"file_times", tc.reason}) {
			t.Errorf("%s: %+v", name, report)
		}
		for kind := range report.Counts {
			if kind != "modified" {
				t.Errorf("%s: fabricated %s count", name, kind)
			}
		}
		if data, _ := json.Marshal(report); strings.Contains(string(data), "SECRET-BODY-TEXT") {
			t.Errorf("%s: recap holds note text", name)
		}
	}
	for _, days := range []int{0, -1, MaxRecapDays + 1} {
		if _, err := Recap(plain, "", days, recapNow); err == nil {
			t.Errorf("accepted %d days", days)
		}
	}
	if report, err := Recap(plain, "", 1, recapNow.AddDate(0, 0, 10)); err != nil || len(report.Changes) != 0 || len(report.Counts) != 0 {
		t.Fatalf("empty period: %+v %v", report, err)
	}
}

func TestRecapStaysInsideItsScope(t *testing.T) {
	repo := t.TempDir()
	recapGit(t, repo, recapNow, "init", "-q")
	recapFiles(t, repo, map[string]string{"global/INDEX.md": "# Global\n", "project/INDEX.md": "# Project\n", "project-other/INDEX.md": "# Other\n"})
	recapGit(t, repo, recapNow.AddDate(0, 0, -20), "add", "-A")
	recapGit(t, repo, recapNow.AddDate(0, 0, -20), "commit", "-q", "-m", "baseline")
	recapFiles(t, repo, map[string]string{"global/shared.md": "# Shared\n", "project-other/x.md": "# X\n"})
	recapGit(t, repo, recapNow.AddDate(0, 0, -1), "add", "-A")
	recapGit(t, repo, recapNow.AddDate(0, 0, -1), "commit", "-q", "-m", "change")
	project, err := Recap(filepath.Join(repo, "project"), "", 7, recapNow)
	if err != nil || project.Mode != RecapGit || len(project.Changes) != 0 {
		t.Fatalf("project sees other scopes: %+v %v", project, err)
	}
	global, err := Recap(filepath.Join(repo, "global"), "", 7, recapNow)
	if err != nil || len(global.Changes) != 1 || global.Changes[0].Path != "shared.md" {
		t.Fatalf("global: %+v %v", global, err)
	}
}
