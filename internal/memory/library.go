package memory

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

var (
	// ErrNoIndex means the folder has no index to edit; notes work without one.
	ErrNoIndex = errors.New("this folder has no index.md")
	// ErrIndexConflict means two spellings of the index exist side by side.
	ErrIndexConflict = errors.New("a folder keeps one index, named index.md or INDEX.md; use the one already here, or merge the two into one first")
)

const (
	indexName   = "index.md"
	learnedName = "learned.md"
	logName     = "log.md"
)

// A new notebook declares the format, so its index and log are not notes.
const (
	indexBody  = "# Shared memory\n\nKeep durable notes in this folder. Link relevant notes here with standard Markdown links.\n\n## Notes\n\n- [Lessons learned](%s)\n"
	newIndex   = "---\nokf_version: \"0.3\"\n" + keyLog + ": true\n---\n\n" + indexBody
	lessons    = "# Lessons learned\n\nRecord durable lessons and verified solutions here. Your memory guidance says when to update these notes. Verify changeable claims before reusing them.\n\n## Lesson title\n\n- Date:\n- Context:\n- Conclusion:\n- Evidence:\n"
	newLessons = "---\ntype: lessons\n---\n\n" + lessons
)

func isStarter(rel, content string) bool {
	switch {
	case strings.EqualFold(rel, indexName):
		for _, name := range []string{"LEARNED.md", learnedName} {
			if content == strings.ReplaceAll(indexBody, "%s", name) || content == strings.ReplaceAll(newIndex, "%s", name) {
				return true
			}
		}
	case strings.EqualFold(rel, learnedName):
		return content == lessons || content == newLessons
	}
	return false
}

// rootFiles returns the names directly in a folder that spell name, in the case
// the disk holds. A disk that ignores case has at most one.
func rootFiles(root, name string) ([]string, error) {
	entries, err := os.ReadDir(root)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	var found []string
	for _, entry := range entries {
		if strings.EqualFold(entry.Name(), name) {
			found = append(found, entry.Name())
		}
	}
	return found, nil
}

// indexFile names the one index at the root.
func indexFile(root string) (string, error) {
	names, err := rootFiles(root, indexName)
	switch {
	case err != nil:
		return "", err
	case len(names) == 0:
		return "", ErrNoIndex
	case len(names) > 1:
		return "", ErrIndexConflict
	}
	return names[0], nil
}

// refuseSecondIndex keeps a new file from putting index.md beside INDEX.md. Below
// the root the name is only reserved in a folder that declares the format.
func refuseSecondIndex(root, rel string) error {
	dir, name := path.Split(rel)
	if !strings.EqualFold(name, indexName) {
		return nil
	}
	if dir != "" {
		if lib, err := openLibrary(root); err != nil || !lib.okf {
			return nil
		}
	}
	if names, err := rootFiles(filepath.Join(root, dir), indexName); err != nil || len(names) > 0 && !slices.Contains(names, name) {
		return errors.Join(err, ErrIndexConflict)
	}
	return nil
}

// refuseLogName keeps an ordinary note from taking the place of the log, where
// entries would be added to its text and searches would leave it out.
func refuseLogName(root, rel, content string) error {
	if lib, err := openLibrary(root); err != nil || !lib.isLog(rel) {
		return nil
	}
	for _, day := range readLog(content) {
		if len(day.events) > 0 {
			return nil
		}
	}
	return errLogName
}

// conflictedIndex returns both spellings when rel is one of two indexes in the
// same folder. Which one counts is the user's to say, so no repair edits either.
func conflictedIndex(root, rel string) []string {
	dir, name := path.Split(rel)
	if !strings.EqualFold(name, indexName) {
		return nil
	}
	names, _ := rootFiles(filepath.Join(root, dir), indexName)
	if len(names) < 2 {
		return nil
	}
	for i := range names {
		names[i] = dir + names[i]
	}
	return names
}

// RefuseRepair keeps a change Skillshare worked out away from an index that
// exists in two spellings. The user can still edit or delete either one.
func RefuseRepair(root, rel string) error {
	if _, err := notePath(root, rel); err != nil {
		return err
	}
	if conflictedIndex(root, rel) != nil {
		return ErrIndexConflict
	}
	return nil
}

// library is what the root index says about a folder, read once per request.
type library struct {
	// indexes holds the root index, or both spellings when they conflict.
	indexes []Note
	// okf is set when the index declares the format. Only then are the index,
	// the log and unfinished notes left out of a normal search.
	okf bool
	// log says Skillshare may record changes in log.md at the root.
	log bool
	// logKey says the index names the log at all, so it was on before.
	logKey bool
}

