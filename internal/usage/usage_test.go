package usage

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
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

	report := Scan(Source{Agent: "claude", ConfigDir: root}, since, t.TempDir(), false)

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

	report := Scan(Source{Agent: "claude", ConfigDir: root}, now.AddDate(0, 0, -Days), t.TempDir(), false)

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

	report := Scan(Source{Agent: "codex", ConfigDir: root}, now.AddDate(0, 0, -Days), t.TempDir(), false)

	if len(report.Events) != 1 || report.Events[0].Dir != "/s/deploy" {
		t.Fatalf("events = %+v", report.Events)
	}
}

func TestScan_CacheOnlyAnswersFromTheLastScan(t *testing.T) {
	root, cache := t.TempDir(), t.TempDir()
	since := now.AddDate(0, 0, -Days)
	log := filepath.Join(root, "projects", "p", "s.jsonl")
	write(t, log, claudeNote("a", "/s/x", "", 1))
	src := Source{Agent: "claude", ConfigDir: root}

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
	src := Source{Agent: "claude", ConfigDir: root}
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

	report := Scan(Source{Agent: "codex", ConfigDir: root}, now.AddDate(0, 0, -Days), t.TempDir(), false)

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

	st, _ := ix.lookup([]string{global, global}, "global")

	if st.Count != 2 || st.ByAgent != 1 || st.ByUser != 1 || !st.LastUsed.Equal(now.Add(time.Hour)) {
		t.Fatalf("global = %+v", st)
	}
	if got, _ := ix.lookup([]string{project}, "project"); got.Count != 1 {
		t.Fatalf("project count = %d, want 1", got.Count)
	}
}

func TestIndexLookup_MatchesAFolderReachedThroughALinkedParent(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "real", "skills", "review", "SKILL.md"), "x")
	if err := os.Symlink(filepath.Join(root, "real"), filepath.Join(root, "alias")); err != nil {
		t.Skip("symlinks unavailable:", err)
	}
	ix := newIndex("pi", []Event{{Dir: filepath.Join(root, "alias", "skills", "review"), At: now}})

	if got, _ := ix.lookup([]string{filepath.Join(root, "real", "skills", "review")}, "t"); got.Count != 1 {
		t.Fatalf("count = %d, want 1", got.Count)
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
		{"omp-work", config.TargetConfig{Agent: "oh-my-pi", ConfigDir: "/alt/omp"}, "omp"},
		{"omp", config.TargetConfig{}, "omp"},
		{"oh-my-pi", config.TargetConfig{}, "omp"},
		// universal keeps no log of its own: Codex, Pi and OMP read its folder.
		{"universal", config.TargetConfig{}, ""},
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
	target := &Target{ixs: []*index{newIndex("codex", []Event{{Dir: external, At: now}})}, roots: []string{filepath.Join(root, "target")}}

	if got := target.Skill(source, "review", 10).Count; got != 1 {
		t.Fatalf("count = %d, want 1", got)
	}
}

// ompCall is an assistant message with one tool call, in the shape Oh My Pi logs.
func ompCall(at, tool, path string) string {
	return `{"type":"message","id":"m","timestamp":"` + at + `","message":{"role":"assistant","content":[{"type":"text","text":"Reading skill://prose-only"},{"type":"toolCall","id":"call_x","name":"` + tool + `","arguments":{"i":"Reading skill","path":"` + path + `"},"intent":"x"}]}}` + "\n"
}

// ompRead is a read as Oh My Pi logs it: the assistant's call, then the tool's
// result, which records the file the path resolved to.
func ompRead(at, path, resolved string) string {
	return ompCall(at, "read", path) + ompResult(at, "read", resolved, false)
}

func ompResult(at, tool, resolved string, failed bool) string {
	return `{"type":"message","id":"r","timestamp":"` + at + `","message":{"role":"toolResult","toolCallId":"call_x","toolName":"` + tool + `","isError":` + strconv.FormatBool(failed) + `,"details":{"resolvedPath":"` + resolved + `"},"content":[{"type":"text","text":"x"}]}}` + "\n"
}

