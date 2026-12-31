package memory

import (
	"errors"
	"html"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yuin/goldmark"
	"time"

	syncpkg "skillshare/internal/sync"
)

// notesFolder writes the files as another tool would, so nothing is recorded.
func notesFolder(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	recapFiles(t, root, files)
	return root
}

func addEvents(t *testing.T, content, date string, events ...logEvent) string {
	t.Helper()
	for _, e := range events {
		var err error
		if content, err = addToLog(content, date, e); err != nil {
			t.Fatal(err)
		}
	}
	return content
}

func TestLogKeepsTheNewestDayFirstAndEventsInOrder(t *testing.T) {
	odd := "ops/部署 [prod] (1)#%.md"
	log := addEvents(t, "", "2026-12-30", logEvent{eventCreation, odd, ""})
	log = addEvents(t, log, "2026-12-31", logEvent{eventCreation, "b.md", ""}, logEvent{eventMove, odd, "a b.md"})
	log = addEvents(t, log, "2026-12-30", logEvent{eventDeletion, "c.md", ""})
	want := `# Memory Update Log

## 2026-12-31

- **Creation**: [b.md](b.md)
- **Move**: [a b.md](a%20b.md) → [ops/部署 \[prod\] (1)#%.md](ops/部署%20[prod]%20%281%29%23%25.md)

## 2026-12-30

- **Creation**: [ops/部署 \[prod\] (1)#%.md](ops/部署%20[prod]%20%281%29%23%25.md)
- **Deletion**: [c.md](c.md)
`
	if log != want {
		t.Fatalf("got:\n%s", log)
	}
	if days := readLog(log); len(days) != 2 || !slices.Equal(days[0].events, []logEvent{{eventCreation, "b.md", ""}, {eventMove, odd, "a b.md"}}) {
		t.Fatalf("read back: %+v", days)
	}
}

func TestOnlyUpdatesInARowBecomeOneEntry(t *testing.T) {
	update, other := logEvent{eventUpdate, "a.md", ""}, logEvent{eventUpdate, "b.md", ""}
	archive, restore := logEvent{eventArchive, "a.md", ""}, logEvent{eventRestore, "a.md", ""}
	create, remove := logEvent{eventCreation, "a.md", ""}, logEvent{eventDeletion, "a.md", ""}
	away, back := logEvent{eventMove, "c.md", "a.md"}, logEvent{eventMove, "a.md", "c.md"}
	log := addEvents(t, "", "2026-12-31", create, update, other, update, archive, restore, archive, update, remove, create, update, away, update, back, update, remove, remove)
	want := []logEvent{create, update, other, archive, restore, archive, update, remove, create, update, away, update, back, update, remove, remove}
	if got := readLog(log)[0].events; !slices.Equal(got, want) {
		t.Fatalf("got %+v", got)
	}
	if got := readLog(addEvents(t, log, "2027-01-01", update)); len(got) != 2 {
		t.Fatalf("the next day needs its own entry: %+v", got)
	}
}

func TestLogKeepsWhatElseIsInTheFile(t *testing.T) {
	e := logEvent{eventUpdate, "a.md", ""}
	for name, tc := range map[string]struct{ before, after string }{
		"prose and other sections": {
			"# History\n\n## 2026-12-31\n* **Update**: Added a table for [B](b.md).\n\nAsk first.\n\n\n## Notes\n\n- keep\n",
			"# History\n\n## 2026-12-31\n* **Update**: Added a table for [B](b.md).\n\nAsk first.\n- **Update**: [a.md](a.md)\n\n\n## Notes\n\n- keep\n",
		},
		"an empty day":       {"# L\n\n## 2026-12-31\n", "# L\n\n## 2026-12-31\n\n- **Update**: [a.md](a.md)\n"},
		"no day yet":         {"# L\n\nOurs.", "# L\n\nOurs.\n\n## 2026-12-31\n\n- **Update**: [a.md](a.md)\n"},
		"Windows line ends":  {"\uFEFF# L\r\n\r\n## 2026-12-30\r\n\r\n- x\r\n", "\uFEFF# L\r\n\r\n## 2026-12-31\r\n\r\n- **Update**: [a.md](a.md)\r\n\r\n## 2026-12-30\r\n\r\n- x\r\n"},
		"a later day exists": {"# L\n\n## 2027-01-01\n\n- x\n", "# L\n\n## 2027-01-01\n\n- x\n\n## 2026-12-31\n\n- **Update**: [a.md](a.md)\n"},
		"a day twice":        {"# L\n\n## 2026-12-31\n\n- x\n\n## 2026-12-31\n\n- y\n", "# L\n\n## 2026-12-31\n\n- x\n\n## 2026-12-31\n\n- y\n- **Update**: [a.md](a.md)\n"},
		"dates in an example": {
			"# L\n\n```\n## 2026-12-31\n- **Update**: [a.md](a.md)\n```\n",
			"# L\n\n```\n## 2026-12-31\n- **Update**: [a.md](a.md)\n```\n\n## 2026-12-31\n\n- **Update**: [a.md](a.md)\n",
		},
		"spaces that break a line":        {"# L\n\n## 2026-12-31\n\nOurs,  \nmore.  \n\n\n", "# L\n\n## 2026-12-31\n\nOurs,  \nmore.  \n- **Update**: [a.md](a.md)\n\n\n"},
		"Windows blank lines":             {"# L\r\n\r\n## 2026-12-31\r\n\r\nOurs.  \r\n\r\n\r\n", "# L\r\n\r\n## 2026-12-31\r\n\r\nOurs.  \r\n- **Update**: [a.md](a.md)\r\n\r\n\r\n"},
		"blank lines at the end":          {"# L\n\nOurs.  \n\n\n", "# L\n\nOurs.  \n\n\n## 2026-12-31\n\n- **Update**: [a.md](a.md)\n"},
		"spaces without a line end":       {"# L\n\n## 2026-12-31\n\nOurs.  ", "# L\n\n## 2026-12-31\n\nOurs.  \n- **Update**: [a.md](a.md)\n"},
		"nothing but blank lines":         {"\r\n\r\n", "\r\n\r\n# Memory Update Log\r\n\r\n## 2026-12-31\r\n\r\n- **Update**: [a.md](a.md)\r\n"},
		"blank lines before an older day": {"# L\n\nOurs.  \n\n\n\n## 2026-12-30\n\n- x  \n", "# L\n\nOurs.  \n\n\n\n## 2026-12-31\n\n- **Update**: [a.md](a.md)\n\n## 2026-12-30\n\n- x  \n"},
	} {
		got := addEvents(t, tc.before, "2026-12-31", e)
		if got != tc.after {
			t.Errorf("%s:\n%q\nwant\n%q", name, got, tc.after)
		}
		// Whatever is expected above, taking the new part out must give the file back.
		same := 0
		for same < len(tc.before) && tc.before[same] == got[same] {
			same++
		}
		if !strings.HasSuffix(got, tc.before[same:]) {
			t.Errorf("%s: more than an insertion: %q", name, got)
		}
	}
	for _, content := range []string{
		"---\ntype: guide\n---\n# My log\n",
		"# L\n\n## 2026-12-31\n\n```\nnever closed\n",
		"# L\n\n<!-- never closed\n",
	} {
		if got, err := addToLog(content, "2026-12-31", e); !errors.Is(err, errLogFormat) {
			t.Errorf("%q: %q %v", content, got, err)
		}
	}
}

