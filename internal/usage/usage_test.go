package usage

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/klauspost/compress/zstd"

	"skillshare/internal/config"
)

// All logs here are written by hand in the shape each agent uses.

var now = time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

func stamp(daysAgo int) string {
	return now.AddDate(0, 0, -daysAgo).Format(time.RFC3339)
}

func parseText(t *testing.T, parse func(*lineReader, string) []Event, text string) []Event {
	t.Helper()
	return parse(&lineReader{r: bufio.NewReader(strings.NewReader(text))}, "/home/u")
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	// Logs are as old as the fixture clock, not the machine's.
	if err := os.Chtimes(path, now, now); err != nil {
		t.Fatal(err)
	}
}

func claudeNote(id, dir, toolUse string, daysAgo int) string {
	source := ""
	if toolUse != "" {
		source = `"sourceToolUseID":"` + toolUse + `",`
	}
	return `{"type":"user","isMeta":true,"uuid":"` + id + `",` + source + `"timestamp":"` + stamp(daysAgo) +
		`","message":{"role":"user","content":[{"type":"text","text":"Base directory for this skill: ` + dir + `\n\nDo the thing."}]}}` + "\n"
}

func TestParseClaude_TellsWhoLoadedTheSkill(t *testing.T) {
	events := parseText(t, parseClaude,
		claudeNote("a", "/home/u/.claude/skills/review", "toolu_1", 1)+
			claudeNote("b", "/home/u/.claude/skills/release", "", 2))

	if len(events) != 2 {
		t.Fatalf("events = %+v", events)
	}
	if events[0].Dir != "/home/u/.claude/skills/review" || events[0].Who != ByAgent {
		t.Errorf("agent load = %+v", events[0])
	}
	if events[1].Dir != "/home/u/.claude/skills/release" || events[1].Who != ByUser {
		t.Errorf("user load = %+v", events[1])
	}
}

func TestParseClaude_IgnoresTheNoteQuotedElsewhere(t *testing.T) {
	quoted := `{"type":"user","timestamp":"` + stamp(1) + `","message":{"role":"user","content":[{"type":"tool_result","content":"Base directory for this skill: /x/y"}]}}` + "\n" +
		`{"type":"assistant","timestamp":"` + stamp(1) + `","message":{"content":[{"type":"text","text":"Base directory for this skill: /x/y"}]}}` + "\n"

	if events := parseText(t, parseClaude, quoted); len(events) != 0 {
		t.Fatalf("events = %+v", events)
	}
}

func TestParseCodex_FindsSkillFilesReadByShell(t *testing.T) {
	log := `{"timestamp":"` + stamp(3) + `","type":"session_meta","payload":{"cwd":"/work/app"}}` + "\n" +
		// A relative path resolves against the session's folder.
		`{"timestamp":"` + stamp(3) + `","type":"response_item","payload":{"type":"custom_tool_call","name":"exec","input":"const r = await tools.exec_command({cmd:\"cat .agents/skills/deploy/SKILL.md\"});"}}` + "\n" +
		// Arguments arrive as JSON inside a string; the same file read twice counts once.
		`{"timestamp":"` + stamp(2) + `","type":"response_item","payload":{"type":"function_call","name":"shell","arguments":"{\"command\":[\"sed\",\"-n\",\"1,80p\",\"~/.agents/skills/review/SKILL.md\"]}"}}` + "\n" +
		`{"timestamp":"` + stamp(2) + `","type":"response_item","payload":{"type":"function_call","name":"shell","arguments":"{\"command\":[\"sed\",\"-n\",\"80,160p\",\"$HOME/.agents/skills/review/SKILL.md\"]}"}}` + "\n" +
		// Writing a skill file is not loading it.
		`{"timestamp":"` + stamp(2) + `","type":"response_item","payload":{"type":"custom_tool_call","name":"apply_patch","input":"*** Update File: skills/mine/SKILL.md"}}` + "\n" +
		// Output that shows a path is not a load either.
		`{"timestamp":"` + stamp(2) + `","type":"response_item","payload":{"type":"custom_tool_call_output","output":"./skills/other/SKILL.md"}}` + "\n"

	events := parseText(t, parseCodex, log)

	var dirs []string
	for _, e := range events {
		dirs = append(dirs, e.Dir)
	}
	want := "/work/app/.agents/skills/deploy /home/u/.agents/skills/review"
	if got := strings.Join(dirs, " "); got != want {
		t.Fatalf("dirs = %q, want %q", got, want)
	}
}

