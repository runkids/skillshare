package memory

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"

	syncpkg "skillshare/internal/sync"
	"skillshare/internal/utils"
)

// The events the log records. The words are what a reader of log.md sees.
const (
	eventCreation    = "Creation"
	eventUpdate      = "Update"
	eventDeprecation = "Deprecation"
	eventArchive     = "Archive"
	eventRestore     = "Restore"
	eventDeletion    = "Deletion"
	eventMove        = "Move"
)

const logHeader = "# Memory Update Log\n"

var (
	// Turning the log on would write into a note of the user.
	errLogExists   = errors.New("this folder already has a log.md, and its index does not say that it is a change log; rename it, then turn the log on")
	errLogName     = errors.New("log.md is where this folder records changes; pick another name for the note")
	errLogKind     = errors.New("log.md is a link or a folder, not a file")
	errLogIndex    = errors.New("the index could not be read")
	errLogConflict = errors.New("the folder has log.md in two spellings; keep one")
	errLogFormat   = errors.New("log.md is not a plain list of entries under dates")
	errLogFull     = errors.New("log.md has reached 1 MiB; move its older days to another file")
	errLogSecret   = errors.New("the note's name looks like a password, token or private key, so it was left out of log.md; rename the note")
)

// logEvent is one entry: what happened to which note, and where a moved note was
// before. Titles, text and reasons stay out, as the log outlives a deleted note.
type logEvent struct{ kind, path, from string }

func logLink(rel string) string {
	var label, dest strings.Builder
	name := []rune(rel)
	word := func(i int) bool {
		return i >= 0 && i < len(name) && (unicode.IsLetter(name[i]) || unicode.IsDigit(name[i]))
	}
	for i, r := range name {
		// Escape only what Markdown would read as its own, so other letters stay
		// readable: an underscore between letters is just that.
		if strings.ContainsRune("\\[]<>&*`~", r) || r == '_' && !(word(i-1) && word(i+1)) {
			label.WriteByte('\\')
		}
		label.WriteRune(r)
		if r <= ' ' || r == 0x7f || strings.ContainsRune("%()<>?#\\&`", r) {
			fmt.Fprintf(&dest, "%%%02X", r)
		} else {
			dest.WriteRune(r)
		}
	}
	return "[" + label.String() + "](" + dest.String() + ")"
}

func (e logEvent) String() string {
	line := "**" + e.kind + "**: "
	if e.from != "" {
		line += logLink(e.from) + " → "
	}
	return line + logLink(e.path)
}

// logDay is a dated section, with its byte offsets in the file.
type logDay struct {
	date       string
	events     []logEvent
	start, end int
}

const logLinkPattern = `\[(?:\\.|[^\\\[\]])*\]\((?:<([^<>\s]+)>|([^<>()\s]+))\)`

var logEntry = regexp.MustCompile(`^\*\*([A-Z][a-z]+)\*\*: ` + logLinkPattern + `(?: → ` + logLinkPattern + `)?$`)

// readLog returns the dated sections in the order of the file. Prose, examples
// and entries in another form are left out: only a plain entry is evidence.
func readLog(content string) []logDay {
	bom, body := utils.SplitBOM(content)
	source := []byte(body)
	doc := markdown.Parse(text.NewReader(source))
	var days []logDay
	open := false
	for node := doc.FirstChild(); node != nil; node = node.NextSibling() {
		if h, ok := node.(*ast.Heading); ok && h.Level <= 2 && h.Lines().Len() > 0 {
			start := len(bom) + strings.LastIndexByte(body[:h.Lines().At(0).Start], '\n') + 1
			if open {
				days[len(days)-1].end = start
			}
			date := strings.TrimSpace(string(h.Lines().Value(source)))
			_, err := time.Parse(time.DateOnly, date)
			if open = err == nil && h.Level == 2; open {
				days = append(days, logDay{date: date, start: start, end: len(content)})
			}
			continue
		}
		if !open || node.Kind() != ast.KindList {
			continue
		}
		day := &days[len(days)-1]
		for item := node.FirstChild(); item != nil; item = item.NextSibling() {
			line := item.FirstChild()
			if line == nil || line.NextSibling() != nil || line.Lines().Len() != 1 {
				continue
			}
			if e, ok := parseLogEvent(strings.TrimSpace(string(line.Lines().Value(source)))); ok {
				day.events = append(day.events, e)
			}
		}
	}
	return days
}

func parseLogEvent(line string) (logEvent, bool) {
	m := logEntry.FindStringSubmatch(line)
	if m == nil {
		return logEvent{}, false
	}
	e := logEvent{kind: m[1]}
	var ok bool
	if e.path, ok = linkedPath(logName, m[2]+m[3]); !ok {
		return logEvent{}, false
	}
	second := m[4] + m[5]
	if (second != "") != (e.kind == eventMove) {
		return logEvent{}, false
	}
	if second != "" {
		e.from = e.path
		if e.path, ok = linkedPath(logName, second); !ok {
			return logEvent{}, false
		}
	}
	return e, true
}