func TestOnlyPlainEntriesAreRead(t *testing.T) {
	days := readLog("# L\n\n- **Update**: [no day](n.md)\n\n## 2026-12-31\n\n- **Update**: [A title](<a%20b.md>)\n- **Update**: Rewrote [B](b.md).\n- **Archive**: [C](c.md)\n\n  because\n- **Update**: [out](../o.md)\n- **Update**: [web](https://x.io/w.md)\n- **Move**: [half](h.md)\n- [D](d.md)\n\n## 2026-13-40\n\n- **Update**: [E](e.md)\n")
	if len(days) != 1 || !slices.Equal(days[0].events, []logEvent{{eventUpdate, "a b.md", ""}}) {
		t.Fatalf("got %+v", days)
	}
}

// Every change of a note in a new folder is recorded, and its log names no text.
func TestANewFolderRecordsWhatHappensToItsNotes(t *testing.T) {
	root := t.TempDir()
	if err := Init(root, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "log.md")); !os.IsNotExist(err) {
		t.Fatalf("the starter files are no history: %v", err)
	}
	keep := func(n Note, err error) Note {
		t.Helper()
		if err != nil || n.LogError != "" {
			t.Fatalf("%+v %v", n, err)
		}
		return n
	}
	n := keep(Write(root, "ops/a.md", "# Secret title\n\nprivate text\n", ""))
	// New line ends alone are no change of the note.
	n = keep(Write(root, "ops/a.md", strings.ReplaceAll(n.Content, "\n", "\r\n"), n.Version))
	n = keep(Write(root, "ops/a.md", n.Content+"more\n", n.Version))
	n = keep(Write(root, "ops/a.md", n.Content+"again\n", n.Version))
	n = keep(Archive(root, "ops/a.md", "private reason", n.Version, time.Now()))
	n = keep(Restore(root, "ops/a.md", n.Version))
	n = keep(Move(root, "ops/a.md", "b.md", n.Version))
	n = keep(Write(root, "b.md", "---\nstatus: deprecated\nsuperseded_by: ./c.md\n---\n"+n.Content, n.Version))
	index, err := Read(root, "index.md")
	if err != nil {
		t.Fatal(err)
	}
	keep(Write(root, "index.md", index.Content+"\n- [B](b.md)\n", index.Version))
	keep(Delete(root, "b.md", n.Version))
	log, err := Read(root, "log.md")
	if err != nil {
		t.Fatal(err)
	}
	want := "# Memory Update Log\n\n## " + time.Now().Format(time.DateOnly) + `

- **Creation**: [ops/a.md](ops/a.md)
- **Update**: [ops/a.md](ops/a.md)
- **Archive**: [ops/a.md](ops/a.md)
- **Restore**: [ops/a.md](ops/a.md)
- **Move**: [ops/a.md](ops/a.md) → [b.md](b.md)
- **Deprecation**: [b.md](b.md)
- **Deletion**: [b.md](b.md)
`
	if log.Content != want {
		t.Fatalf("got:\n%s", log.Content)
	}
	log = keep(Write(root, "log.md", log.Content+"\nMine.\n", log.Version))
	if after, _ := Read(root, "log.md"); after.Content != want+"\nMine.\n" {
		t.Fatalf("an edit of the log is no event:\n%s", after.Content)
	}
	if n, err := Move(root, "log.md", "old-log.md", log.Version); err != nil || n.LogError != "" {
		t.Fatalf("%q %v", n.LogError, err)
	}
	if _, err := os.Stat(filepath.Join(root, "log.md")); !os.IsNotExist(err) {
		t.Fatalf("moving the log must not start a new one: %v", err)
	}
}