// openLibrary fails when an index exists but cannot be read, and not when there is none.
func openLibrary(root string) (library, error) {
	names, err := rootFiles(root, indexName)
	if err != nil {
		return library{}, err
	}
	var lib library
	for _, name := range names {
		note, err := Read(root, name)
		if err != nil {
			return library{}, err
		}
		lib.indexes = append(lib.indexes, note)
		if m := note.Metadata; m != nil {
			lib.okf, lib.log = lib.okf || m.formatVersion != "", lib.log || m.log == "true"
			lib.logKey = lib.logKey || m.log != ""
		}
	}
	return lib, nil
}

func (lib library) isIndex(rel string) bool {
	return slices.ContainsFunc(lib.indexes, func(n Note) bool { return n.Path == rel })
}

// isLog reports whether rel is the log Skillshare keeps. Any other log.md is the
// user's own, and only a declared format makes it history.
func (lib library) isLog(rel string) bool { return lib.log && strings.EqualFold(rel, logName) }

// Why a normal search leaves a note out, apart from being replaced or archived.
const (
	SkipIndex      = "index"
	SkipLog        = "log"
	SkipDraft      = "draft"
	SkipDeprecated = "deprecated"
	SkipStatus     = "status"
)

// skips returns why a folder that declares the format leaves n out. In any
// other folder a file name or a status of the user's own hides nothing.
func (lib library) skips(n Note) string {
	switch {
	case n.Invalid != "":
		return ""
	case lib.isLog(n.Path):
		return SkipLog
	case !lib.okf:
		return ""
	}
	switch name := path.Base(n.Path); {
	case strings.EqualFold(name, indexName):
		return SkipIndex
	case strings.EqualFold(name, logName):
		return SkipLog
	}
	if n.Metadata == nil {
		return ""
	}
	switch n.Metadata.Status {
	case "", StatusStable:
		return ""
	case StatusDraft:
		return SkipDraft
	case StatusDeprecated:
		if n.Metadata.supersededBy != "" || n.Archived != "" {
			return ""
		}
		return SkipDeprecated
	}
	return SkipStatus
}

// emptyFolder reports whether a folder holds no notes yet. One that cannot be
// read is not called empty.
func emptyFolder(root string) bool {
	empty := true
	err := walkNotes(root, func(string, fs.DirEntry) error { empty = false; return fs.SkipAll })
	return err == nil && empty
}

// startsEmpty reports whether Init starts the folder in full, with a log. A link
// or a folder named log.md is no note, and a log could not be kept there.
func startsEmpty(root string, logs []string) bool {
	return len(logs) == 0 && emptyFolder(root)
}

// Init adds a missing index and lessons file. Only an empty folder declares the
// format: in a folder that already holds notes, that would hide some of them.
// An empty folder also starts a log. Another keeps one once keepLog asks for it,
// which adds one key to the index and leaves the notes as they are.
func Init(root string, keepLog bool) error {
	indexes, err := rootFiles(root, indexName)
	if err != nil {
		return err
	}
	learned, err := rootFiles(root, learnedName)
	if err != nil {
		return err
	}
	for _, rel := range append(indexes, learned...) {
		if _, err := Read(root, rel); err != nil {
			return err
		}
	}
	lib, err := openLibrary(root)
	if err != nil {
		return err
	}
	logs, err := rootFiles(root, logName)
	if err != nil {
		return err
	}
	empty := startsEmpty(root, logs)
	keepLog = keepLog && !empty && !lib.log
	if keepLog {
		if err := checkLog(root, lib); err != nil {
			return err
		}
	}
	index, lesson, name := indexBody, lessons, learnedName
	if empty {
		index, lesson = newIndex, newLessons
	}
	if len(learned) > 0 {
		name = learned[0]
	}
	if len(indexes) == 0 {
		if _, err := Write(root, indexName, strings.ReplaceAll(index, "%s", name), ""); err != nil {
			return err
		}
	}
	if len(learned) == 0 {
		if _, err := Write(root, learnedName, lesson, ""); err != nil {
			return err
		}
	}
	if !keepLog {
		return nil
	}
	if name, err = indexFile(root); err != nil {
		return err
	}
	current, err := Read(root, name)
	if err != nil {
		return err
	}
	content, err := editMeta(current.Content, metaEdit{key: keyLog, value: "true"})
	if err != nil {
		return err
	}
	_, err = Write(root, name, content, current.Version)
	return err
}

// Ready reports whether a folder can be used as it is: it holds a note, and
// neither its index nor its lessons file is unreadable.
func Ready(notes []Note) bool {
	return len(notes) > 0 && !slices.ContainsFunc(notes, func(n Note) bool {
		return n.Invalid != "" && (strings.EqualFold(n.Path, indexName) || strings.EqualFold(n.Path, learnedName))
	})
}