func TestParsePi_FindsSkillFilesReadByTools(t *testing.T) {
	log := `{"type":"session","timestamp":"` + stamp(4) + `","cwd":"/work/app"}` + "\n" +
		`{"type":"message","timestamp":"` + stamp(4) + `","message":{"role":"assistant","content":[{"type":"toolCall","name":"read","arguments":{"path":"/home/u/.pi/agent/skills/review/SKILL.md"}}]}}` + "\n" +
		`{"type":"message","timestamp":"` + stamp(4) + `","message":{"role":"assistant","content":[{"type":"toolCall","name":"codemode","arguments":{"code":"await tools.read({path:\".agents/skills/deploy/SKILL.md\"})"}}]}}` + "\n" +
		`{"type":"message","timestamp":"` + stamp(4) + `","message":{"role":"assistant","content":[{"type":"toolCall","name":"write","arguments":{"path":"skills/mine/SKILL.md","content":"x"}}]}}` + "\n" +
		`{"type":"message","timestamp":"` + stamp(4) + `","message":{"role":"toolResult","content":[{"type":"text","text":"/x/skills/other/SKILL.md"}]}}` + "\n"

	events := parseText(t, parsePi, log)

	var dirs []string
	for _, e := range events {
		dirs = append(dirs, e.Dir)
	}
	want := "/home/u/.pi/agent/skills/review /work/app/.agents/skills/deploy"
	if got := strings.Join(dirs, " "); got != want {
		t.Fatalf("dirs = %q, want %q", got, want)
	}
}

func TestScan_CountsOnlyLoadsInsideTheWindow(t *testing.T) {
	root := t.TempDir()
	since := now.AddDate(0, 0, -Days)
	log := filepath.Join(root, "projects", "p", "s.jsonl")
	write(t, log, claudeNote("old", "/s/old", "", 45)+claudeNote("new", "/s/new", "", 5))
	stale := filepath.Join(root, "projects", "p", "stale.jsonl")
	write(t, stale, claudeNote("gone", "/s/gone", "", 60))
	longAgo := now.AddDate(0, 0, -60)
	if err := os.Chtimes(stale, longAgo, longAgo); err != nil {
		t.Fatal(err)
	}

	report := Scan(Source{"claude", root}, since, t.TempDir(), false)

	if report.Sessions != 1 {
		t.Errorf("sessions = %d, want 1", report.Sessions)
	}
	if len(report.Events) != 1 || report.Events[0].Dir != "/s/new" {
		t.Errorf("events = %+v", report.Events)
	}
}

func TestScan_CountsALoadCopiedIntoTwoLogsOnce(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "projects", "p", "a.jsonl"), claudeNote("same", "/s/x", "", 1))
	write(t, filepath.Join(root, "projects", "p", "b.jsonl"), claudeNote("same", "/s/x", "", 1))

	report := Scan(Source{"claude", root}, now.AddDate(0, 0, -Days), t.TempDir(), false)

	if len(report.Events) != 1 {
		t.Fatalf("events = %+v", report.Events)
	}
}

func TestScan_ReadsCompressedCodexLogs(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "sessions", "2026", "11", "20", "rollout-x.jsonl.zst")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	enc, _ := zstd.NewWriter(nil)
	data := enc.EncodeAll([]byte(`{"timestamp":"`+stamp(9)+`","type":"response_item","payload":{"type":"custom_tool_call","name":"exec","input":"cat /s/deploy/SKILL.md"}}`+"\n"), nil)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, now, now); err != nil {
		t.Fatal(err)
	}

	report := Scan(Source{"codex", root}, now.AddDate(0, 0, -Days), t.TempDir(), false)

	if len(report.Events) != 1 || report.Events[0].Dir != "/s/deploy" {
		t.Fatalf("events = %+v", report.Events)
	}
}

func TestScan_CacheOnlyAnswersFromTheLastScan(t *testing.T) {
	root, cache := t.TempDir(), t.TempDir()
	since := now.AddDate(0, 0, -Days)
	log := filepath.Join(root, "projects", "p", "s.jsonl")
	write(t, log, claudeNote("a", "/s/x", "", 1))
	src := Source{"claude", root}

	if before := Scan(src, since, cache, true); before.Sessions != 0 {
		t.Fatalf("before any scan: %+v", before)
	}
	Scan(src, since, cache, false)
	// The log is gone, so the answer can only come from the cache.
	if err := os.Remove(log); err != nil {
		t.Fatal(err)
	}

	report := Scan(src, since, cache, true)

	if report.Sessions != 1 || len(report.Events) != 1 {
		t.Fatalf("report = %+v", report)
	}
}