func TestNoFolderGetsALogWithoutAskingForIt(t *testing.T) {
	const mine = "# Diary\n\n## 2026-12-01\n\n- **Update**: [x.md](x.md)\n"
	for name, files := range map[string]map[string]string{
		"plain":                {"index.md": "# I\n", "a.md": "# A\n"},
		"a log of its own":     {"index.md": "# I\n", "a.md": "# A\n", "log.md": mine},
		"declared":             {"index.md": "---\nokf_version: \"0.3\"\n---\n", "a.md": "# A\n", "log.md": mine},
		"turned off":           {"index.md": "---\nokf_version: \"0.3\"\nx-skillshare-log: false\n---\n", "a.md": "# A\n"},
		"asked for by a note":  {"index.md": "# I\n", "a.md": "---\nx-skillshare-log: true\n---\n# A\n"},
		"by a lower index":     {"ops/index.md": "---\nx-skillshare-log: true\n---\n", "a.md": "# A\n"},
		"after another init":   {"a.md": "# A\n"},
		"in an example of one": {"index.md": "# I\n\n```yaml\nx-skillshare-log: true\n```\n", "a.md": "# A\n"},
	} {
		root := notesFolder(t, files)
		if name == "after another init" {
			if err := Init(root, false); err != nil {
				t.Fatal(err)
			}
		}
		n, err := Read(root, "a.md")
		if err != nil {
			t.Fatal(err)
		}
		if n, err = Write(root, "a.md", n.Content+"new\n", n.Version); err != nil || n.LogError != "" {
			t.Errorf("%s: %q %v", name, n.LogError, err)
		}
		if _, err := Move(root, "a.md", "b.md", n.Version); err != nil {
			t.Error(err)
		}
		got, err := os.ReadFile(filepath.Join(root, "log.md"))
		if want, had := files["log.md"]; string(got) != want || had == os.IsNotExist(err) {
			t.Errorf("%s: log is %q %v", name, got, err)
		}
	}
}

func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		data, _ := os.ReadFile(filepath.Join(root, entry.Name()))
		files[entry.Name()] = string(data)
	}
	return files
}

func TestTurningTheLogOnChangesOnlyTheIndex(t *testing.T) {
	files := map[string]string{"INDEX.md": "# I\n\nMine.\n", "LEARNED.md": "# L\n", "a.md": "---\nstatus: draft\n---\n# A\n"}
	root := notesFolder(t, files)
	for range 2 {
		if err := Init(root, true); err != nil {
			t.Fatal(err)
		}
		files["INDEX.md"] = "---\nx-skillshare-log: true\n---\n# I\n\nMine.\n"
		if got := snapshot(t, root); len(got) != 3 || got["INDEX.md"] != files["INDEX.md"] || got["LEARNED.md"] != files["LEARNED.md"] || got["a.md"] != files["a.md"] {
			t.Fatalf("got %q", got)
		}
	}
	if n, err := Write(root, "b.md", "# B\n", ""); err != nil || n.LogError != "" {
		t.Fatalf("%q %v", n.LogError, err)
	}
	if log, err := Read(root, "log.md"); err != nil || !strings.Contains(log.Content, "- **Creation**: [b.md](b.md)") {
		t.Fatalf("%q %v", log.Content, err)
	}
	if err := Init(root, true); err != nil {
		t.Fatalf("turning it on again: %v", err)
	}
}

func TestTurningTheLogOnRefusesBeforeItWrites(t *testing.T) {
	declared := "---\nokf_version: \"0.3\"\n---\n"
	for name, tc := range map[string]struct {
		files map[string]string
		link  bool
		want  error
	}{
		"a note named log.md":      {files: map[string]string{"index.md": "# I\n", "log.md": "# Diary\n"}, want: errLogExists},
		"no index and a note":      {files: map[string]string{"log.md": "# Diary\n"}, want: errLogExists},
		"a log of another form":    {files: map[string]string{"index.md": declared, "log.md": "---\ntype: x\n---\n"}, want: errLogFormat},
		"an index nobody can edit": {files: map[string]string{"index.md": "---\ntitle: [x\n---\n"}, want: ErrFrontmatter},
		"a linked log":             {files: map[string]string{"index.md": declared}, link: true},
	} {
		root := notesFolder(t, tc.files)
		if tc.link {
			target := filepath.Join(t.TempDir(), "elsewhere.md")
			if err := os.WriteFile(target, []byte("# Mine\n"), 0644); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, filepath.Join(root, "log.md")); err != nil {
				t.Skip(err)
			}
		}
		before := snapshot(t, root)
		err := Init(root, true)
		if err == nil || tc.want != nil && !errors.Is(err, tc.want) {
			t.Errorf("%s: %v", name, err)
		}
		if after := snapshot(t, root); len(after) != len(before) || after["index.md"] != before["index.md"] || after["log.md"] != before["log.md"] {
			t.Errorf("%s changed the folder: %q", name, after)
		}
	}
	for _, index := range []string{declared, "---\nx-skillshare-log: false\n---\n"} {
		root := notesFolder(t, map[string]string{"index.md": index, "log.md": "# L\n\nOurs.\n"})
		if err := Init(root, true); err != nil {
			t.Errorf("%q says that log.md is a log: %v", index, err)
		}
	}
}

// The note is saved whatever becomes of the log, and the caller is told.
func TestANoteIsSavedWhenTheLogCannotBe(t *testing.T) {
	index := "---\nx-skillshare-log: true\n---\n"
	for name, log := range map[string]string{
		"another form": "---\ntype: x\n---\n# Mine\n",
		"unclosed":     "# L\n\n```\n",
		"full":         "# L\n\n" + strings.Repeat("x", MaxNoteBytes-10) + "\n",
		"not text":     "\xff\xfe",
	} {
		root := notesFolder(t, map[string]string{"index.md": index, "log.md": log, "old.md": "# O\n"})
		n, err := Write(root, "a.md", "# A\n", "")
		if err != nil || n.LogError == "" || n.Content != "# A\n" {
			t.Errorf("%s: write %q %v", name, n.LogError, err)
		}
		if n, err = Move(root, "a.md", "b.md", n.Version); err != nil || n.LogError == "" || n.Path != "b.md" {
			t.Errorf("%s: move %q %v", name, n.LogError, err)
		}
		if n, err = Delete(root, "b.md", n.Version); err != nil || n.LogError == "" {
			t.Errorf("%s: delete %q %v", name, n.LogError, err)
		}
		files := snapshot(t, root)
		if _, there := files["b.md"]; there || files["log.md"] != log {
			t.Errorf("%s: the log changed or the note stayed", name)
		}
	}
}

