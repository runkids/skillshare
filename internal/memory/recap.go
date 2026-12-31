package memory

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"skillshare/internal/gitenv"
)

const (
	DefaultRecapDays = 7
	MaxRecapDays     = 365
)

// Recap modes. Git compares the notes with a commit, the log lists what Skillshare
// recorded, and file times only list what the file system says was modified.
const (
	RecapGit       = "git"
	RecapLog       = "log"
	RecapFileTimes = "file_times"
)

type RecapChange struct {
	Path string `json:"path"`
	// Kind is added, edited, superseded, archived, restored, removed or
	// uncommitted in git mode, and modified in file-time mode. Log mode has the
	// last recorded event, or moved; a note no entry names is modified.
	Kind string `json:"kind"`
	// From is where a moved note was before.
	From string `json:"from,omitempty"`
	// Events are the recorded ones in log mode, oldest first. They are what was
	// done, not the difference between two points in time.
	Events     []RecapEvent `json:"events,omitempty"`
	ModifiedAt string       `json:"modified_at,omitempty"`
}

type RecapEvent struct {
	Date string `json:"date"`
	Kind string `json:"kind"`
}

// RecapLimit names something the recap could not establish.
type RecapLimit struct {
	Code  string   `json:"code"`
	Paths []string `json:"paths,omitempty"`
}

// Text is the plain explanation the CLI prints.
func (l RecapLimit) Text() string {
	switch l.Code {
	case "file_times":
		return "No usable Git baseline, so this lists file modification times only. A checkout, copy or sync can change them. Added, removed, archived and restored notes are not counted."
	case "log":
		return "No usable Git baseline, so this lists what log.md recorded. A note it does not name is listed by the time its file was modified; nobody can say what changed or which tool did it."
	case "log_starts_in_period":
		return "The log starts inside the period, so it says nothing about the days before."
	case "log_empty":
		return "log.md holds no entries yet."
	case "log_unreadable":
		return "log.md could not be read."
	case "no_git":
		return "The notes are not in a Git repository."
	case "untracked_root":
		return "Git does not track any note in this folder."
	case "shallow_history":
		return "The Git history is shallow and does not reach the start of the period."
	case "partial_clone":
		return "The repository is a partial clone; reading its history could download objects, so it is not read."
	case "baseline_too_large":
		return "Some notes were too large at the baseline to compare and were left out."
	case "git_failed":
		return "Git history could not be read."
	case "history_starts_in_period":
		return "The Git history starts inside the period, so every committed note counts as added."
	case "uncommitted":
		return "Notes that were never committed are listed but not counted as added: Git cannot tell when they were created."
	case "unreadable":
		return "Some notes could not be read and were left out."
	}
	return l.Code
}

type RecapReport struct {
	Mode string `json:"mode"`
	Days int    `json:"days"`
	// Since is the start of the period.
	Since string `json:"since"`
	// Baseline is the commit the notes are compared with; empty when the
	// history starts inside the period or in file-time mode.
	Baseline     string `json:"baseline,omitempty"`
	BaselineDate string `json:"baseline_date,omitempty"`
	// Counts holds one entry per kind that occurred. Each note counts once.
	Counts      map[string]int `json:"counts"`
	Changes     []RecapChange  `json:"changes"`
	Limitations []RecapLimit   `json:"limitations"`
	// Suggestions are the current findings of Doctor.
	Suggestions []Finding `json:"suggestions"`
}

