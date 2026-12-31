//go:build !online

package integration

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"skillshare/internal/config"
	"skillshare/internal/memory"
	"skillshare/internal/oplog"
	"skillshare/internal/testutil"
)

func TestExtrasMemory_GlobalWorkflow(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	sb.RunCLI("extras", "memory", "init", "-g").AssertSuccess(t)
	sb.RunCLI("extras", "memory", "show", "index.md", "-g").AssertOutputContains(t, "[Lessons learned](learned.md)")
	sb.RunCLI("extras", "memory", "show", "learned.md", "-g").AssertOutputContains(t, "Evidence:")
	input := filepath.Join(sb.Home, "note.md")
	os.WriteFile(input, []byte("# Build\nUse the devcontainer.\n"), 0644)
	sb.RunCLI("extras", "memory", "write", "build.md", "--from", input, "-g").AssertSuccess(t)
	sb.RunCLI("extras", "memory", "list", "--search", "devcontainer", "--json", "-g").AssertOutputContains(t, "build.md")
	sb.RunCLI("extras", "memory", "show", "build.md", "-g").AssertOutputContains(t, "# Build")
	sb.RunCLI("extras", "memory", "instructions", "-g").AssertOutputContains(t, "Open only the notes relevant")
	sb.RunCLI("extras", "memory", "instructions", "--update-mode", "active", "-g").AssertOutputContains(t, "propose the note to the user")
	sb.RunCLI("extras", "memory", "instructions", "--update-mode", "eager", "-g").AssertFailure(t)
	sb.RunCLI("extras", "memory", "write", "../escape.md", "--from", input, "-g").AssertFailure(t)
	// A second create without an explicit version must preserve the existing note.
	sb.RunCLI("extras", "memory", "write", "build.md", "--from", input, "-g").AssertFailure(t)
}

func TestExtrasMemory_ProjectSourceAndUpdate(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	project := filepath.Join(sb.Home, "project")
	sb.WriteProjectConfig(project, "targets: []\nextras:\n  - name: memory\n    source: notes\n    targets: []\n")
	sb.RunCLIInDir(project, "extras", "memory", "init", "-p").AssertSuccess(t)
	sb.RunCLIInDir(project, "extras", "memory", "show", "learned.md", "-p").AssertOutputContains(t, "Evidence:")
	sb.RunCLIInDir(project, "extras", "memory", "instructions", "-p").AssertOutputContains(t, "`notes` (relative to the project root)")
	if _, err := os.Stat(filepath.Join(project, "notes/index.md")); err != nil {
		t.Fatal(err)
	}
	input := filepath.Join(sb.Home, "note.md")
	if err := os.WriteFile(input, []byte("# First\n"), 0644); err != nil {
		t.Fatal(err)
	}
	sb.RunCLIInDir(project, "extras", "memory", "write", "decisions.md", "--from", input, "-p").AssertSuccess(t)
	shown := sb.RunCLIInDir(project, "extras", "memory", "show", "decisions.md", "--json")
	shown.AssertSuccess(t)
	var note memory.Note
	if err := json.Unmarshal([]byte(shown.Stdout), &note); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(input, []byte("---\ntype: note\nx-skillshare-watch: missing.md#Build\n---\n# Second\n"), 0644); err != nil {
		t.Fatal(err)
	}
	sb.RunCLIInDir(project, "extras", "memory", "write", "decisions.md", "--from", input, "--version", note.Version).AssertSuccess(t)
	sb.RunCLIInDir(project, "extras", "memory", "write", "decisions.md", "--from", input, "--version", note.Version).AssertFailure(t)
	sb.RunCLIInDir(project, "extras", "memory", "show", "decisions.md").AssertOutputContains(t, "# Second")
	sb.RunCLIInDir(project, "extras", "memory", "doctor", "-p").AssertOutputContains(t, "source_missing")
	sb.RunCLIInDir(project, "extras", "memory", "recap", "--json", "-p").AssertOutputContains(t, "missing.md#Build")
}