func TestParseOmp_CountsTheFolderASkillURLResolvedTo(t *testing.T) {
	log := `{"type":"session","version":3,"id":"s","timestamp":"` + stamp(9) + `","cwd":"/work/app"}` + "\n" +
		ompRead(stamp(9), "skill://review", "/home/u/.agents/skills/review/SKILL.md") +
		ompRead(stamp(8), "skill://review", "/home/u/.agents/skills/review/SKILL.md") +
		// A file the skill keeps beside SKILL.md is not a load, as with a path.
		ompRead(stamp(7), "skill://deploy/references/steps.md", "/home/u/.agents/skills/deploy/references/steps.md") +
		// A read by path is one load, though both the call and its result name it.
		ompRead(stamp(6), ".agents/skills/lint/SKILL.md", "/work/app/.agents/skills/lint/SKILL.md") +
		ompCall(stamp(5), "read", "skill://missing") + ompResult(stamp(5), "read", "/home/u/.agents/skills/missing/SKILL.md", true) +
		ompResult(stamp(5), "write", "/home/u/.agents/skills/written/SKILL.md", false)

	events := parseText(t, parseOmp, log)

	var got []string
	for _, e := range events {
		got = append(got, e.Dir+"|"+e.At.Format("01-02"))
	}
	want := "/home/u/.agents/skills/review|" + now.AddDate(0, 0, -8).Format("01-02") +
		" /work/app/.agents/skills/lint|" + now.AddDate(0, 0, -6).Format("01-02")
	if strings.Join(got, " ") != want {
		t.Fatalf("events = %q\nwant     %q", strings.Join(got, " "), want)
	}
}

func TestScan_ReadsOmpSessionsAndTheirSubagents(t *testing.T) {
	root := t.TempDir()
	session := filepath.Join(root, "sessions", "--work-app--", "2026-11-20T10-00-00_abc")
	write(t, session+".jsonl", ompRead(stamp(3), "skill://review", "/s/review/SKILL.md"))
	write(t, filepath.Join(session, "Explore.jsonl"), ompRead(stamp(2), "skill://deploy", "/s/deploy/SKILL.md"))
	write(t, session+".log", "not a session\n")

	report := Scan(Source{Agent: "omp", ConfigDir: root}, now.AddDate(0, 0, -Days), t.TempDir(), false)

	var dirs []string
	for _, e := range report.Events {
		dirs = append(dirs, e.Dir)
	}
	slices.Sort(dirs)
	if report.Sessions != 2 || strings.Join(dirs, " ") != "/s/deploy /s/review" {
		t.Fatalf("sessions = %d, events = %+v", report.Sessions, report.Events)
	}
}

// logAt writes a log as old as the machine's clock, which Reader reads against.
func logAt(t *testing.T, path, text string) {
	t.Helper()
	write(t, path, text)
	if err := os.Chtimes(path, time.Now(), time.Now()); err != nil {
		t.Fatal(err)
	}
}

// recent dates a log line written with stamp(1) an hour ago by the machine's clock.
func recent(line string) string {
	return strings.NewReplacer(stamp(1), time.Now().Add(-time.Hour).Format(time.RFC3339)).Replace(line)
}