func TestTwoSpellingsOfTheLogAreLeftAlone(t *testing.T) {
	root := notesFolder(t, map[string]string{"index.md": "---\nx-skillshare-log: true\n---\n", "log.md": "# a\n", "LOG.md": "# b\n"})
	if names, _ := rootFiles(root, logName); len(names) != 2 {
		t.Skip("this disk ignores case")
	}
	if n, err := Write(root, "a.md", "# A\n", ""); err != nil || !strings.Contains(n.LogError, "two spellings") {
		t.Fatalf("%q %v", n.LogError, err)
	}
	if files := snapshot(t, root); files["log.md"] != "# a\n" || files["LOG.md"] != "# b\n" {
		t.Fatalf("%q", files)
	}
}

// Two programs that add an entry at once both keep theirs.
func TestAnEntryNeverReplacesOneAddedInBetween(t *testing.T) {
	root := notesFolder(t, map[string]string{"index.md": "---\nx-skillshare-log: true\n---\n", "log.md": "# L\n"})
	log, err := Read(root, "log.md")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "log.md"), []byte("# L\n\nTheirs.\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := publish(root, "log.md", root, "# L\n\nOurs.\n", log.Version, 0644); !errors.Is(err, ErrConflict) {
		t.Fatalf("%v", err)
	}
	if n, err := Write(root, "a.md", "# A\n", ""); err != nil || n.LogError != "" {
		t.Fatalf("%q %v", n.LogError, err)
	}
	if now, _ := Read(root, "log.md"); !strings.HasPrefix(now.Content, "# L\n\nTheirs.\n\n## ") {
		t.Fatalf("got %q", now.Content)
	}
}

func TestTheLogStaysOutOfSearchesAndSuggestions(t *testing.T) {
	log := "# Memory Update Log\n\n## 2026-12-31\n\n- **Update**: [walrus.md](walrus.md)\n"
	files := map[string]string{"index.md": "---\nx-skillshare-log: true\n---\n- [W](walrus.md)\n- [N](ops/log.md)\n", "walrus.md": "# W\n\nwalrus\n", "log.md": log, "ops/log.md": "# Ops\n\nwalrus\n"}
	root := notesFolder(t, files)
	found := func() (paths []string) {
		results, err := Recall(root, "walrus", 10, History{})
		if err != nil {
			t.Fatal(err)
		}
		for _, hit := range results.Hits {
			paths = append(paths, hit.Path)
		}
		slices.Sort(paths)
		return paths
	}
	// Any other log.md of the folder is an ordinary note.
	if got := found(); !slices.Equal(got, []string{"index.md", "ops/log.md", "walrus.md"}) {
		t.Errorf("found %v", got)
	}
	for query, want := range map[string]int{"": 4, "walrus": 3, "log.md": 3} {
		if visible, _, err := ListWithReplacements(root, query); err != nil || len(visible) != want {
			t.Errorf("the page lists %d for %q, want %d", len(visible), query, want)
		}
		if listed, err := List(root, query); err != nil || len(listed) != want {
			t.Errorf("list %q: %+v %v", query, listed, err)
		}
	}
	findings, err := Doctor(root, "")
	if err != nil || len(findings) != 0 {
		t.Errorf("findings %+v %v", findings, err)
	}
	overview, err := Recent(root)
	if err != nil || overview.Count != 3 || slices.ContainsFunc(overview.Notes, func(n Note) bool { return n.Path == "log.md" }) {
		t.Errorf("recent %+v %v", overview, err)
	}
	n, err := Read(root, "log.md")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Archive(root, "log.md", "x", n.Version, time.Now()); !errors.Is(err, ErrArchiveKept) {
		t.Errorf("archive: %v", err)
	}
}