func TestExtrasMemory_Delete(t *testing.T) {
	for _, projectMode := range []bool{false, true} {
		t.Run(map[bool]string{false: "global", true: "project"}[projectMode], func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			dir, scope := sb.Home, "-g"
			if projectMode {
				dir, scope = filepath.Join(sb.Home, "project"), "-p"
				sb.WriteProjectConfig(dir, "targets: []\n")
			} else {
				sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
			}
			sb.RunCLIInDir(dir, "extras", "memory", "init", scope).AssertSuccess(t)
			shown := sb.RunCLIInDir(dir, "extras", "memory", "show", "learned.md", "--json", scope)
			shown.AssertSuccess(t)
			var note memory.Note
			if err := json.Unmarshal([]byte(shown.Stdout), &note); err != nil {
				t.Fatal(err)
			}
			sb.RunCLIInDir(dir, "extras", "memory", "delete", "learned.md", scope).AssertFailure(t)
			sb.RunCLIInDir(dir, "extras", "memory", "delete", "learned.md", "--version", "stale", scope).AssertFailure(t)
			sb.RunCLIInDir(dir, "extras", "memory", "show", "learned.md", scope).AssertSuccess(t)
			deleted := sb.RunCLIInDir(dir, "extras", "memory", "delete", "learned.md", "--version", note.Version, "--json", scope)
			deleted.AssertSuccess(t)
			deleted.AssertOutputContains(t, `"success":true`)
			sb.RunCLIInDir(dir, "extras", "memory", "show", "learned.md", scope).AssertFailure(t)
			sb.RunCLIInDir(dir, "extras", "memory", "show", "index.md", scope).AssertSuccess(t)
		})
	}
}

func TestExtrasMemory_Retrieval(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	sb.RunCLI("extras", "memory", "init", "-g").AssertSuccess(t)
	sb.RunCLIWithInput("# Docker\nCheck pnpm.\n", "extras", "memory", "write", "build.md", "--from", "-", "-g").AssertSuccess(t)
	for _, tc := range []struct {
		args []string
		key  string
	}{
		{[]string{"recall", "Docker pnpm", "--limit", "1", "--include-superseded"}, "hits"},
		{[]string{"doctor"}, "findings"},
		{[]string{"brief", "--query", "Docker", "--budget", "2000"}, "text"},
	} {
		args := append([]string{"extras", "memory", "-g"}, tc.args...)
		result := sb.RunCLI(append(args, "--json")...)
		result.AssertSuccess(t)
		var payload map[string]json.RawMessage
		if err := json.Unmarshal([]byte(result.Stdout), &payload); err != nil || payload[tc.key] == nil {
			t.Fatalf("expected JSON with %q, got %s", tc.key, result.Stdout)
		}
		result.AssertOutputContains(t, "build.md")
		if tc.key == "text" {
			var brief memory.Briefing
			if err := json.Unmarshal([]byte(result.Stdout), &brief); err != nil {
				t.Fatal(err)
			}
			if brief.Budget != 2000 || brief.Used == 0 || len(brief.Sections) == 0 || brief.Sections[0].Topic != "Docker" {
				t.Fatalf("preview: %+v", brief)
			}
			if plain := sb.RunCLI(args...); plain.Stdout != brief.Text {
				t.Fatalf("unexpected text outside briefing: %q", plain.Stdout)
			}
		}
	}
	for _, args := range [][]string{
		{"recall"}, {"recall", "Docker", "--limit", "0"}, {"recall", "Docker", "--limit", "51"},
		{"brief", "--budget", "20001"}, {"brief", "--budget", "bad"},
		{"doctor", "--limit", "5"}, {"resume", "task"},
	} {
		sb.RunCLI(append([]string{"extras", "memory", "-g"}, args...)...).AssertFailure(t)
	}
}