// addToLog returns content with e as the last entry of date. It only inserts, so
// what is there stays byte for byte. An update right after an update of the same
// note that day adds nothing; every other event stays, so the entries still tell
// how the note got here.
func addToLog(content, date string, e logEvent) (string, error) {
	const space = " \t\r\n"
	eol := "\n"
	if strings.Contains(content, "\r\n") {
		eol = "\r\n"
	}
	bom, body := utils.SplitBOM(content)
	// The format gives a log no frontmatter, so this is a file of another kind.
	if first, _, _ := strings.Cut(body, "\n"); strings.TrimRight(first, "\r") == "---" {
		return "", errLogFormat
	}
	if strings.Trim(body, space) == "" {
		if body != "" && !strings.HasSuffix(body, "\n") {
			content += eol
		}
		content += strings.ReplaceAll(logHeader, "\n", eol)
	}
	days := readLog(content)
	at, entry := len(content), "- "+e.String()+eol
	// A merge can leave one day under two headings; the lower one is the later.
	today := -1
	var earlier []logEvent
	for i, day := range days {
		if day.date == date {
			today, earlier = i, append(earlier, day.events...)
		}
	}
	if today >= 0 {
		for _, old := range slices.Backward(earlier) {
			if old.path == e.path || old.from == e.path {
				if old == e && e.kind == eventUpdate {
					return content, nil
				}
				break
			}
		}
		// Below the last line with text; blank lines after it stay after the entry.
		section := content[:days[today].end]
		text := strings.TrimRight(section, space)
		at = len(section)
		if end := strings.IndexByte(section[len(text):], '\n'); end >= 0 {
			at = len(text) + end + 1
		}
		if strings.HasSuffix(text, date) {
			entry = eol + entry
		}
	} else {
		entry = "## " + date + eol + eol + entry
		if older := slices.IndexFunc(days, func(day logDay) bool { return day.date < date }); older >= 0 {
			at = days[older].start
			entry += eol
		}
		if text := strings.TrimRight(content[:at], space); at > len(bom) && strings.Count(content[len(text):at], "\n") < 2 {
			entry = eol + entry
		}
	}
	if at > len(bom) && content[at-1] != '\n' {
		entry = eol + entry
	}
	next := content[:at] + entry + content[at:]
	// An open code block or comment would swallow the entry.
	if !logged(days, readLog(next), today, date, e) {
		return "", errLogFormat
	}
	return next, nil
}

// logged reports whether after holds what before did, and e as the last entry of date.
func logged(before, after []logDay, today int, date string, e logEvent) bool {
	want := slices.Clone(before)
	if today < 0 {
		today = slices.IndexFunc(after, func(day logDay) bool { return day.date == date })
		if today < 0 || today > len(want) {
			return false
		}
		want = slices.Insert(want, today, logDay{date: date})
	}
	want[today].events = append(slices.Clone(want[today].events), e)
	return slices.EqualFunc(want, after, func(old, now logDay) bool {
		return old.date == now.date && slices.Equal(old.events, now.events)
	})
}

// LogFailure says why the log could not record a change that was saved. The code
// is empty for a reason only the system can name.
type LogFailure struct {
	LogError string `json:"log_error,omitempty"`
	LogCode  string `json:"log_code,omitempty"`
}

var logCodes = map[error]string{
	errLogIndex: "index", errLogConflict: "conflict", errLogKind: "kind",
	errLogFormat: "format", errLogFull: "full", errLogSecret: "secret", errLogExists: "exists", ErrConflict: "busy",
}

// LogCode names a reason why a log cannot be kept, if it is one of those known here.
func LogCode(err error) string {
	if errors.Is(err, ErrConflict) {
		return ""
	}
	return logFailure(err).LogCode
}

func logFailure(err error) LogFailure {
	if err == nil {
		return LogFailure{}
	}
	for known, code := range logCodes {
		if errors.Is(err, known) {
			return LogFailure{err.Error(), code}
		}
	}
	return LogFailure{LogError: err.Error()}
}

// logChange records an event of a saved note, in a folder whose index turns the
// log on. The caller holds the write lock. The note is already changed, so a
// failure is returned to show beside the result and undoes nothing.
func logChange(root string, e logEvent) LogFailure {
	lib, err := openLibrary(root)
	if !lib.log {
		if asked := askedForLog(root); asked != nil {
			return logFailure(errors.Join(asked, err))
		}
		return LogFailure{}
	}
	if lib.isLog(e.path) || lib.isLog(e.from) || lib.isIndex(e.path) || lib.skips(Note{Path: e.path}) == SkipIndex {
		return LogFailure{}
	}
	if holdsSecret(e.path) || holdsSecret(e.from) {
		return logFailure(errLogSecret)
	}
	// Another tool can add an entry of its own in between.
	for range 3 {
		if err = appendLog(root, e, time.Now()); !errors.Is(err, ErrConflict) {
			break
		}
	}
	return logFailure(err)
}

var logAsked = regexp.MustCompile(`(?m)^` + keyLog + `:[ \t]*["']?true\b`)