func TestScan_CacheOnlyIgnoresAScanTooOldToTrust(t *testing.T) {
	root, cache := t.TempDir(), t.TempDir()
	write(t, filepath.Join(root, "projects", "p", "s.jsonl"), claudeNote("a", "/s/x", "", 1))
	src := Source{"claude", root}
	Scan(src, now.AddDate(0, 0, -Days), cache, false)

	// The scan above ran at the machine's clock; ask as if much later.
	later := time.Now().Add(maxCacheAge + time.Hour)
	report := scanAt(src, now.AddDate(0, 0, -Days), cache, true, later)

	if report.Sessions != 0 {
		t.Fatalf("a stale scan still answered: %+v", report)
	}
}

func TestParseCodex_ReadsPathsWithSpacesAndTheCallsOwnFolder(t *testing.T) {
	spaced := filepath.Join(t.TempDir(), "My Projects", "app", ".agents", "skills")
	write(t, filepath.Join(spaced, "deploy", "SKILL.md"), "x")
	call := func(args string) string {
		return `{"timestamp":"` + stamp(3) + `","type":"response_item","payload":{"type":"function_call","name":"shell","arguments":` + strconv.Quote(args) + `}}` + "\n"
	}
	log := `{"timestamp":"` + stamp(3) + `","type":"session_meta","payload":{"cwd":"/work/app"}}` + "\n" +
		// One argument naming a file that exists is one path, spaces and all.
		call(`{"command":["cat","`+spaced+`/deploy/SKILL.md"]}`) +
		// A quoted path inside a command line.
		call(`{"command":["bash","-lc","cat '`+spaced+`/lint/SKILL.md' | head"]}`) +
		// A command line that starts with a program's full path is not one path.
		call(`{"command":["bash","-lc","/bin/cat /s/build/SKILL.md"]}`) +
		// A relative path belongs to the folder the call runs in, not the session's.
		call(`{"command":["cat","review/SKILL.md"],"workdir":"/home/u/.agents/skills"}`) +
		`{"timestamp":"` + stamp(3) + `","type":"response_item","payload":{"type":"custom_tool_call","name":"exec","input":"const r = await tools.exec_command({cmd:\"cat release/SKILL.md\", workdir:\"/home/u/.agents/skills\"});"}}` + "\n"

	events := parseText(t, parseCodex, log)

	var dirs []string
	for _, e := range events {
		dirs = append(dirs, e.Dir)
	}
	want := spaced + "/deploy|" + spaced + "/lint|/s/build|/home/u/.agents/skills/review|/home/u/.agents/skills/release"
	if got := strings.Join(dirs, "|"); got != want {
		t.Fatalf("dirs = %q\nwant   %q", got, want)
	}
}

func TestScan_UnreadableLogIsNoData(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "sessions", "2026", "11", "20", "rollout-x.jsonl.zst"), "not zstd")
	write(t, filepath.Join(root, "sessions", "2026", "11", "20", "rollout-y.jsonl"), "{not json\n{\"timestamp\":1}\n")

	report := Scan(Source{"codex", root}, now.AddDate(0, 0, -Days), t.TempDir(), false)

	// One file is not a log at all and counts for nothing; the other is a log
	// with a damaged line.
	if len(report.Events) != 0 || report.Sessions != 1 {
		t.Fatalf("report = %+v", report)
	}
}

func TestParsePi_KeepsTheLastReadOfASkillInOneSession(t *testing.T) {
	read := func(daysAgo int) string {
		return `{"type":"message","timestamp":"` + stamp(daysAgo) + `","message":{"role":"assistant","content":[{"type":"toolCall","name":"read","arguments":{"path":"/s/review/SKILL.md"}}]}}` + "\n"
	}

	// A long session: first read before the window, read again inside it.
	events := parseText(t, parsePi, read(40)+read(3))

	if len(events) != 1 || !events[0].At.Equal(now.AddDate(0, 0, -3)) {
		t.Fatalf("events = %+v", events)
	}
}

func TestIndexLookup_KeepsTargetsSharingOneSourceApart(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source", "review")
	global := filepath.Join(root, "home", "skills", "review")
	project := filepath.Join(root, "app", "skills", "review")
	write(t, filepath.Join(source, "SKILL.md"), "x")
	for _, link := range []string{global, project} {
		if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(source, link); err != nil {
			t.Skip("symlinks unavailable:", err)
		}
	}
	ix := newIndex("claude", []Event{
		{Dir: global, At: now, Who: ByAgent},
		{Dir: global, At: now.Add(time.Hour), Who: ByUser},
		{Dir: project, At: now},
	})

	st := ix.lookup([]string{global, global})

	if st.Count != 2 || st.ByAgent != 1 || st.ByUser != 1 || !st.LastUsed.Equal(now.Add(time.Hour)) {
		t.Fatalf("global = %+v", st)
	}
	if got := ix.lookup([]string{project}).Count; got != 1 {
		t.Fatalf("project count = %d, want 1", got)
	}
}