func TestExtrasMemory_Handoff(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	project := filepath.Join(sb.Home, "project")
	sb.WriteProjectConfig(project, "targets: []\n")
	run := func(args ...string) *testutil.Result {
		return sb.RunCLIInDir(project, append([]string{"extras", "memory", "-p"}, args...)...)
	}
	run("init").AssertSuccess(t)
	const body = "# Next steps\nCheck pnpm.\n"
	create := func(args ...string) *testutil.Result {
		return sb.RunCLIInDirWithInput(project, body, append([]string{"extras", "memory", "handoff", "task", "--from", "-", "--json"}, args...)...)
	}
	readVersion := func(result *testutil.Result, status string) string {
		t.Helper()
		result.AssertSuccess(t)
		var data struct{ ID, Status, Version string }
		if err := json.Unmarshal([]byte(result.Stdout), &data); err != nil || data.ID != "task" || data.Status != status || data.Version == "" {
			t.Fatalf("unexpected handoff: %s", result.Stdout)
		}
		return data.Version
	}
	create().AssertOutputContains(t, "Check pnpm")
	run("resume", "task").AssertFailure(t)
	run("handoff", "--json").AssertOutputContains(t, `"handoffs":[]`)
	version := readVersion(create("--apply"), "pending")
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	global := func(args ...string) *testutil.Result {
		return sb.RunCLIInDir(project, append([]string{"extras", "memory", "-g"}, args...)...)
	}
	global("init").AssertSuccess(t)
	global("handoff").AssertOutputContains(t, "project")
	global("resume", "task").AssertFailure(t)
	if got := global("brief", "--handoffs"); strings.Contains(got.Stdout, "Handoff: task") {
		t.Fatal(got.Stdout)
	}
	created := sb.RunCLIInDirWithInput(project, "Global work", "extras", "memory", "handoff", "task", "-g", "--from", "-", "--apply", "--json")
	gv := readVersion(created, "pending")
	global("resume", "task").AssertOutputContains(t, "Global work")
	global("brief", "--handoffs").AssertOutputContains(t, "Handoff: task")
	readVersion(global("resume", "task", "--complete", "--version", gv, "--json"), "completed")
	run("brief", "--handoffs").AssertOutputContains(t, "task")
	shown := run("resume", "task")
	shown.AssertSuccess(t)
	if shown.Stdout != body {
		t.Fatalf("resume changed snapshot: %q", shown.Stdout)
	}
	run("resume", "task", "--claim", "dev").AssertFailure(t)
	run("resume", "task", "--claim", "dev", "--complete", "--version", version).AssertFailure(t)
	claimed := readVersion(run("resume", "task", "--claim", "dev", "--version", version, "--json"), "claimed")
	run("resume", "task", "--complete", "--version", version).AssertFailure(t)
	readVersion(run("resume", "task", "--complete", "--version", claimed, "--json"), "completed")
	run("handoff", "--json").AssertOutputContains(t, `"handoffs":[]`)
	entries, err := oplog.Read(config.ProjectConfigPath(project), oplog.OpsFile, 0)
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for _, e := range entries {
		if e.Command == "memory-handoff" || e.Command == "memory-resume" {
			action, _ := e.Args["action"].(string)
			counts[action]++
		}
	}
	if counts["create"] != 1 || counts["claim"] != 1 || counts["complete"] != 2 {
		t.Fatalf("expected log entries for each mutation attempt only, got %v", counts)
	}
}

func TestExtrasMemory_LiteralFlags(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	sb.RunCLI("extras", "memory", "init", "-g").AssertSuccess(t)
	sb.RunCLIWithInput("# Flags\n--force-sync --help --mode", "extras", "memory", "write", "flags.md", "--from", "-", "-g").AssertSuccess(t)
	for _, query := range []string{"--force-sync", "--help", "--mode"} {
		result := sb.RunCLI("extras", "memory", "recall", "-g", "--json", "--", query)
		result.AssertSuccess(t)
		result.AssertOutputContains(t, "flags.md")
	}
}

func TestExtrasMemory_DeleteHandoff(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	project := sb.SetupProjectDir("claude")
	other := filepath.Join(sb.Home, "other project")
	sb.WriteProjectConfig(other, "targets: []\n")
	for _, flag := range []string{"-g", "-p"} {
		run := func(args ...string) *testutil.Result {
			return sb.RunCLIInDir(project, append([]string{"extras", "memory", flag}, args...)...)
		}
		created := sb.RunCLIInDirWithInput(project, "Work", "extras", "memory", "handoff", "task", "--from", "-", "--apply", "--json", flag)
		created.AssertSuccess(t)
		var task memory.Handoff
		if err := json.Unmarshal([]byte(created.Stdout), &task); err != nil {
			t.Fatal(err)
		}
		run("handoff", "task", "--delete", "--apply", "--version", task.Version).AssertFailure(t)
		done := run("resume", "task", "--complete", "--version", task.Version, "--json")
		done.AssertSuccess(t)
		if err := json.Unmarshal([]byte(done.Stdout), &task); err != nil {
			t.Fatal(err)
		}
		run("handoff", "--json").AssertOutputNotContains(t, task.Version)
		run("handoff", "--completed", "--json").AssertOutputContains(t, task.Version)
		run("handoff", "task", "--delete", "--apply").AssertFailure(t)
		run("handoff", "task", "--delete", "--version", task.Version).AssertSuccess(t)
		run("resume", "task").AssertSuccess(t)
		del := run("handoff", "task", "--delete", "--version", task.Version, "--apply", "--json")
		del.AssertSuccess(t)
		var deleted memory.HandoffDeletion
		if err := json.Unmarshal([]byte(del.Stdout), &deleted); err != nil || deleted.BackupID == "" || deleted.Path != task.Path {
			t.Fatal(del.Stdout)
		}
		run("resume", "task").AssertFailure(t)
		restore := func(dir, mode string) *testutil.Result {
			return sb.RunCLIInDir(dir, "backup", "files", "restore", deleted.Path, deleted.BackupID, mode)
		}
		restore(other, "-p").AssertFailure(t)
		if flag == "-g" {
			restore(project, "-p").AssertFailure(t)
		}
		restore(project, flag).AssertSuccess(t)
		run("resume", "task", "--json").AssertOutputContains(t, `"status":"completed"`)
	}
}

