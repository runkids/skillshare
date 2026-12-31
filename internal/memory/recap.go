package memory

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"sort"
	"strings"
	"time"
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
	for i, change := range report.Changes {
		report.Changes[i].Path = Loggable(change.Path)
		if change.From != "" {
			report.Changes[i].From = Loggable(change.From)
		}
		report.Counts[change.Kind]++
	}
	for _, limit := range report.Limitations {
		for i, path := range limit.Paths {
			limit.Paths[i] = Loggable(path)
		}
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