func TestRecapListsWhatTheLogRecorded(t *testing.T) {
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	log := addEvents(t, "", "2026-12-01", logEvent{eventCreation, "old.md", ""})
	log = addEvents(t, log, "2026-12-29", logEvent{eventCreation, "new.md", ""}, logEvent{eventUpdate, "old.md", ""}, logEvent{eventArchive, "arch.md", ""}, logEvent{eventCreation, "moved.md", ""}, logEvent{eventUpdate, "from.md", ""})
	log = addEvents(t, log, "2026-12-30", logEvent{eventUpdate, "new.md", ""}, logEvent{eventRestore, "arch.md", ""}, logEvent{eventMove, "to.md", "from.md"}, logEvent{eventDeletion, "gone.md", ""}, logEvent{eventDeletion, "back.md", ""}, logEvent{eventDeprecation, "dep.md", ""}, logEvent{eventMove, "y.md", "x.md"}, logEvent{eventMove, "x.md", "y.md"})
	files := map[string]string{"index.md": "---\nx-skillshare-log: true\n---\n", "log.md": log, "seen.md": "# S\n"}
	for _, name := range []string{"new.md", "old.md", "arch.md", "moved.md", "to.md", "dep.md", "still.md", "back.md"} {
		files[name] = "# N\n"
	}
	root := notesFolder(t, files)
	for name := range files {
		at := now.Add(-time.Hour)
		if name == "still.md" || name == "index.md" {
			at = now.AddDate(0, -2, 0)
		}
		if err := os.Chtimes(filepath.Join(root, name), at, at); err != nil {
			t.Fatal(err)
		}
	}
	report, err := Recap(root, "", 7, now)
	if err != nil || report.Mode != RecapLog {
		t.Fatalf("%+v %v", report, err)
	}
	got := map[string]string{}
	for _, c := range report.Changes {
		text := c.Kind
		if c.From != "" {
			text += " from " + c.From
		}
		for _, e := range c.Events {
			text += " " + e.Date[8:] + e.Kind
		}
		got[c.Path] = text
		if (c.ModifiedAt != "") != (c.Kind == "modified") {
			t.Errorf("%s: a file time belongs to what no entry names: %+v", c.Path, c)
		}
	}
	want := map[string]string{
		"new.md": "added 29added 30edited", "old.md": "edited 29edited", "arch.md": "restored 29archived 30restored", "moved.md": "added 29added",
		"to.md": "moved from from.md 29edited 30moved", "gone.md": "removed 30removed", "dep.md": "superseded 30superseded", "seen.md": "modified", "back.md": "modified 30removed", "x.md": "moved 30moved 30moved",
	}
	for path, text := range want {
		if got[path] != text {
			t.Errorf("%s: %q, want %q", path, got[path], text)
		}
	}
	if len(got) != len(want) || len(report.Changes) != len(want) {
		t.Errorf("got %v", got)
	}
	if codes := recapLimits(report); !slices.Equal(codes, []string{"log", "no_git"}) {
		t.Errorf("limits %v", codes)
	}
	if early, err := Recap(root, "", 60, now); err != nil || !slices.Contains(recapLimits(early), "log_starts_in_period") {
		t.Errorf("limits %+v %v", early.Limitations, err)
	}
}

// The path of a deleted note can be taken by another one. Neither history may
// hide the other, and the deletion does not travel with the note that came later.
func TestRecapKeepsBothNotesThatHadOnePath(t *testing.T) {
	c := func(path string) logEvent { return logEvent{eventCreation, path, ""} }
	del := func(path string) logEvent { return logEvent{eventDeletion, path, ""} }
	mv := func(from, to string) logEvent { return logEvent{eventMove, to, from} }
	full := []logEvent{c("a.md"), {eventUpdate, "a.md", ""}, {eventArchive, "a.md", ""}, {eventRestore, "a.md", ""}, c("b.md"), del("a.md"), mv("b.md", "a.md")}
	const gone = "a.md removed: added edited archived restored removed"
	for name, tc := range map[string]struct {
		events []logEvent
		files  []string
		want   []string
		counts map[string]int
	}{
		"moved in":            {full, []string{"a.md"}, []string{gone, "a.md added from b.md: added moved"}, map[string]int{"removed": 1, "added": 1}},
		"moved in, then on":   {append(slices.Clone(full), mv("a.md", "c.md")), []string{"c.md"}, []string{gone, "c.md added from b.md: added moved moved"}, map[string]int{"removed": 1, "added": 1}},
		"moved in, then back": {append(slices.Clone(full), mv("a.md", "b.md")), []string{"b.md"}, []string{gone, "b.md added: added moved moved"}, map[string]int{"removed": 1, "added": 1}},
		"moved in, on, and the first one restored": {append(slices.Clone(full), mv("a.md", "c.md"), logEvent{eventRestore, "a.md", ""}), []string{"a.md", "c.md"},
			[]string{"a.md restored: added edited archived restored removed restored", "c.md added from b.md: added moved moved"}, map[string]int{"restored": 1, "added": 1}},
		"made again, then moved":   {[]logEvent{c("a.md"), del("a.md"), c("a.md"), mv("a.md", "c.md")}, []string{"c.md"}, []string{"a.md removed: added removed", "c.md added from a.md: added moved"}, map[string]int{"removed": 1, "added": 1}},
		"deleted twice":            {[]logEvent{del("a.md"), del("a.md")}, nil, []string{"a.md removed: removed removed"}, map[string]int{"removed": 1}},
		"made again":               {[]logEvent{del("a.md"), c("a.md")}, []string{"a.md"}, []string{"a.md removed: removed", "a.md added: added"}, map[string]int{"removed": 1, "added": 1}},
		"both deleted":             {append(slices.Clone(full), del("a.md")), nil, []string{gone, "a.md removed from b.md: added moved removed"}, map[string]int{"removed": 2}},
		"restored":                 {[]logEvent{del("a.md"), {eventRestore, "a.md", ""}}, []string{"a.md"}, []string{"a.md restored: removed restored"}, map[string]int{"restored": 1}},
		"unrecorded disappearance": {[]logEvent{{eventUpdate, "a.md", ""}, c("b.md"), mv("b.md", "a.md"), mv("a.md", "c.md")}, []string{"c.md"}, []string{"a.md edited: edited", "c.md added from b.md: added moved moved"}, map[string]int{"edited": 1, "added": 1}},
	} {
		files := map[string]string{"index.md": "---\nx-skillshare-log: true\n---\n", "log.md": addEvents(t, "", "2026-12-30", tc.events...)}
		for _, path := range tc.files {
			files[path] = "# N\n"
		}
		root, now := notesFolder(t, files), time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
		old := now.AddDate(0, -2, 0)
		if err := os.Chtimes(filepath.Join(root, "index.md"), old, old); err != nil {
			t.Fatal(err)
		}
		report, err := Recap(root, "", 7, now)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, change := range report.Changes {
			text := change.Path + " " + change.Kind
			if change.From != "" {
				text += " from " + change.From
			}
			text += ":"
			for _, e := range change.Events {
				text += " " + e.Kind
			}
			got = append(got, text)
		}
		if !slices.Equal(got, tc.want) || !maps.Equal(report.Counts, tc.counts) {
			t.Errorf("%s:\n%q %v\nwant\n%q %v", name, got, report.Counts, tc.want, tc.counts)
		}
	}
}