func TestExtrasMemory_ArchiveRestoreAndRecap(t *testing.T) {
	for _, projectMode := range []bool{false, true} {
		t.Run(map[bool]string{false: "global", true: "project"}[projectMode], func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			dir, scope := sb.Home, "-g"
			if projectMode {
				dir, scope = filepath.Join(sb.Home, "project"), "-p"
				sb.WriteProjectConfig(dir, "targets: []\n")
			} else {
				sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
			}
			run := func(args ...string) *testutil.Result {
				t.Helper()
				return sb.RunCLIInDir(dir, append([]string{"extras", "memory", scope}, args...)...)
			}
			show := func(path string) memory.Note {
				t.Helper()
				shown := run("show", path, "--json")
				shown.AssertSuccess(t)
				var note memory.Note
				if err := json.Unmarshal([]byte(shown.Stdout), &note); err != nil {
					t.Fatal(err)
				}
				return note
			}
			run("init").AssertSuccess(t)
			body := "---\ntype: note\nowner: ops\nstale_after: 2020-01-01\n---\n# CI\n\n## Release checklist\n\n> Keywords: 發版, publishing\n\nRetry the upload job.\n"
			sb.RunCLIInDirWithInput(dir, body, "extras", "memory", scope, "write", "ci.md", "--from", "-").AssertSuccess(t)
			run("doctor", "--json").AssertOutputContains(t, `"code":"review_due"`)
			hinted := run("recall", "發版", "--json")
			hinted.AssertSuccess(t)
			hinted.AssertOutputContains(t, `"keywords":["發版"]`)
			hinted.AssertOutputContains(t, `"excerpt":"Retry the upload job."`)

			note := show("ci.md")
			for _, args := range [][]string{
				{"archive", "ci.md", "--version", note.Version},
				{"archive", "ci.md", "--reason", "  ", "--version", note.Version},
				{"archive", "ci.md", "--reason", "Fixed upstream"},
				{"archive", "ci.md", "--reason", "Fixed upstream", "--version", "stale"},
				{"archive", "../ci.md", "--reason", "Fixed upstream", "--version", note.Version},
				{"archive", "index.md", "--reason", "Fixed upstream", "--version", show("index.md").Version},
				{"restore", "ci.md", "--version", note.Version},
				{"restore", "ci.md", "--reason", "x", "--version", note.Version},
				{"recall", "upload", "--days", "3"},
				{"recap", "--days", "0"}, {"recap", "--days", "366"}, {"recap", "--days", "week"}, {"recap", "ci.md"},
			} {
				run(args...).AssertFailure(t)
			}
			if got := show("ci.md"); got.Version != note.Version {
				t.Fatal("a refused command changed the note")
			}
			archived := run("archive", "ci.md", "--reason", "Fixed upstream", "--version", note.Version, "--json")
			archived.AssertSuccess(t)
			archived.AssertOutputContains(t, `"archive_reason":"Fixed upstream"`)
			if got := show("ci.md"); got.Archived == "" || !strings.Contains(got.Content, "owner: ops\n") || !strings.Contains(got.Content, "status: deprecated\n") || !strings.HasSuffix(got.Content, body[strings.Index(body, "# CI"):]) {
				t.Fatalf("archived note: %+v", got)
			}
			run("list").AssertOutputContains(t, "archived "+show("ci.md").Archived+": Fixed upstream")
			run("list", "--json").AssertOutputContains(t, `"archived":"`)
			if hits := run("recall", "upload", "--json"); strings.Contains(hits.Stdout, "ci.md") {
				t.Fatalf("archived note recalled: %s", hits.Stdout)
			}
			if hits := run("recall", "upload", "--include-superseded", "--json"); strings.Contains(hits.Stdout, "ci.md") {
				t.Fatalf("superseded history shows archived notes: %s", hits.Stdout)
			}
			run("recall", "upload", "--include-archived", "--json").AssertOutputContains(t, `"archived":true`)
			run("recall", "upload", "--include-archived").AssertOutputContains(t, "Archived")
			if brief := run("brief", "--query", "upload"); strings.Contains(brief.Stdout, "ci.md") {
				t.Fatalf("archived note in brief: %s", brief.Stdout)
			}
			restored := run("restore", "ci.md", "--version", show("ci.md").Version)
			restored.AssertSuccess(t)
			if got := show("ci.md"); got.Content != body || got.Version != note.Version {
				t.Fatalf("restore changed the note: %q", got.Content)
			}
			run("recall", "upload", "--json").AssertOutputContains(t, "ci.md")

			recap := run("recap", "--json")
			recap.AssertSuccess(t)
			var report memory.RecapReport
			if err := json.Unmarshal([]byte(recap.Stdout), &report); err != nil {
				t.Fatal(err)
			}
			if report.Mode != memory.RecapLog || report.Days != memory.DefaultRecapDays || report.Counts["restored"] != 1 || report.Counts["modified"] != 2 || strings.Contains(recap.Stdout, "Retry the upload job") {
				t.Fatalf("recap: %s", recap.Stdout)
			}
			logged := run("recap")
			logged.AssertSuccess(t)
			logged.AssertOutputContains(t, "as recorded in log.md")
			index := show("index.md")
			sb.RunCLIInDirWithInput(dir, strings.Replace(index.Content, "x-skillshare-log: true", "x-skillshare-log: false", 1), "extras", "memory", scope, "write", "index.md", "--from", "-", "--version", index.Version).AssertSuccess(t)
			text := run("recap", "--days", "30")
			text.AssertSuccess(t)
			text.AssertOutputContains(t, "Last 30 days")
			text.AssertOutputContains(t, "by file modification time")
			text.AssertOutputContains(t, "modified\tci.md")

			if projectMode {
				entries, err := oplog.Read(config.ProjectConfigPath(dir), oplog.OpsFile, 0)
				if err != nil {
					t.Fatal(err)
				}
				counts := map[string]int{}
				for _, e := range entries {
					counts[e.Command+":"+e.Status]++
				}
				// Refused changes are logged too; the read-only recap never is.
				if counts["memory-archive:ok"] != 1 || counts["memory-restore:ok"] != 1 || counts["memory-archive:error"] == 0 || counts["memory-recap:ok"] != 0 {
					t.Fatalf("operation log: %v", counts)
				}
			}
		})
	}
}