func TestReaderTarget_ReadsTheAgentsThatScanATargetsFolder(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("PI_CODING_AGENT_DIR", "")
	shared := filepath.Join(home, ".agents", "skills")
	logAt(t, filepath.Join(home, ".omp", "agent", "sessions", "p", "a.jsonl"), recent(ompRead(stamp(1), "skill://deploy", shared+"/deploy/SKILL.md")))
	logAt(t, filepath.Join(home, ".pi", "agent", "sessions", "p", "b.jsonl"), recent(ompCall(stamp(1), "read", shared+"/review/SKILL.md")))
	logAt(t, filepath.Join(home, ".codex", "sessions", "2026", "11", "20", "rollout-c.jsonl"),
		`{"timestamp":"`+time.Now().Add(-time.Hour).Format(time.RFC3339)+`","type":"response_item","payload":{"type":"function_call","name":"shell","arguments":"{\"command\":[\"cat\",\"`+shared+`/review/SKILL.md\"]}"}}`+"\n")
	// A second Codex account keeps its own logs, and reads the shared folder too.
	work := filepath.Join(home, ".codex-work")
	logAt(t, filepath.Join(work, "sessions", "2026", "11", "20", "rollout-w.jsonl"),
		`{"timestamp":"`+time.Now().Add(-time.Hour).Format(time.RFC3339)+`","type":"response_item","payload":{"type":"function_call","name":"shell","arguments":"{\"command\":[\"cat\",\"`+shared+`/audit/SKILL.md\"]}"}}`+"\n")
	reader := NewReader(false, map[string]config.TargetConfig{"codex-work": {Agent: "codex", ConfigDir: work}})

	used := reader.Target("universal", config.TargetConfig{Path: shared}, "")

	if used == nil {
		t.Fatal("universal has no usage")
	}
	if got := used.Skill(filepath.Join("/src", "review"), "review", 10).Count; got != 2 {
		t.Errorf("review (read by Pi and Codex) = %d, want 2", got)
	}
	if got := used.Skill(filepath.Join("/src", "deploy"), "deploy", 10).Count; got != 1 {
		t.Errorf("deploy (read by OMP) = %d, want 1", got)
	}
	if got := used.Skill(filepath.Join("/src", "audit"), "audit", 10).Count; got != 1 {
		t.Errorf("audit (read by the second Codex account) = %d, want 1", got)
	}
	if got := used.Skill(filepath.Join("/src", "lint"), "lint", 10).Count; got != 0 {
		t.Errorf("lint (never read) = %d, want 0", got)
	}
	if used.Summary().Who {
		t.Error("universal tells who loaded a skill, but none of the logs it comes from does")
	}
	if got := strings.Join(used.Summary().From, " "); got != "codex omp pi" {
		t.Errorf("from = %q, want the agents whose logs were read", got)
	}
	// Cursor's folder is read by none of them, and its own agent keeps no log.
	if got := reader.Target("cursor", config.TargetConfig{Path: filepath.Join(home, ".cursor", "skills")}, ""); got != nil {
		t.Errorf("cursor = %+v, want no usage", got)
	}
}

// Logs move with the agent's folder. In a shell whose variable names an account's folder,
// the plain target and a shared folder still read the agent's own.
func TestSourcesFor_FollowsTheAgentsVariable(t *testing.T) {
	home, alt := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("CODEX_HOME", alt)
	t.Setenv("PI_CODING_AGENT_DIR", "")
	shared := filepath.Join(home, ".agents", "skills")
	own, account := Source{Agent: "codex", ConfigDir: filepath.Join(home, ".codex")}, Source{Agent: "codex", ConfigDir: alt}

	plain, _ := sourcesFor("codex", config.TargetConfig{Path: shared}, "", nil)
	if !slices.Contains(plain, account) || slices.Contains(plain, own) {
		t.Errorf("codex logs %v, want %s", plain, alt)
	}
	borrowed, _ := sourcesFor("universal", config.TargetConfig{Path: shared}, "", nil)
	if !slices.Contains(borrowed, account) || slices.Contains(borrowed, own) {
		t.Errorf("universal logs %v, want %s", borrowed, alt)
	}
	borrowed, _ = sourcesFor("universal", config.TargetConfig{Path: shared}, "", []Source{account})
	if !slices.Contains(borrowed, account) || !slices.Contains(borrowed, own) {
		t.Errorf("universal logs in the account's shell %v, want both", borrowed)
	}
}