func TestRecapFallsBackToFileTimesWithoutEntries(t *testing.T) {
	const on = "---\nx-skillshare-log: true\n---\n"
	for name, tc := range map[string]struct {
		files map[string]string
		codes []string
	}{
		"none yet":      {map[string]string{"index.md": on}, []string{"file_times", "no_git", "log_empty"}},
		"no entries":    {map[string]string{"index.md": on, "log.md": "# L\n\nOurs.\n"}, []string{"file_times", "no_git", "log_empty"}},
		"not readable":  {map[string]string{"index.md": on, "log.md": "\xff"}, []string{"file_times", "no_git", "log_unreadable"}},
		"not turned on": {map[string]string{"index.md": "# I\n", "log.md": "# L\n\n## 2026-12-31\n\n- **Deletion**: [a.md](a.md)\n"}, []string{"file_times", "no_git"}},
	} {
		report, err := Recap(notesFolder(t, tc.files), "", 7, time.Now())
		if err != nil || report.Mode != RecapFileTimes || !slices.Equal(recapLimits(report), tc.codes) {
			t.Errorf("%s: %s %v %v", name, report.Mode, recapLimits(report), err)
		}
	}
}

// With usable Git history the log adds nothing: each change counts once.
func TestRecapPrefersGitToTheLog(t *testing.T) {
	// An earlier log that is too large to compare is no gap either.
	for _, log := range []string{"# Old\n", strings.Repeat("x", MaxNoteBytes+1)} {
		root := t.TempDir()
		recapGit(t, root, time.Now(), "init", "-q")
		recapFiles(t, root, map[string]string{"index.md": "---\nx-skillshare-log: true\n---\n", "a.md": "# A\n", "log.md": log})
		recapGit(t, root, time.Now(), "add", "-A")
		recapGit(t, root, time.Now().AddDate(0, 0, -30), "commit", "-qm", "notes")
		recapFiles(t, root, map[string]string{"log.md": "# L\n"})
		n, err := Read(root, "a.md")
		if err != nil {
			t.Fatal(err)
		}
		if n, err = Write(root, "a.md", "# A\n\nnew\n", n.Version); err != nil || n.LogError != "" {
			t.Fatalf("%q %v", n.LogError, err)
		}
		report, err := Recap(root, "", 7, time.Now())
		if err != nil || report.Mode != RecapGit || len(report.Changes) != 1 || report.Changes[0].Path != "a.md" || report.Changes[0].Events != nil || len(report.Limitations) != 0 {
			t.Fatalf("%+v %v", report, err)
		}
		if err := os.Remove(filepath.Join(root, "log.md")); err != nil {
			t.Fatal(err)
		}
		if report, err := Recap(root, "", 7, time.Now()); err != nil || len(report.Changes) != 1 {
			t.Fatalf("the log itself is no change: %+v %v", report, err)
		}
	}
}

func TestANoteCannotTakeThePlaceOfTheLog(t *testing.T) {
	root := notesFolder(t, map[string]string{"index.md": "---\nx-skillshare-log: true\n---\n", "a.md": "# A\n"})
	a, err := Read(root, "a.md")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Write(root, "log.md", "# Diary\n", ""); !errors.Is(err, errLogName) {
		t.Errorf("write: %v", err)
	}
	if _, err := Move(root, "a.md", "log.md", a.Version); !errors.Is(err, errLogName) {
		t.Errorf("move: %v", err)
	}
	// A log that was put aside may come back, and any other folder may use the name.
	if _, err := Write(root, "log.md", addEvents(t, "", "2026-12-30", logEvent{eventUpdate, "a.md", ""}), ""); err != nil {
		t.Error(err)
	}
	if _, err := Write(root, "ops/log.md", "# Diary\n", ""); err != nil {
		t.Error(err)
	}
}

func TestRestoringABackupIsRecorded(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	project := filepath.Join(home, "project")
	recapFiles(t, project, map[string]string{".skillshare/config.yaml": "targets: []\nextras:\n  - name: memory\n    source: notes\n    targets: []\n", "other.md": "# O\n"})
	root := filepath.Join(project, "notes")
	if err := Init(root, false); err != nil {
		t.Fatal(err)
	}
	n, err := Write(root, "a.md", "# A\n", "")
	if err != nil {
		t.Fatal(err)
	}
	if n, err = Write(root, "a.md", "# B\n", n.Version); err != nil {
		t.Fatal(err)
	}
	if _, err = Delete(root, "a.md", n.Version); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, "a.md")
	versions, err := syncpkg.FileBackupVersions(file)
	if err != nil || len(versions) == 0 {
		t.Fatalf("%+v %v", versions, err)
	}
	for range 2 { // The second one changes nothing.
		if _, log, err := RestoreBackup(file, versions[0].ID, false); err != nil || log.LogError != "" {
			t.Fatalf("%q %v", log.LogError, err)
		}
	}
	log, err := Read(root, "log.md")
	if err != nil || !strings.HasSuffix(log.Content, "- **Deletion**: [a.md](a.md)\n- **Restore**: [a.md](a.md)\n") {
		t.Fatalf("%q %v", log.Content, err)
	}
	global := filepath.Join(home, "config", "skillshare", "extras", "memory")
	recapFiles(t, home, map[string]string{"config/skillshare/config.yaml": "targets: {}\n"})
	if root, rel := noteAt(filepath.Join(global, "ops", "a.md")); root != global || rel != "ops/a.md" {
		t.Errorf("global note: %q %q", root, rel)
	}
	if root, _ := noteAt(filepath.Join(project, "other.md")); root != "" {
		t.Errorf("a file beside the notes is none: %q", root)
	}
}