func TestIndexLookup_MatchesAFolderReachedThroughALinkedParent(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "real", "skills", "review", "SKILL.md"), "x")
	if err := os.Symlink(filepath.Join(root, "real"), filepath.Join(root, "alias")); err != nil {
		t.Skip("symlinks unavailable:", err)
	}
	ix := newIndex("pi", []Event{{Dir: filepath.Join(root, "alias", "skills", "review"), At: now}})

	if got := ix.lookup([]string{filepath.Join(root, "real", "skills", "review")}).Count; got != 1 {
		t.Fatalf("count = %d, want 1", got)
	}
}

func TestSkillRoots_IncludesTheFoldersTheAgentAlsoScans(t *testing.T) {
	t.Setenv("HOME", "/home/u")

	global := skillRoots("pi", config.TargetConfig{Path: "/home/u/.pi/agent/skills"}, "")
	project := skillRoots("pi", config.TargetConfig{Path: "/work/app/.pi/skills"}, "/work/app")

	if got, want := strings.Join(global, " "), "/home/u/.pi/agent/skills /home/u/.agents/skills"; got != want {
		t.Errorf("global = %q, want %q", got, want)
	}
	if got, want := strings.Join(project, " "), "/work/app/.pi/skills /work/app/.agents/skills"; got != want {
		t.Errorf("project = %q, want %q", got, want)
	}
}

func TestSourceFor(t *testing.T) {
	cases := []struct {
		name   string
		target config.TargetConfig
		agent  string
	}{
		{"claude", config.TargetConfig{}, "claude"},
		{"app@codex", config.TargetConfig{}, "codex"},
		{"work", config.TargetConfig{Agent: "pi", ConfigDir: "/alt/pi"}, "pi"},
		{"cursor", config.TargetConfig{}, ""},
		{"my-folder", config.TargetConfig{Path: "/x"}, ""},
	}
	for _, tc := range cases {
		src, ok := SourceFor(tc.name, tc.target)
		if ok != (tc.agent != "") || src.Agent != tc.agent {
			t.Errorf("%s: source = %+v, ok = %v", tc.name, src, ok)
		}
	}
	if src, _ := SourceFor("work", config.TargetConfig{Agent: "pi", ConfigDir: "/alt/pi"}); src.ConfigDir != "/alt/pi" {
		t.Errorf("account target reads %q, want its own config dir", src.ConfigDir)
	}
}

func TestSkillDirsIn_PathAfterAnExpansion(t *testing.T) {
	cases := map[string]string{
		`cat "$HOME"/.agents/skills/review/SKILL.md`:             "~/.agents/skills/review",
		`cat "${HOME}"/.agents/skills/review/SKILL.md`:           "~/.agents/skills/review",
		`cat "$ROOT"/.agents/skills/review/SKILL.md`:             "",
		`cat $(git root)/.agents/skills/review/SKILL.md`:         "",
		`tools.read({path:r+"/.agents/skills/review/SKILL.md"})`: "./.agents/skills/review",
		`cat /home/威利/skills/review/SKILL.md`:                    "/home/威利/skills/review",
		`cat "/s/review/SKILL.md and more"`:                      "/s/review",
		`head -5 /s/review/SKILL.md "/s/My Skills/SKILL.md"`:     "/s/My Skills|/s/review",
	}
	for text, want := range cases {
		if got := strings.Join(skillDirsIn(text), "|"); got != want {
			t.Errorf("%s: %q, want %q", text, got, want)
		}
	}
}

// A skill linked into the source from elsewhere: Codex follows every link and
// names the folder the skill really lives in.
func TestTargetSkill_CountsALoadFromTheLinkedSkillsRealFolder(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	external := filepath.Join(root, "external", "review")
	write(t, filepath.Join(external, "SKILL.md"), "x")
	source := filepath.Join(root, "source", "review")
	if err := os.MkdirAll(filepath.Dir(source), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(external, source); err != nil {
		t.Skip("symlinks unavailable:", err)
	}
	target := &Target{ix: newIndex("codex", []Event{{Dir: external, At: now}}), roots: []string{filepath.Join(root, "target")}}

	if got := target.Skill(source, "review", 10).Count; got != 1 {
		t.Fatalf("count = %d, want 1", got)
	}
}
