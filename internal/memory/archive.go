package memory

import (
	"errors"
	"path"
	"strings"
	"time"
	"unicode"
)

var (
	ErrAlreadyArchived = errors.New("note is already archived")
	ErrNotArchived     = errors.New("note is not archived")
	ErrArchiveKept     = errors.New("the index, the lessons file and log.md cannot be archived; edit their entries instead")
)

func archiveKept(lib library, rel string) bool {
	if strings.EqualFold(rel, indexName) || strings.EqualFold(rel, learnedName) {
		return true
	}
	name := path.Base(rel)
	return lib.isLog(rel) || lib.okf && (strings.EqualFold(name, indexName) || strings.EqualFold(name, logName))
}

// versioned reads the note a retirement change starts from.
func versioned(root, rel, version string) (Note, error) {
	lib, err := openLibrary(root)
	if err != nil {
		return Note{}, err
	}
	if archiveKept(lib, strings.TrimSpace(rel)) {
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

// Archive marks a note as no longer applying. Its text and path stay. An
// earlier status is kept as written, so Restore can put it back.
func Archive(root, rel, reason, version string, now time.Time) (Note, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" || strings.IndexFunc(reason, unicode.IsControl) >= 0 {
		return Note{}, errors.New("archive requires a single-line reason")
	}
	// Looked at as typed: YAML quotes can break a value up.
	if err := refuseSecret("", reason); err != nil {
		return Note{}, err
	}
	note, err := versioned(root, rel, version)
	if err != nil {
		return Note{}, err
	}
	if note.Archived != "" {
		return Note{}, ErrAlreadyArchived
	}
	status, had, ok := rawValue(note.Content, keyStatus)
	if !ok {
		return Note{}, ErrFrontmatter
	}
	edits := []metaEdit{
		{key: keyStatus, value: StatusDeprecated},
		{key: keyArchivedAt, value: quoted(now.Format(time.DateOnly))},
		{key: keyArchiveReason, value: quoted(reason)},
		{key: keyArchivedStatus, value: status, remove: !had},
	}
	content, err := editMeta(note.Content, edits...)
	if err != nil {
		return Note{}, err
	}
	return Write(root, rel, content, version)
}

// Restore removes what Archive added and nothing else. A note that is only
// deprecated was not archived here, so there is nothing to put back.
func Restore(root, rel, version string) (Note, error) {
	note, err := versioned(root, rel, version)
	if err != nil {
		return Note{}, err
	}
	if note.Archived == "" {
		return Note{}, ErrNotArchived
	}
	status, had, ok := rawValue(note.Content, keyArchivedStatus)
	if !ok {
		return Note{}, ErrFrontmatter
	}
	content, err := editMeta(note.Content,
		metaEdit{key: keyStatus, value: status, remove: !had},
		metaEdit{key: keyArchivedAt, remove: true},
		metaEdit{key: keyArchiveReason, remove: true},
		metaEdit{key: keyArchivedStatus, remove: true},
	)
	if err != nil {
		return Note{}, err
	}
	return Write(root, rel, content, version)
}