// Recap reports which notes changed in the last days. It never writes, and
// it carries paths, kinds and counts only, never note text.
func Recap(root, project string, days int, now time.Time) (RecapReport, error) {
	if days < 1 || days > MaxRecapDays {
		return RecapReport{}, fmt.Errorf("days must be between 1 and %d", MaxRecapDays)
	}
	cutoff := now.Add(-time.Duration(days) * 24 * time.Hour)
	report := RecapReport{Days: days, Since: cutoff.UTC().Format(time.RFC3339), Counts: map[string]int{}, Changes: []RecapChange{}, Limitations: []RecapLimit{}}
	lib, err := openLibrary(root)
	if err != nil {
		// Reported with the suggestions; the notes are still compared.
		lib = library{}
	}
	current := map[string]recapState{}
	var unreadable []string
	modified := map[string]time.Time{}
	err = walkNotes(root, func(rel string, entry fs.DirEntry) error {
		// The log changes with every note, so it would count each change twice.
		if lib.isLog(rel) {
			return nil
		}
		note, err := Read(root, rel)
		if err != nil {
			unreadable = append(unreadable, rel)
			return nil
		}
		current[rel] = recapStateOf(note)
		if info, err := entry.Info(); err == nil {
			modified[rel] = info.ModTime()
		}
		return nil
	})
	if err != nil {
		return RecapReport{}, err
	}
	base, reason := gitBaseline(root, cutoff)
	if reason != "" {
		report.Mode = RecapFileTimes
		named := map[string]bool{}
		problem := ""
		if lib.log {
			if report.Changes, named, problem = recapLog(root, cutoff.Format(time.DateOnly), modified); report.Changes != nil {
				report.Mode = RecapLog
			} else {
				report.Changes = []RecapChange{}
			}
		}
		for _, code := range []string{report.Mode, reason, problem} {
			if code != "" {
				report.Limitations = append(report.Limitations, RecapLimit{Code: code})
			}
		}
		for rel, at := range modified {
			if !at.Before(cutoff) && !named[rel] {
				report.Changes = append(report.Changes, RecapChange{Path: rel, Kind: "modified", ModifiedAt: at.UTC().Format(time.RFC3339)})
			}
		}
	} else {
		report.Mode, report.Baseline, report.BaselineDate = RecapGit, base.commit, base.date
		if base.commit == "" {
			report.Limitations = append(report.Limitations, RecapLimit{Code: "history_starts_in_period"})
		}
		var uncommitted []string
		for rel, note := range current {
			old, existed := base.notes[rel]
			kind := ""
			switch {
			case slices.Contains(base.oversize, rel):
				// Its earlier text was not read, so no change is claimed.
			case existed:
				kind = transition(old, note)
			case base.tracked[rel]:
				kind = "added"
			default:
				kind = "uncommitted"
				uncommitted = append(uncommitted, rel)
			}
			if kind != "" {
				report.Changes = append(report.Changes, RecapChange{Path: rel, Kind: kind})
			}
		}
		for rel := range base.notes {
			if _, ok := current[rel]; !ok && !slices.Contains(unreadable, rel) && !lib.isLog(rel) {
				report.Changes = append(report.Changes, RecapChange{Path: rel, Kind: "removed"})
			}
		}
		base.oversize = slices.DeleteFunc(base.oversize, lib.isLog)
		if len(base.oversize) > 0 {
			report.Limitations = append(report.Limitations, RecapLimit{Code: "baseline_too_large", Paths: base.oversize})
		}
		if len(uncommitted) > 0 {
			sort.Strings(uncommitted)
			report.Limitations = append(report.Limitations, RecapLimit{Code: "uncommitted", Paths: uncommitted})
		}
	}
	if len(unreadable) > 0 {
		sort.Strings(unreadable)
		report.Limitations = append(report.Limitations, RecapLimit{Code: "unreadable", Paths: unreadable})
	}
	// Two notes that had one path stay in the order of the log.
	sort.SliceStable(report.Changes, func(i, j int) bool { return report.Changes[i].Path < report.Changes[j].Path })
	for _, change := range report.Changes {
		report.Counts[change.Kind]++
	}
	if report.Suggestions, err = Doctor(root, project); err != nil {
		return RecapReport{}, err
	}
	return report, nil
}

// Each event by the kind a recap calls it, and back for a change made here.
var (
	eventKinds = map[string]string{
		eventCreation: "added", eventUpdate: "edited", eventDeprecation: "superseded", eventArchive: "archived",
		eventRestore: "restored", eventDeletion: "removed", eventMove: "moved",
	}
	logEvents = map[string]string{
		"edited": eventUpdate, "superseded": eventDeprecation, "archived": eventArchive, "restored": eventRestore,
	}
)