func TestSourcesFor_FollowsOmpsAgentDirOverride(t *testing.T) {
	home, alt := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PI_CODING_AGENT_DIR", alt)
	dir := func(srcs []Source, agent string) string {
		for _, src := range srcs {
			if src.Agent == agent {
				return src.ConfigDir
			}
		}
		return ""
	}
	shared := config.TargetConfig{Path: filepath.Join(home, ".agents", "skills")}

	following, _ := sourcesFor("omp", config.TargetConfig{Path: filepath.Join(alt, "skills")}, "", nil)
	// An account owns the variable's directory, so the plain target keeps the default.
	kept, _ := sourcesFor("omp", config.TargetConfig{Path: filepath.Join(home, ".omp", "agent", "skills")}, "", nil)
	account, _ := sourcesFor("work", config.TargetConfig{Agent: "omp", ConfigDir: "/alt/omp"}, "", nil)
	borrowed, _ := sourcesFor("universal", shared, "", nil)

	for name, c := range map[string]struct{ got, want string }{
		"following": {dir(following, "omp"), alt},
		"kept":      {dir(kept, "omp"), filepath.Join(home, ".omp", "agent")},
		"account":   {dir(account, "omp"), "/alt/omp"},
		"borrowed":  {dir(borrowed, "omp"), alt},
	} {
		if c.got != c.want {
			t.Errorf("%s: omp logs in %q, want %q", name, c.got, c.want)
		}
	}
}

func TestReaderTarget_ReadsPisMovedSessionFolder(t *testing.T) {
	home, moved := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("PI_CODING_AGENT_DIR", "")
	t.Setenv("PI_CODING_AGENT_SESSION_DIR", "")
	skills := filepath.Join(home, ".pi", "agent", "skills")
	settings, _ := json.Marshal(map[string]string{"sessionDir": moved})
	write(t, filepath.Join(home, ".pi", "agent", "settings.json"), string(settings))
	// Logs from before the move stay in the default folder.
	logAt(t, filepath.Join(home, ".pi", "agent", "sessions", "p", "a.jsonl"), recent(ompCall(stamp(1), "read", skills+"/review/SKILL.md")))
	logAt(t, filepath.Join(moved, "b.jsonl"), recent(ompCall(stamp(1), "read", skills+"/review/SKILL.md")))

	used := NewReader(false, nil).Target("pi", config.TargetConfig{Path: skills}, "")

	if used == nil {
		t.Fatal("pi has no usage")
	}
	if got := used.Skill(filepath.Join("/src", "review"), "review", 10).Count; got != 2 {
		t.Errorf("review = %d, want 2 (one load before the move, one after)", got)
	}
}

func TestReaderTarget_CountsASessionFolderEveryPiSharesOnce(t *testing.T) {
	home, moved := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("PI_CODING_AGENT_DIR", "")
	t.Setenv("PI_CODING_AGENT_SESSION_DIR", moved)
	shared := filepath.Join(home, ".agents", "skills")
	logAt(t, filepath.Join(moved, "a.jsonl"), recent(ompCall(stamp(1), "read", shared+"/review/SKILL.md")))
	// The variable moves the sessions of every Pi, the second account's too.
	reader := NewReader(false, map[string]config.TargetConfig{"pi-work": {Agent: "pi", ConfigDir: filepath.Join(home, ".pi-work")}})

	used := reader.Target("universal", config.TargetConfig{Path: shared}, "")

	if used == nil {
		t.Fatal("universal has no usage")
	}
	if got := used.Skill(filepath.Join("/src", "review"), "review", 10).Count; got != 1 {
		t.Errorf("review = %d, want 1", got)
	}
}

func TestReaderTarget_CountsASessionFolderInsideSessionsOnce(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("PI_CODING_AGENT_DIR", "")
	project := filepath.Join(home, ".pi", "agent", "sessions", "--work-app--")
	t.Setenv("PI_CODING_AGENT_SESSION_DIR", project)
	skills := filepath.Join(home, ".pi", "agent", "skills")
	logAt(t, filepath.Join(project, "a.jsonl"), recent(ompCall(stamp(1), "read", skills+"/review/SKILL.md")))

	used := NewReader(false, nil).Target("pi", config.TargetConfig{Path: skills}, "")

	if used == nil {
		t.Fatal("pi has no usage")
	}
	if got := used.Skill(filepath.Join("/src", "review"), "review", 10).Count; got != 1 {
		t.Errorf("review = %d, want 1", got)
	}
}