// A folder made before the format was adopted keeps its files and its search;
// one made now leaves its index, log and drafts out until asked.
func TestExtrasMemory_FormatDecidesWhatSearchLeavesOut(t *testing.T) {
	for _, declared := range []bool{false, true} {
		t.Run(map[bool]string{false: "existing folder", true: "new folder"}[declared], func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			dir := filepath.Join(sb.Home, "project")
			sb.WriteProjectConfig(dir, "targets: []\nextras:\n  - name: memory\n    source: notes\n    targets: []\n")
			index := "index.md"
			if !declared {
				index = "INDEX.md"
				if err := os.MkdirAll(filepath.Join(dir, "notes"), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "notes", index), []byte("# Mine\n"), 0644); err != nil {
					t.Fatal(err)
				}
			}
			run := func(input string, args ...string) *testutil.Result {
				t.Helper()
				return sb.RunCLIInDirWithInput(dir, input, append([]string{"extras", "memory", "-p"}, args...)...)
			}
			run("", "init").AssertSuccess(t)
			for path, body := range map[string]string{
				"log.md":   "# Log\n\nThe kestrel moved.\n",
				"draft.md": "---\ntype: note\nstatus: draft\n---\n# Draft\n\nA kestrel idea.\n",
				// The marker of v0.38.10 is ordinary text now.
				"old.md": "# Old\n> Superseded by [New](log.md)\n\nThe kestrel nests.\n",
			} {
				sb.WriteFile(filepath.Join(dir, "notes", path), body)
			}
			// What brief leaves out goes beside the text to paste, not into it.
			brief := run("", "brief", "--query", "kestrel")
			brief.AssertSuccess(t)
			if strings.Contains(brief.Stdout, "Left out") || strings.Contains(brief.Stderr, "1 draft") != declared {
				t.Errorf("brief: %q %q", brief.Stdout, brief.Stderr)
			}
			run("", "list").AssertOutputContains(t, "draft.md\tDraft\tstatus draft")
			run("", "recall", "idea", "--include-skipped").AssertOutputContains(t, map[bool]string{false: "Status: draft", true: "Normally left out: draft"}[declared])
			recall := func(args ...string) string {
				t.Helper()
				result := run("", append([]string{"recall", "kestrel", "--json"}, args...)...)
				result.AssertSuccess(t)
				var found memory.Results
				if err := json.Unmarshal([]byte(result.Stdout), &found); err != nil {
					t.Fatal(err)
				}
				var paths []string
				for _, hit := range found.Hits {
					paths = append(paths, hit.Path)
				}
				slices.Sort(paths)
				return strings.Join(paths, " ")
			}
			want := "draft.md log.md old.md"
			if got := recall("--include-skipped"); got != want {
				t.Errorf("everything: %q", got)
			}
			if declared {
				want = "old.md"
				run("", "recall", "kestrel").AssertOutputContains(t, "--include-skipped")
			}
			if got := recall(); got != want {
				t.Errorf("normal search: %q, want %q", got, want)
			}
			run("", "instructions").AssertOutputContains(t, "Read `"+index+"`")
		})
	}
}

