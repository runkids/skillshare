package memory

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"
)

var (
	ErrAlreadyArchived = errors.New("note is already archived")
	ErrNotArchived     = errors.New("note is not archived")
	ErrArchiveKept     = errors.New("INDEX.md and LEARNED.md cannot be archived; edit or supersede their entries instead")
)

// The marker is the first two lines of the file followed by a blank line or
// the end of the file. Anything else, a fenced example or a longer quote
// included, leaves the note current.
var archivePrefix = regexp.MustCompile(`^> Archived: (\d{4}-\d{2}-\d{2})\r?\n> Reason: ([^\r\n]+)(?:\r?\n\r?\n|\r?\n?$)`)

// archiveMarker returns the date, the reason and the length of the marker
// that starts content. The length is zero for a current note.
func archiveMarker(content string) (date, reason string, length int) {
	m := archivePrefix.FindStringSubmatch(content)
	if m == nil {
		return "", "", 0
	}
	return m[1], strings.TrimSpace(m[2]), len(m[0])
}

func archiveKept(rel string) bool {
	for _, starter := range starterNotes {
		if strings.EqualFold(rel, starter.path) {
			return true
		}
	}
	return false
}

// versioned reads the note a retirement change starts from.
func versioned(root, rel, version string) (Note, error) {
	if archiveKept(strings.TrimSpace(rel)) {
		return Note{}, ErrArchiveKept
	}
	note, err := Read(root, rel)
	if err != nil {
		return Note{}, err
	}
	if version == "" || note.Version != version {
		return Note{}, ErrConflict
	}
	return note, nil
}

// Archive marks a note as no longer applying. The body and path stay; only
// the marker is put in front, in the note's own line endings.
func Archive(root, rel, reason, version string, now time.Time) (Note, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" || strings.IndexFunc(reason, unicode.IsControl) >= 0 {
		return Note{}, errors.New("archive requires a single-line reason")
	}
	note, err := versioned(root, rel, version)
	if err != nil {
		return Note{}, err
	}
	if note.Archived != "" {
		return Note{}, ErrAlreadyArchived
	}
	eol := "\n"
	if strings.Contains(note.Content, "\r\n") {
		eol = "\r\n"
	}
	marker := fmt.Sprintf("> Archived: %s%s> Reason: %s%s%s", now.Format("2006-01-02"), eol, reason, eol, eol)
	return Write(root, rel, marker+note.Content, version)
}

// Restore removes the marker and nothing else.
func Restore(root, rel, version string) (Note, error) {
	note, err := versioned(root, rel, version)
	if err != nil {
		return Note{}, err
	}
	if note.Archived == "" {
		return Note{}, ErrNotArchived
	}
	return Write(root, rel, note.Content[note.marker:], version)
}