func TestReaderTarget_CountsASessionFolderAnotherPiReadsOnce(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("PI_CODING_AGENT_DIR", "")
	// Inside the default Pi's sessions/, which the default source already reads; the
	// second account's source must not add it again.
	project := filepath.Join(home, ".pi", "agent", "sessions", "--work-app--")
	t.Setenv("PI_CODING_AGENT_SESSION_DIR", project)
	shared := filepath.Join(home, ".agents", "skills")
	logAt(t, filepath.Join(project, "a.jsonl"), recent(ompCall(stamp(1), "read", shared+"/review/SKILL.md")))
	reader := NewReader(false, map[string]config.TargetConfig{"pi-work": {Agent: "pi", ConfigDir: filepath.Join(home, ".pi-work")}})

	used := reader.Target("universal", config.TargetConfig{Path: shared}, "")

	if used == nil {
		t.Fatal("universal has no usage")
	}
	if got := used.Skill(filepath.Join("/src", "review"), "review", 10).Count; got != 1 {
		t.Errorf("review = %d, want 1", got)
	}
}

// A filtered list keeps saying whose logs a borrowed target was counted from.
func TestSummarize_KeepsTheLogsItCameFrom(t *testing.T) {
	got := Summarize(&TargetUsage{Days: Days, From: []string{"codex", "pi"}}, []*SkillUsage{{Count: 0}}, []int{10})

	if strings.Join(got.From, " ") != "codex pi" {
		t.Fatalf("from = %v", got.From)
	}
}

// codex and universal both sync to ~/.agents/skills, so a Codex load from there
// counts for each. Each names the other; a load only one counted names nobody.
func TestReaderTarget_NamesTheTargetsThatCountedTheSameLoads(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	shared := filepath.Join(home, ".agents", "skills")
	codexRead := func(path string) string {
		return `{"timestamp":"` + time.Now().Add(-time.Hour).Format(time.RFC3339) + `","type":"response_item","payload":{"type":"function_call","name":"shell","arguments":"{\"command\":[\"cat\",\"` + path + `/SKILL.md\"]}"}}` + "\n"
	}
	logAt(t, filepath.Join(home, ".codex", "sessions", "2026", "11", "20", "rollout-c.jsonl"),
		codexRead(shared+"/review")+codexRead(filepath.Join(home, ".codex", "skills", "lint")))
	reader := NewReader(false, nil)
	codex := reader.Target("codex", config.TargetConfig{Path: shared}, "")
	universal := reader.Target("universal", config.TargetConfig{Path: shared}, "")
	review := codex.Skill("/src/review", "review", 10)
	lint := codex.Skill("/src/lint", "lint", 10)
	universal.Skill("/src/review", "review", 10)

	if got := strings.Join(codex.Summary().Shared, " "); got != "universal" {
		t.Errorf("codex shared = %q, want universal", got)
	}
	if got := strings.Join(universal.Summary().Shared, " "); got != "codex" {
		t.Errorf("universal shared = %q, want codex", got)
	}
	if strings.Join(review.Shared, " ") != "universal" || len(lint.Shared) != 0 {
		t.Errorf("review shared = %v, lint shared = %v; want universal and none", review.Shared, lint.Shared)
	}
	// Filtering down to lint leaves no load another target counted.
	if got := Summarize(codex.Summary(), []*SkillUsage{lint}, []int{10}).Shared; len(got) != 0 {
		t.Errorf("filtered to lint, shared = %v, want none", got)
	}
}

