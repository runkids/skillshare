package memory

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"skillshare/internal/utils"
)

func walkNotes(root string, visit func(string, fs.DirEntry) error) error {
	return walkReadable(root, nil, nil, visit)
}

func walkReadable(root string, unreadable *[]string, idx *searchIndex, visit func(string, fs.DirEntry) error) error {
	walkRoot, err := filepath.EvalSymlinks(root)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return filepath.WalkDir(walkRoot, func(path string, entry fs.DirEntry, err error) error {
		if os.IsNotExist(err) && path == walkRoot {
			return nil
		}
		if err != nil {
			rel, relErr := filepath.Rel(walkRoot, path)
			if unreadable == nil || path == walkRoot || relErr != nil || !entry.IsDir() {
				return err
			}
			*unreadable = append(*unreadable, filepath.ToSlash(rel)+"/")
			return fs.SkipDir
		}
		if path == walkRoot {
			if idx != nil {
				idx.directory(path)
			}
			return nil
		}
		if strings.HasPrefix(entry.Name(), ".") {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if utils.IsSymlinkOrJunction(path) {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			if idx != nil {
				idx.directory(path)
			}
			return nil
		}
		if !strings.EqualFold(filepath.Ext(path), ".md") {
			return nil
		}
		rel, err := filepath.Rel(walkRoot, path)
		if err != nil {
			return err
		}
		return visit(filepath.ToSlash(rel), entry)
	})
}

func visitNotes(root string, unreadable *[]string, visit func(Note)) error {
	return visitIndexed(root, unreadable, nil, visit)
}

func visitIndexed(root string, unreadable *[]string, idx *searchIndex, visit func(Note)) error {
	return walkReadable(root, unreadable, idx, func(rel string, entry fs.DirEntry) error {
		note, err := idx.read(root, rel)
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			note = Note{Path: rel, Title: strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name())), Invalid: err.Error()}
		}
		if idx == nil || note.Invalid != "" {
			note.Sensitive = sensitiveNote(note)
		}
		visit(note)
		return nil
	})
}

func matchesNote(note Note, query string) bool {
	return query == "" || strings.Contains(fold(note.Path+"\n"+note.Content), query)
}

func sortNotes(notes []Note) {
	sort.Slice(notes, func(i, j int) bool { return notes[i].Path < notes[j].Path })
}

func List(root, query string) ([]Note, error) {
	if holdsSecret(query) {
		return nil, ErrSecret
	}
	notes := []Note{}
	query = fold(strings.TrimSpace(query))
	// An index that cannot be read is listed as such; it turns no log on.
	lib, _ := openLibrary(root)
	err := visitNotes(root, nil, func(note Note) {
		note, ok := listingNote(note, query)
		if !ok {
			return
		}
		// The log names every note, so its text would match each search for a path.
		if lib.isLog(note.Path) {
			note.Content = ""
		}
		if matchesNote(note, query) {
			note.Content = ""
			notes = append(notes, note)
		}
	})
	sortNotes(notes)
	return notes, err
}