func TestExtrasMemory_LogIsAskedForAndNeverBlocksANote(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	dir := filepath.Join(sb.Home, "project")
	sb.WriteProjectConfig(dir, "targets: []\n")
	root := filepath.Join(dir, ".skillshare", "extras", "memory")
	index := filepath.Join(root, "INDEX.md")
	sb.WriteFile(index, "# Mine\n")
	run := func(input string, args ...string) *testutil.Result {
		t.Helper()
		return sb.RunCLIInDirWithInput(dir, input, append([]string{"extras", "memory", "-p"}, args...)...)
	}
	run("", "init").AssertSuccess(t)
	run("# A\n", "write", "a.md", "--from", "-").AssertSuccess(t)
	log := filepath.Join(root, "log.md")
	if sb.FileExists(log) {
		t.Fatal("a folder that never asked got a log")
	}
	run("", "list", "--log").AssertFailure(t)
	run("", "init", "--log").AssertSuccess(t)
	if got := sb.ReadFile(index); got != "---\nx-skillshare-log: true\n---\n# Mine\n" {
		t.Fatalf("index: %q", got)
	}
	run("# B\n", "write", "b.md", "--from", "-").AssertSuccess(t)
	if got := sb.ReadFile(log); !strings.Contains(got, "- **Creation**: [b.md](b.md)") {
		t.Fatalf("log: %q", got)
	}
	if err := os.WriteFile(log, []byte("---\ntype: x\n---\n"), 0644); err != nil {
		t.Fatal(err)
	}
	saved := run("# C\n", "write", "c.md", "--from", "-")
	saved.AssertSuccess(t)
	saved.AssertAnyOutputContains(t, "but log.md was not updated")
	var note memory.Note
	if err := json.Unmarshal([]byte(run("", "show", "c.md", "--json").Stdout), &note); err != nil || note.Content != "# C\n" {
		t.Fatalf("%+v %v", note, err)
	}
	gone := run("", "delete", "c.md", "--version", note.Version, "--json")
	gone.AssertSuccess(t)
	gone.AssertOutputContains(t, `"log_error"`)
}

// No command keeps or repeats a credential it was given, also when it fails for
// another reason first.
func TestExtrasMemory_ASecretIsNeitherSavedNorRepeated(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	token := "gh" + "p_" + strings.Repeat("a1B2", 9)
	sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
	run := func(input string, args ...string) *testutil.Result {
		t.Helper()
		return sb.RunCLIInDirWithInput(sb.Home, input, append([]string{"extras", "memory", "-g"}, args...)...)
	}
	run("", "init").AssertSuccess(t)
	saved := run("# A\n", "write", "a.md", "--from", "-", "--json")
	saved.AssertSuccess(t)
	var note struct{ Version string }
	if err := json.Unmarshal([]byte(saved.Stdout), &note); err != nil {
		t.Fatal(err)
	}
	const refused = "take the value out"
	for _, tc := range []struct {
		input string
		args  []string
		want  string
	}{
		{"# B\n" + token + "\n", []string{"write", "b.md", "--from", "-"}, refused},
		{token, []string{"write", "a.md", "--from", "-", "--version", note.Version, "--json"}, refused},
		{"# B\n", []string{"write", token + ".md", "--from", "-"}, refused},
		{"", []string{"archive", "a.md", "--reason", token, "--version", note.Version}, refused},
		{"", []string{"archive", token + ".md", "--reason", "old", "--version", "0"}, "not repeated here"},
		{"", []string{"restore", token + ".md", "--version", "0"}, "not repeated here"},
		{"", []string{"delete", token + ".md", "--version", "0"}, "not repeated here"},
		{"", []string{"show", token + ".md"}, "not repeated here"},
		{token, []string{"handoff", "task", "--from", "-"}, refused},
		{token, []string{"handoff", "task", "--from", "-", "--apply"}, refused},
		{"x", []string{"handoff", token, "--from", "-", "--apply"}, refused},
		{"", []string{"resume", token}, "not repeated here"},
	} {
		got := run(tc.input, tc.args...)
		got.AssertFailure(t)
		got.AssertAnyOutputContains(t, tc.want)
		if strings.Contains(got.Output(), token) {
			t.Errorf("%s repeats the value", tc.args[0])
		}
	}
	sb.RunCLIInDir(sb.Home, "backup", "files", "restore", token+".md", "20260101-000000", "-g").AssertFailure(t)
	sb.RunCLIInDir(sb.Home, "backup", "files", "restore", "a.md", token, "-g").AssertFailure(t)
	logged := false
	err := filepath.WalkDir(sb.Root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.Type().IsRegular() {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		logged = logged || strings.Contains(string(data), "[hidden]")
		if strings.Contains(path, token) || strings.Contains(string(data), token) {
			t.Errorf("%s keeps the value", strings.ReplaceAll(path, token, "…"))
		}
		return nil
	})
	if err != nil || !logged {
		t.Errorf("logged = %v, %v", logged, err)
	}
}