// Only targets reading one of universal's logs can count its loads too.
func TestSharingLogs_NamesTheTargetsReadingTheSameLogs(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PI_CODING_AGENT_DIR", "")
	targets := map[string]config.TargetConfig{
		"universal": {Path: filepath.Join(home, ".agents", "skills")},
		"codex":     {Path: filepath.Join(home, ".agents", "skills")},
		"claude":    {Path: filepath.Join(home, ".claude", "skills")},
		"cursor":    {Path: filepath.Join(home, ".cursor", "skills")},
	}

	if got := strings.Join(SharingLogs("universal", targets, ""), " "); got != "codex universal" {
		t.Errorf("sharing = %q, want codex universal", got)
	}
}

func TestCodexSkips(t *testing.T) {
	cases := map[string]struct {
		line string
		want bool
	}{
		"the conversation so far":  {`{"timestamp":"t","ordinal":7,"type":"compacted","payload":{"type":"function_call"}}`, true},
		"a tool call":              {`{"timestamp":"t","type":"response_item","payload":{"type":"function_call"}}`, false},
		"the session's folder":     {`{"timestamp":"t","type":"session_meta","payload":{"cwd":"/w"}}`, false},
		"a turn's folder":          {`{"timestamp":"t","type":"turn_context","payload":{"cwd":"/w"}}`, false},
		"type after the payload":   {`{"payload":{"type":"function_call"},"type":"response_item"}`, false},
		"type written with spaces": {`{"type": "response_item", "payload": {"type": "function_call"}}`, false},
		"no type near the start":   {`{"timestamp":"` + strings.Repeat("0", 300) + `","type":"compacted"}`, false},
	}
	for name, c := range cases {
		if got := codexSkips([]byte(c.line)); got != c.want {
			t.Errorf("%s: skipped = %v, want %v", name, got, c.want)
		}
	}
}

// A compacted line is dropped whole, however long, and the lines around it still count.
func TestParseCodex_ReadsOnAfterALongSkippedLine(t *testing.T) {
	call := func(skill string) string {
		return `{"timestamp":"` + stamp(1) + `","type":"response_item","payload":{"type":"function_call","name":"shell","arguments":"{\"cmd\":\"cat /s/` + skill + `/SKILL.md\"}"}}` + "\n"
	}
	compacted := `{"timestamp":"` + stamp(1) + `","type":"compacted","payload":{"text":"` + strings.Repeat("/s/old/SKILL.md ", 10_000) + `"}}` + "\n"

	events := parseText(t, parseCodex, call("before")+compacted+compacted+call("after")+strings.TrimSuffix(compacted, "\n"))

	if len(events) != 2 || events[0].Dir != "/s/before" || events[1].Dir != "/s/after" {
		t.Fatalf("events = %+v", events)
	}
}

func TestScan_KeepsEachLogsLoadsWhenReadingManyAtOnce(t *testing.T) {
	config, cache := t.TempDir(), t.TempDir()
	const logs = 5 * scanWorkers
	for i := range logs {
		id := strconv.Itoa(i)
		write(t, filepath.Join(config, "projects", "p", id+".jsonl"), claudeNote(id, "/s/"+id, "", 1))
	}

	report := scanAt(Source{Agent: "claude", ConfigDir: config}, now.AddDate(0, 0, -Days), cache, false, now)

	dirs := map[string]bool{}
	for _, e := range report.Events {
		dirs[e.Dir] = true
	}
	if report.Sessions != logs || len(report.Events) != logs || len(dirs) != logs {
		t.Fatalf("sessions = %d, events = %d, skills = %d, want %d of each", report.Sessions, len(report.Events), len(dirs), logs)
	}
}

func TestReaderTarget_CacheOnlyDoesNotWaitForAScan(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	scanMu.Lock() // a scan in progress
	defer scanMu.Unlock()

	done := make(chan struct{})
	go func() {
		defer close(done)
		NewReader(true, nil).Target("claude", config.TargetConfig{Path: filepath.Join(home, ".claude", "skills")}, "")
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("a cache-only read waited for the scan")
	}
}