// askedForLog looks for the key in an index that cannot be read as one. A folder
// that never asked for a log hears nothing about it.
func askedForLog(root string) error {
	names, _ := rootFiles(root, indexName)
	for _, name := range names {
		if note, err := Read(root, name); err == nil && !note.broken {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, name))
		if err == nil && logAsked.Match(data) {
			return errLogIndex
		}
	}
	return nil
}

// trimLog removes old generated entries in batches. Mixed sections with
// comments, examples or handwritten text stay byte for byte intact.
func trimLog(content string) string {
	remaining := MaxNoteBytes / 4
	var cuts [][2]int
	days := readLog(content)
	slices.SortStableFunc(days, func(a, b logDay) int { return strings.Compare(a.date, b.date) })
	for _, day := range days {
		if remaining <= 0 {
			break
		}
		if len(day.events) == 0 {
			continue
		}
		header, body, _ := strings.Cut(content[day.start:day.end], "\n")
		if strings.TrimSuffix(header, "\r") != "## "+day.date {
			continue
		}
		// Dates run newest first but within a day the oldest entry comes first.
		start, cut, n := -1, 0, 0
		offset := day.end - len(body)
		for line := range strings.SplitAfterSeq(body, "\n") {
			offset += len(line)
			text := strings.TrimRight(line, "\r\n")
			if strings.TrimSpace(text) == "" {
				continue
			}
			if n >= len(day.events) || eventKinds[day.events[n].kind] == "" || text != "- "+day.events[n].String() {
				n = -1
				break
			}
			n++
			if start < 0 {
				start = offset - len(line)
			}
			if cut-start < remaining {
				cut = offset
			}
		}
		if n != len(day.events) {
			continue
		}
		if strings.TrimSpace(content[cut:day.end]) == "" {
			start, cut = day.start, day.end
		}
		remaining -= cut - start
		cuts = append(cuts, [2]int{start, cut})
	}
	var out strings.Builder
	pos := 0
	slices.SortFunc(cuts, func(a, b [2]int) int { return a[0] - b[0] })
	for _, cut := range cuts {
		out.WriteString(content[pos:cut[0]])
		pos = cut[1]
	}
	out.WriteString(content[pos:])
	return out.String()
}

func nextLog(content, date string, e logEvent) (string, bool, error) {
	next, err := addToLog(content, date, e)
	if err != nil || len(next) <= MaxNoteBytes {
		return next, false, err
	}
	next, err = addToLog(trimLog(content), date, e)
	if len(next) > MaxNoteBytes {
		return "", false, errLogFull
	}
	return next, true, err
}

// Only rotation needs a backup. Ordinary additions never displace history.
func appendLog(root string, e logEvent, now time.Time) error {
	name, err := logFile(root)
	if err != nil {
		return err
	}
	log, err := Read(root, name)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	content, rotate, err := nextLog(log.Content, now.Format(time.DateOnly), e)
	if err != nil || content == log.Content {
		return err
	}
	abs, err := notePath(root, name)
	if err != nil {
		return err
	}
	if rotate {
		if err := syncpkg.BackupContent(abs, []byte(log.Content), syncpkg.BackupReasonEdit); err != nil {
			return err
		}
		if _, err := syncpkg.VerifiedFileBackupID(abs, log.Version); err != nil {
			return err
		}
	}
	perm := os.FileMode(0644)
	if log.Version != "" {
		info, err := os.Stat(abs)
		if err != nil {
			return err
		}
		perm = info.Mode().Perm()
	}
	return publish(root, name, filepath.Dir(abs), content, log.Version, perm)
}

// logFile names the log at the root, as the disk spells it if it is there.
func logFile(root string) (string, error) {
	names, err := rootFiles(root, logName)
	switch {
	case err != nil:
		return "", err
	case len(names) > 1:
		return "", errLogConflict
	case len(names) == 0:
		return logName, nil
	}
	name := filepath.Join(root, names[0])
	if info, err := os.Lstat(name); err != nil {
		return "", err
	} else if !info.Mode().IsRegular() || utils.IsSymlinkOrJunction(name) {
		return "", errLogKind
	}
	return names[0], nil
}

// checkLog says whether the log of a folder could be turned on, before anything
// is written: only an index that declares the format makes a log.md history.
func checkLog(root string, lib library) error {
	if len(lib.indexes) > 1 {
		return ErrIndexConflict
	}
	for _, index := range lib.indexes {
		content, err := editMeta(index.Content, metaEdit{key: keyLog, value: "true"})
		if err == nil && len(content) > MaxNoteBytes {
			err = errNoteSize
		}
		if err != nil {
			return fmt.Errorf("%s: %w", index.Path, err)
		}
	}
	name, err := logFile(root)
	if err != nil {
		return err
	}
	log, err := Read(root, name)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if !lib.okf && !lib.logKey {
		return errLogExists
	}
	_, _, err = nextLog(log.Content, time.Now().Format(time.DateOnly), logEvent{kind: eventCreation, path: learnedName})
	return err
}