// A search that finds nothing says why, and where the words are after all.
func TestExtrasMemory_SearchSaysWhyItFoundNothing(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	sb.WriteConfig("source: " + sb.SourcePath + "\n")
	run := func(args ...string) *testutil.Result {
		t.Helper()
		result := sb.RunCLI(append([]string{"extras", "memory"}, append(args, "-g")...)...)
		result.AssertSuccess(t)
		return result
	}
	run("recall", "deploy").AssertOutputContains(t, "the notes folder does not exist yet")
	run("init")
	run("recall", "deploy").AssertOutputContains(t, "there are no notes yet")
	var folder struct{ Root string }
	if err := json.Unmarshal([]byte(run("list", "--json").Stdout), &folder); err != nil || folder.Root == "" {
		t.Fatalf("%+v, %v", folder, err)
	}
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(folder.Root, name), []byte(text), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("draft.md", "---\nstatus: draft\n---\n# Draft\n\nDeploy on Friday.\n")
	write("old.md", "---\nstatus: deprecated\nx-skillshare-archived-at: \"2026-01-02\"\n---\n# Old\n\nDeploy on Friday.\n")
	write("bad.md", "# \xff")
	const left = "Every word is in notes that search leaves out: 1 archived (recall --include-archived), 1 draft (recall --include-skipped)"
	found := run("recall", "deploy friday")
	found.AssertOutputContains(t, "No matching passages.")
	found.AssertOutputContains(t, left)
	found.AssertOutputContains(t, "Could not be read: bad.md")
	// The brief itself stays clean: it is text to paste.
	brief := run("brief", "--query", "deploy friday")
	if !strings.Contains(brief.Stderr, left) || strings.Contains(brief.Stdout, "leaves out") {
		t.Errorf("%q\n%q", brief.Stdout, brief.Stderr)
	}
	run("recall", "deploy friday", "--json").AssertOutputContains(t, `"state":"no_match"`)
	write("now.md", "# Now\n\nDeploy on Monday.\n")
	some := run("recall", "deploy friday")
	some.AssertOutputContains(t, "Partial match: deploy (in text)")
	some.AssertOutputContains(t, "Missing: friday")
	some.AssertOutputNotContains(t, "Every word is in notes")
}