// Finding out whether a file is a note looks at configs of projects around it that
// nobody asked to change, so an older format must stay as it is on the disk.
func TestRestoringABackupLeavesConfigsAlone(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	const project = "targets:\n  - name: claude\n    path: .claude/skills\nextras:\n  - name: memory\n    source: notes\n    targets: []\n"
	recapFiles(t, home, map[string]string{
		"config/skillshare/config.yaml":       "source: " + filepath.ToSlash(filepath.Join(home, "skills")) + "\ntargets:\n  claude:\n    path: /tmp/none\nextras:\n  - name: memory\n    targets: []\n",
		"extras/memory/g.md":                  "# G\n",
		"outer/.skillshare/config.yaml":       project,
		"outer/AGENTS.md":                     "# O\n",
		"outer/inner/.skillshare/config.yaml": project,
		"outer/inner/AGENTS.md":               "# I\n",
		"outer/inner/notes/a.md":              "# A\n",
		"loose/a.md":                          "# L\n",
		"loose/hooks.json":                    "{}\n",
	})
	configs := func() (all string) {
		for _, name := range []string{"config/skillshare", "outer/.skillshare", "outer/inner/.skillshare"} {
			entries, err := os.ReadDir(filepath.Join(home, name))
			if err != nil {
				t.Fatal(err)
			}
			for _, entry := range entries {
				all += name + "/" + entry.Name() + "\n"
			}
			data, err := os.ReadFile(filepath.Join(home, name, "config.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			all += string(data)
		}
		return all
	}
	before := configs()
	for _, name := range []string{"outer/AGENTS.md", "outer/inner/AGENTS.md", "outer/inner/notes/a.md", "loose/a.md", "loose/hooks.json", "extras/memory/g.md"} {
		file := filepath.Join(home, name)
		if _, _, err := RestoreBackup(file, "none", false); err == nil {
			t.Errorf("%s: restored a version that does not exist", name)
		}
		if err := syncpkg.BackupFile(file, syncpkg.BackupReasonEdit); err != nil {
			t.Fatal(err)
		}
		versions, err := syncpkg.FileBackupVersions(file)
		if err != nil || len(versions) == 0 {
			t.Fatalf("%s: %+v %v", name, versions, err)
		}
		if err := os.WriteFile(file, []byte("changed\n"), 0644); err != nil {
			t.Fatal(err)
		}
		if _, _, err := RestoreBackup(file, versions[0].ID, false); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if after := configs(); after != before {
			t.Fatalf("%s: a config changed:\n%s\nwas\n%s", name, after, before)
		}
	}
	// The older formats are read all the same.
	for name, want := range map[string]string{"outer/inner/notes/a.md": "outer/inner/notes", "extras/memory/g.md": "extras/memory", "outer/inner/AGENTS.md": ""} {
		if want != "" {
			want = filepath.Join(home, want)
		}
		if root, _ := noteAt(filepath.Join(home, name)); root != want {
			t.Errorf("%s: %q, want %q", name, root, want)
		}
	}
}

// A folder is asked for a log before anything in it is written, so a refusal
// leaves it as it was.
func TestTurningTheLogOnNeedsAPlaceForIt(t *testing.T) {
	full := "# L\n\n## 2026-01-01\n\n"
	full += strings.Repeat("x", MaxNoteBytes-5-len(full))
	declared := "---\nokf_version: \"0.3\"\n---\n"
	for name, tc := range map[string]struct {
		files map[string]string
		make  func(log string) error
		want  error
	}{
		"nothing but a link":   {map[string]string{}, func(log string) error { return os.Symlink("elsewhere.md", log) }, errLogKind},
		"nothing but a folder": {map[string]string{}, func(log string) error { return os.Mkdir(log, 0755) }, errLogKind},
		"a full log":           {map[string]string{"index.md": declared, "log.md": full}, nil, errLogFull},
		"a full index":         {map[string]string{"index.md": "# I\n" + strings.Repeat("x", MaxNoteBytes-9)}, nil, errNoteSize},
	} {
		root := notesFolder(t, tc.files)
		if tc.make != nil {
			if err := tc.make(filepath.Join(root, "log.md")); err != nil {
				t.Skip(err)
			}
		}
		before := snapshot(t, root)
		if err := Init(root, true); !errors.Is(err, tc.want) {
			t.Errorf("%s: %v", name, err)
		}
		if after := snapshot(t, root); !maps.Equal(after, before) {
			t.Errorf("%s: the folder changed", name)
		}
	}
	// Without being asked for a log, a folder is still set up beside such a name.
	root := notesFolder(t, nil)
	if err := os.Mkdir(filepath.Join(root, "log.md"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := Init(root, false); err != nil {
		t.Fatal(err)
	}
	if n, err := Write(root, "a.md", "# A\n", ""); err != nil || n.LogError != "" {
		t.Errorf("%q %v", n.LogError, err)
	}
}

// The name that is checked has to be the name that is written.
func TestASpaceCannotHideAReservedName(t *testing.T) {
	root := notesFolder(t, map[string]string{"INDEX.md": "---\nx-skillshare-log: true\n---\n", "a.md": "# A\n"})
	a, err := Read(root, "a.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{" log.md", " INDEX.md", "\u00a0index.md", " ops/x.md", "\tb.md"} {
		if n, err := Write(root, rel, "# Diary\n", ""); err == nil {
			t.Errorf("wrote %q as %q", rel, n.Path)
		}
		if n, err := Move(root, "a.md", rel, a.Version); err == nil {
			t.Errorf("moved to %q as %q", rel, n.Path)
		}
	}
	if got := snapshot(t, root); len(got) != 2 {
		t.Errorf("files: %q", got)
	}
	if _, err := Write(root, "two words/a b.md", "# B\n", ""); err != nil {
		t.Errorf("spaces inside a name are fine: %v", err)
	}
}

func TestALogFailureHasACodeThePageCanWord(t *testing.T) {
	for code, log := range map[string]string{"format": "---\ntype: x\n---\n", "full": "# L\n\n" + strings.Repeat("x", MaxNoteBytes-5)} {
		root := notesFolder(t, map[string]string{"index.md": "---\nx-skillshare-log: true\n---\n", "log.md": log})
		if n, err := Write(root, "a.md", "# A\n", ""); err != nil || n.LogCode != code || n.LogError == "" {
			t.Errorf("%s: %+v %v", code, n.LogFailure, err)
		}
	}
	root := notesFolder(t, map[string]string{"index.md": "---\nx-skillshare-log: true\n---\n"})
	if err := os.Mkdir(filepath.Join(root, "log.md"), 0755); err != nil {
		t.Fatal(err)
	}
	if n, err := Write(root, "a.md", "# A\n", ""); err != nil || n.LogCode != "kind" {
		t.Errorf("kind: %+v %v", n.LogFailure, err)
	}
}

// A broken index still asks for its log in words anyone can read, so the change
// is not lost in silence. A folder that never asked hears nothing.
func TestABrokenIndexSaysWhetherTheLogWasAskedFor(t *testing.T) {
	const asked = "---\nx-skillshare-log: true\n"
	for name, tc := range map[string]struct {
		files map[string]string
		code  string
	}{
		"broken YAML":              {map[string]string{"index.md": asked + "tags: [\n---\n"}, "index"},
		"not UTF-8":                {map[string]string{"index.md": asked + "---\n\xff\n"}, "index"},
		"not asked, its own log":   {map[string]string{"index.md": "# I\n\xff\n", "log.md": "# Diary\n"}, ""},
		"turned off, broken YAML":  {map[string]string{"index.md": "---\nx-skillshare-log: false\ntags: [\n---\n"}, ""},
		"only an example in prose": {map[string]string{"index.md": "# I\n\nx-skillshare-log: true\n"}, ""},
	} {
		root := notesFolder(t, tc.files)
		if n, err := Write(root, "a.md", "# A\n", ""); err != nil || n.LogCode != tc.code {
			t.Errorf("%s: %+v %v", name, n.LogFailure, err)
		}
	}
}

func TestALogEntryShowsAndLeadsToItsNote(t *testing.T) {
	for _, rel := range []string{"a_b.md", "__init__.md", "*x*.md", "a`b`.md", "&copy;.md", "a&amp;b.md", "<b>.md", "~~x~~.md", "50% [off] (1).md", "中文 筆記.md"} {
		e := logEvent{kind: eventUpdate, path: rel}
		if got, ok := parseLogEvent(e.String()); !ok || got != e {
			t.Errorf("%s read back as %+v from %s", rel, got, e)
		}
		var page strings.Builder
		if err := goldmark.Convert([]byte(e.String()), &page); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(html.UnescapeString(page.String()), ">"+rel+"</a>") {
			t.Errorf("%s shows as %s", rel, page.String())
		}
	}
	if got := (logEvent{kind: eventUpdate, path: "a_b.md"}).String(); got != "**Update**: [a_b.md](a_b.md)" {
		t.Errorf("an ordinary name is escaped: %s", got)
	}
}
func TestLogRotationSavesHistory(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	now := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	event := logEvent{kind: eventUpdate, path: "note.md"}
	line := "- " + (logEvent{kind: eventCreation, path: strings.Repeat("a", 120) + ".md"}).String() + "\n"
	header := logHeader + "\nKeep this introduction.\n\n## 2026-12-31\n\n"
	full := header + strings.Repeat(line, (MaxNoteBytes-len(header))/len(line))
	full += strings.Repeat(" ", MaxNoteBytes-len(full)-1)
	root := notesFolder(t, map[string]string{"index.md": "---\nx-skillshare-log: true\n---\n", "log.md": full})
	t.Run("unavailable backup store", func(t *testing.T) {
		blocked := filepath.Join(t.TempDir(), "file")
		if err := os.WriteFile(blocked, nil, 0600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("XDG_STATE_HOME", blocked)
		if err := appendLog(root, event, now); err == nil {
			t.Fatal("rotated without backup")
		}
		if log, err := Read(root, "log.md"); err != nil || log.Content != full {
			t.Fatal("changed log after backup failure", err)
		}
	})
	if err := appendLog(root, event, now); err != nil {
		t.Fatal(err)
	}
	log, err := Read(root, "log.md")
	if err != nil || !strings.HasPrefix(log.Content, header) || !strings.Contains(log.Content, event.String()) || len(log.Content) >= MaxNoteBytes {
		t.Fatal(len(log.Content), err)
	}
	versions, err := syncpkg.FileBackupVersions(filepath.Join(root, "log.md"))
	if err != nil || len(versions) != 1 {
		t.Fatal(versions, err)
	}
	data, _, err := syncpkg.ReadFileBackupVersion(filepath.Join(root, "log.md"), versions[0].ID)
	if err != nil || string(data) != full {
		t.Fatal("lost log", err)
	}
}

func TestTrimLogPreservesCustomSectionsAndLaterSameDay(t *testing.T) {
	mixed := "## 2026-12-30\n\n- **Review**: [a.md](a.md)\n- **Update**: [b.md](b.md)\n\n"
	first := "## 2026-12-31\n\n" + strings.Repeat("- **Update**: [c.md](c.md)\n", 11000)
	later := "## 2026-12-31\n\n- **Creation**: [d.md](d.md)\n"
	got := trimLog(logHeader + "\n" + first + "\n" + later + "\n" + mixed)
	if !strings.HasSuffix(got, later+"\n"+mixed) || len(got) >= len(first) {
		t.Fatal("removed newer entries or custom events")
	}
}