// recapLog lists the notes the log names since a day, each once, with what was
// recorded. A path is listed twice when another note took the place of a deleted
// one. The changes are nil when the log says nothing at all.
func recapLog(root, since string, modified map[string]time.Time) (changes []RecapChange, named map[string]bool, problem string) {
	name, err := logFile(root)
	if err != nil {
		return nil, nil, "log_unreadable"
	}
	log, err := Read(root, name)
	if err != nil && !os.IsNotExist(err) {
		return nil, nil, "log_unreadable"
	}
	days := readLog(log.Content)
	days = slices.DeleteFunc(days, func(day logDay) bool { return len(day.events) == 0 })
	if len(days) == 0 {
		return nil, nil, "log_empty"
	}
	slices.SortStableFunc(days, func(a, b logDay) int { return strings.Compare(a.date, b.date) })
	if days[0].date > since {
		problem = "log_starts_in_period"
	}
	// The notes recorded at each path, the one that is or was there last on top.
	at := map[string][]*RecapChange{}
	for _, day := range days {
		if day.date < since {
			continue
		}
		for _, e := range day.events {
			kind := eventKinds[e.kind]
			if kind == "" {
				continue
			}
			source := e.path
			if e.from != "" {
				source = e.from
			}
			var change *RecapChange
			if old := at[source]; len(old) > 0 {
				// A deleted note can only come back. Anything else is about another
				// note of that name, so the deletion stays an entry of its own.
				if top := old[len(old)-1]; top.Kind != "removed" || kind == "restored" || kind == "removed" {
					change, at[source] = top, old[:len(old)-1]
				}
			}
			if change == nil {
				change = &RecapChange{}
			}
			// A move takes along what was recorded of the note, and nothing else.
			at[e.path] = append(at[e.path], change)
			change.Path = e.path
			if e.from != "" && change.From == "" {
				change.From = e.from
			}
			if change.From == e.path {
				change.From = ""
			}
			// An edit or a move says less than what was recorded before it.
			if change.Kind == "" || change.Kind == "edited" || kind != "edited" && kind != "moved" {
				change.Kind = kind
			}
			change.Events = append(change.Events, RecapEvent{day.date, kind})
		}
	}
	changes, named = []RecapChange{}, map[string]bool{}
	for rel, notes := range at {
		for i, change := range notes {
			named[rel] = true
			// Back on the disk without an entry: only the file itself says so.
			if at, there := modified[rel]; there && change.Kind == "removed" && i == len(notes)-1 {
				change.Kind, change.ModifiedAt = "modified", at.UTC().Format(time.RFC3339)
			}
			changes = append(changes, *change)
		}
	}
	return changes, named, problem
}

// Keep only what is needed to compare a pair of notes. A checkout can
// change line endings without changing the advice.
type recapState struct {
	digest               [sha256.Size]byte
	archived, superseded bool
}

func recapSnapshot(rel, content string) recapState {
	note := Note{Path: rel, Content: content}
	note.readContent()
	return recapStateOf(note)
}

func recapStateOf(note Note) recapState {
	target, warning := replacementTarget(note)
	return recapState{
		digest:   sha256.Sum256([]byte(strings.ReplaceAll(note.Content, "\r\n", "\n"))),
		archived: note.Archived != "", superseded: target != "" || warning != "",
	}
}

func transition(before, after recapState) string {
	switch {
	case before.digest == after.digest:
		return ""
	case after.archived && !before.archived:
		return "archived"
	case before.archived && !after.archived:
		return "restored"
	case after.superseded && !before.superseded:
		return "superseded"
	}
	return "edited"
}

type recapBaseline struct {
	commit, date string
	// notes holds the scoped Markdown at the baseline, by path below the root.
	notes map[string]recapState
	// tracked names the scoped notes in HEAD.
	tracked map[string]bool
	// oversize names baseline notes too large to read; they are not compared.
	oversize []string
}