func TestExtrasMemoryLinkedContext(t *testing.T) {
	for _, scope := range []string{"-p", "-g"} {
		t.Run(scope, func(t *testing.T) {
			sb := testutil.NewSandbox(t)
			defer sb.Cleanup()
			dir := sb.Home
			if scope == "-p" {
				dir = filepath.Join(sb.Home, "project")
				sb.WriteProjectConfig(dir, "targets: []\n")
			} else {
				sb.WriteConfig("source: " + sb.SourcePath + "\ntargets: {}\n")
			}
			run := func(args ...string) string {
				r := sb.RunCLIInDir(dir, append([]string{"extras", "memory", scope}, args...)...)
				r.AssertSuccess(t)
				return r.Stdout
			}
			var lib struct{ Root string }
			if err := json.Unmarshal([]byte(run("init", "--json")), &lib); err != nil || lib.Root == "" {
				t.Fatal(err)
			}
			put := func(name, body string) {
				if err := os.WriteFile(filepath.Join(lib.Root, name), []byte(body), 0600); err != nil {
					t.Fatal(err)
				}
			}
			put("index.md", "---\nokf_version: \"0.3\"\n---\n## Pinned\nCheck staging.\n## Notes\n"+strings.Repeat("[other](other.md)\n", 10))
			put("other.md", "# Unrelated\n")
			put("plan.md", "# Deploy\n[Read](ops.md)\n")
			put("ops.md", "# Operations\nCheck metrics.\n")
			put("undo.md", "# Rollback\n[See](plan.md)\n")
			if raw := run("recall", "Deploy", "--json"); strings.Contains(raw, "undo.md") {
				t.Fatal(raw)
			}
			raw := run("recall", "Deploy", "--related", "--json")
			if !strings.Contains(raw, "undo.md") || !strings.Contains(raw, `"related_to":"plan.md"`) {
				t.Fatal(raw)
			}
			brief := func() string { return run("brief", "--query", "Deploy", "--related", "--compact", "--json") }
			raw = brief()
			if !strings.Contains(raw, "Check staging.") || !strings.Contains(raw, "Check metrics.") || !strings.Contains(raw, "Rollback") || strings.Contains(raw, "other.md") {
				t.Fatal(raw)
			}
			put("ops.md", "# Operations\nCheck reports.\n")
			if raw = brief(); !strings.Contains(raw, "Check reports.") || strings.Contains(raw, "Check metrics.") {
				t.Fatal(raw)
			}
			if raw = run("brief", "--query", "Deploy", "--json"); !strings.Contains(raw, "other.md") {
				t.Fatal(raw)
			}
			put("index.md", "# Legacy notes\n")
			put("ops.md", "---\nstatus: draft\n---\n# Operations\nCheck reports.\n")
			for _, out := range []string{run("recall", "Deploy", "--related"), brief()} {
				if !strings.Contains(out, "Status: draft") {
					t.Errorf("missing related status: %s", out)
				}
			}
			for _, args := range [][]string{{"brief", "--compact"}, {"list", "--compact", "--json"}, {"doctor", "--related"}} {
				sb.RunCLIInDir(dir, append([]string{"extras", "memory", scope}, args...)...).AssertFailure(t)
			}
		})
	}
}

func TestExtrasMemory_SensitiveCannotBeIncluded(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	dir := filepath.Join(sb.Home, "extras")
	sb.WriteConfig("source: " + sb.SourcePath + "\nextras_source: " + dir + "\ntargets: {}\n")
	root := filepath.Join(dir, "memory")
	if err := os.MkdirAll(root, 0755); err != nil {
		t.Fatal(err)
	}
	token := "gh" + "p_" + strings.Repeat("a1B2", 9)
	if err := os.WriteFile(filepath.Join(root, "internal.md"), []byte("# Mustard\n\n"+token), 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"recall", "mustard"}, {"brief", "--query", "mustard"}} {
		r := sb.RunCLI(append([]string{"extras", "memory", "-g"}, args...)...)
		r.AssertSuccess(t)
		r.AssertAnyOutputContains(t, "sensitive")
		if strings.Contains(r.Output(), "--include-skipped") || strings.Contains(r.Output(), token) {
			t.Fatal("misleading or unsafe result")
		}
	}
}

func TestExtrasMemory_RestoreExternalProjectNote(t *testing.T) {
	sb := testutil.NewSandbox(t)
	defer sb.Cleanup()
	project := filepath.Join(sb.Home, "project")
	extras := filepath.Join(sb.Home, "external")
	sb.WriteProjectConfig(project, "targets: []\nsources:\n  extras: "+extras+"\n")
	sb.RunCLIInDir(project, "extras", "memory", "init", "-p").AssertSuccess(t)
	root := filepath.Join(extras, "memory")
	file := filepath.Join(root, "note.md")
	sb.WriteFile(file, "clean")
	token := "gh" + "p_" + strings.Repeat("a1B2", 9)
	const old = "1700000000000000001.edit"
	seedFileBackupDir(sb, file, old+".bak", token)
	args := []string{"backup", "files", "restore", file, old, "-p"}
	for _, cmd := range [][]string{append(args, "--dry-run"), args} {
		result := sb.RunCLIInDir(project, cmd...)
		result.AssertFailure(t)
		result.AssertAnyOutputContains(t, "not restored")
		if strings.Contains(result.Output(), token) || sb.ReadFile(file) != "clean" {
			t.Fatal("unsafe restore")
		}
	}
	const safe = "1700000000000000002.edit"
	seedFileBackupDir(sb, file, safe+".bak", "safe")
	args[4] = safe
	sb.RunCLIInDir(project, args...).AssertSuccess(t)
	if sb.ReadFile(file) != "safe" || strings.Count(sb.ReadFile(filepath.Join(root, "log.md")), "**Restore**") != 1 {
		t.Fatal("safe restore must be recorded exactly once")
	}
}