// PI_CODING_AGENT_DIR gives Pi and OMP one sessions folder: a load in it is one load, and
// both targets say that the other counted it.
func TestReaderTarget_CountsTheFolderPiAndOmpShareOnce(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("PI_CODING_AGENT_DIR", dir)
	t.Setenv("PI_CODING_AGENT_SESSION_DIR", "")
	shared := filepath.Join(home, ".agents", "skills")
	logAt(t, filepath.Join(dir, "sessions", "p", "a.jsonl"), recent(ompCall(stamp(1), "read", shared+"/review/SKILL.md")))
	targets := map[string]config.TargetConfig{
		"omp":       {Path: filepath.Join(dir, "skills")},
		"pi":        {Path: filepath.Join(dir, "skills")},
		"universal": {Path: shared},
	}
	reader := NewReader(false, targets)

	used := reader.Target("universal", targets["universal"], "")

	if used == nil {
		t.Fatal("universal has no usage")
	}
	if got := used.Skill(filepath.Join("/src", "review"), "review", 10).Count; got != 1 {
		t.Errorf("review = %d, want 1", got)
	}
	if got := strings.Join(used.Summary().From, " "); got != "omp pi" {
		t.Errorf("from = %q, want omp pi", got)
	}
	if got := strings.Join(SharingLogs("pi", targets, ""), " "); got != "omp pi universal" {
		t.Errorf("sharing = %q, want omp pi universal", got)
	}
}

// OMP's logs are read one level deeper than Pi's, so a folder Pi moved its sessions to
// can lie inside what is read already. One that is deeper still is read on its own.
func TestReaderTarget_CountsASessionFolderInsideOMPsOnce(t *testing.T) {
	for name, tc := range map[string]struct {
		variable bool   // PI_CODING_AGENT_DIR names the folder, so Pi and OMP share it
		moved    string // inside that folder
	}{
		"shared, one level":  {true, "sessions/p"},
		"shared, two levels": {true, "sessions/p/custom"},
		"shared, deeper":     {true, "sessions/p/custom/more"},
		"shared, outside":    {true, "elsewhere/p"},
		"OMP's own folder":   {false, "sessions/p/custom"},
	} {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			dir := filepath.Join(home, ".omp", "agent")
			t.Setenv("HOME", home)
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("PI_CODING_AGENT_DIR", "")
			if tc.variable {
				dir = filepath.Join(home, "both")
				t.Setenv("PI_CODING_AGENT_DIR", dir)
			}
			moved := filepath.Join(dir, filepath.FromSlash(tc.moved))
			t.Setenv("PI_CODING_AGENT_SESSION_DIR", moved)
			shared := filepath.Join(home, ".agents", "skills")
			logAt(t, filepath.Join(moved, "a.jsonl"), recent(ompCall(stamp(1), "read", shared+"/review/SKILL.md")))

			used := NewReader(false, nil).Target("universal", config.TargetConfig{Path: shared}, "")

			if used == nil {
				t.Fatal("universal has no usage")
			}
			if got := used.Skill(filepath.Join("/src", "review"), "review", 10).Count; got != 1 {
				t.Errorf("review = %d, want 1", got)
			}
		})
	}
}

// The variable belongs to the account's shell, whichever of the two tools the account is of.
func TestSourcesFor_AccountOfPiOrOmpOwnsTheSharedVariable(t *testing.T) {
	home, work := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PI_CODING_AGENT_DIR", work)
	t.Setenv("PI_CODING_AGENT_SESSION_DIR", "")

	srcs, _ := sourcesFor("universal", config.TargetConfig{Path: filepath.Join(home, ".agents", "skills")}, "", []Source{{Agent: "omp", ConfigDir: work}})

	if want := (Source{Agent: "pi", ConfigDir: filepath.Join(home, ".pi", "agent")}); !slices.Contains(srcs, want) {
		t.Errorf("sources = %+v, want Pi's own folder", srcs)
	}
}