// gitBaseline reads the notes as committed at the cutoff. It uses object
// plumbing only (rev-parse, rev-list, ls-tree, cat-file): nothing touches the
// index or work tree, fetches, or runs a hook, filter, diff driver or text
// conversion. A partial clone is not read at all, since a missing object would
// be downloaded. A non-empty reason means there is no usable baseline.
func gitBaseline(root string, cutoff time.Time) (recapBaseline, string) {
	dir, err := filepath.EvalSymlinks(root)
	if err != nil {
		return recapBaseline{}, "no_git"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	git := func(stdin io.Reader, args ...string) ([]byte, error) {
		cmd := gitenv.CommandContext(ctx, append([]string{"-C", dir, "--literal-pathspecs", "--no-optional-locks"}, args...)...)
		// Belt and braces for Git 2.44 and later; older versions ignore it.
		cmd.Env = append(cmd.Env, "GIT_NO_LAZY_FETCH=1", "GIT_TERMINAL_PROMPT=0")
		cmd.Stdin = stdin
		return cmd.Output()
	}
	out, err := git(nil, "rev-parse", "--show-prefix", "--is-shallow-repository")
	if err != nil {
		return recapBaseline{}, "no_git"
	}
	lines := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	if len(lines) != 2 {
		return recapBaseline{}, "git_failed"
	}
	prefix, shallow := lines[0], lines[1] == "true"
	// Exit status 1 means no such setting; any match means objects may be missing.
	out, err = git(nil, "config", "--get-regexp", `^(extensions\.partialclone|remote\..*\.(promisor|partialclonefilter))$`)
	var exit *exec.ExitError
	if err == nil && len(bytes.TrimSpace(out)) > 0 {
		return recapBaseline{}, "partial_clone"
	}
	if err != nil && (!errors.As(err, &exit) || exit.ExitCode() != 1) {
		return recapBaseline{}, "git_failed"
	}
	if _, err := git(nil, "rev-parse", "--verify", "--quiet", "HEAD^{commit}"); err != nil {
		return recapBaseline{}, "untracked_root"
	}
	head, _, err := scopedBlobs(git, "HEAD", prefix)
	if err != nil {
		return recapBaseline{}, "git_failed"
	}
	// Prints "commit <id>" and the committer date, or nothing.
	out, err = git(nil, "rev-list", "-1", "--format=%cI", "--before="+strconv.FormatInt(cutoff.Unix(), 10), "HEAD")
	if err != nil {
		return recapBaseline{}, "git_failed"
	}
	base := recapBaseline{notes: map[string]recapState{}, tracked: map[string]bool{}}
	if fields := strings.Fields(string(out)); len(fields) == 3 {
		base.commit, base.date = fields[1], fields[2]
	}
	for rel := range head {
		base.tracked[rel] = true
	}
	if base.commit == "" {
		if shallow {
			return recapBaseline{}, "shallow_history"
		}
		if len(head) == 0 {
			return recapBaseline{}, "untracked_root"
		}
		return base, ""
	}
	old, oversize, err := scopedBlobs(git, base.commit, prefix)
	if err != nil {
		return recapBaseline{}, "git_failed"
	}
	if len(old) == 0 && len(oversize) == 0 && len(head) == 0 {
		return recapBaseline{}, "untracked_root"
	}
	base.oversize = oversize
	if base.notes, err = readBlobs(git, old); err != nil {
		return recapBaseline{}, "git_failed"
	}
	return base, ""
}

// scopedBlobs lists the notes below prefix in a commit, by path below it, with
// their blob IDs. It applies the rules of walkNotes: regular Markdown files
// outside hidden folders. A blob larger than a note may be is named in
// oversize instead, so it is never read into memory.
func scopedBlobs(git func(io.Reader, ...string) ([]byte, error), commit, prefix string) (blobs map[string]string, oversize []string, err error) {
	args := []string{"ls-tree", "-r", "-z", "-l", "--full-tree", commit}
	if prefix != "" {
		args = append(args, "--", strings.TrimSuffix(prefix, "/"))
	}
	out, err := git(nil, args...)
	if err != nil {
		return nil, nil, err
	}
	blobs = map[string]string{}
	for _, entry := range strings.Split(string(out), "\x00") {
		meta, name, ok := strings.Cut(entry, "\t")
		fields := strings.Fields(meta)
		if !ok || len(fields) != 4 || fields[1] != "blob" || fields[0] == "120000" || !strings.HasPrefix(name, prefix) {
			continue
		}
		rel := name[len(prefix):]
		if !strings.EqualFold(path.Ext(rel), ".md") || strings.HasPrefix(rel, ".") || strings.Contains(rel, "/.") {
			continue
		}
		if size, err := strconv.Atoi(fields[3]); err != nil || size > MaxNoteBytes {
			oversize = append(oversize, rel)
			continue
		}
		blobs[rel] = fields[2]
	}
	sort.Strings(oversize)
	return blobs, oversize, nil
}

// Limit each cat-file output to at most 32 notes, each at most MaxNoteBytes.
func readBlobs(git func(io.Reader, ...string) ([]byte, error), blobs map[string]string) (map[string]recapState, error) {
	paths := make([]string, 0, len(blobs))
	for rel := range blobs {
		paths = append(paths, rel)
	}
	notes := make(map[string]recapState, len(paths))
	for batch := range slices.Chunk(paths, 32) {
		var ids strings.Builder
		for _, rel := range batch {
			ids.WriteString(blobs[rel] + "\n")
		}
		out, err := git(strings.NewReader(ids.String()), "cat-file", "--batch")
		if err != nil {
			return nil, err
		}
		reader := bufio.NewReader(bytes.NewReader(out))
		for _, rel := range batch {
			header, err := reader.ReadString('\n')
			if err != nil {
				return nil, err
			}
			fields := strings.Fields(header)
			if len(fields) != 3 {
				return nil, errors.New("unexpected cat-file output")
			}
			size, err := strconv.Atoi(fields[2])
			if err != nil {
				return nil, err
			}
			data := make([]byte, size+1)
			if _, err := io.ReadFull(reader, data); err != nil {
				return nil, err
			}
			notes[rel] = recapSnapshot(rel, string(data[:size]))
		}
	}
	return notes, nil
}
