package memory

import (
	"io/fs"
	"sort"
	"strings"
	"time"
)

type Overview struct {
	Root        string `json:"root"`
	Count       int    `json:"count"`
	Initialized bool   `json:"initialized"`
	Notes       []Note `json:"notes"`
}

// Recent counts entries from metadata. It reads the index and the lessons file at
// the root, in every spelling found, and at most four candidates. A folder with
// notes needs neither.
func Recent(root string) (Overview, error) {
	return recent(root, Read)
}

func recent(root string, read func(string, string) (Note, error)) (Overview, error) {
	result := Overview{Root: root, Notes: []Note{}}
	starters := map[string]Note{}
	keepsLog := false
	readable := true
	var names []string
	for _, name := range []string{indexName, learnedName} {
		found, err := rootFiles(root, name)
		if err != nil {
			return result, err
		}
		names = append(names, found...)
	}
	for _, name := range names {
		note, err := read(root, name)
		readable = readable && err == nil
		if err == nil {
			note.Sensitive = sensitiveNote(note)
			note.Content = ""
			starters[name] = note
			keepsLog = keepsLog || note.Metadata != nil && note.Metadata.log == "true" && strings.EqualFold(name, indexName)
		}
	}
	type candidate struct {
		path     string
		modified time.Time
	}
	candidates := []candidate{}
	err := walkNotes(root, func(path string, entry fs.DirEntry) error {
		// Its own history changes with every note and is none itself.
		if keepsLog && strings.EqualFold(path, logName) {
			return nil
		}
		result.Count++
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() || info.Size() > MaxNoteBytes || starters[path].Starter {
			return nil
		}
		candidates = append(candidates, candidate{path, info.ModTime()})
		return nil
	})
	if err != nil {
		return result, err
	}
	result.Initialized = readable && result.Count > 0
	onlyStarters := result.Count > 0 && result.Count == len(starters)
	for _, note := range starters {
		onlyStarters = onlyStarters && note.Starter
	}
	if onlyStarters {
		for _, name := range names {
			result.Notes = append(result.Notes, starters[name])
		}
		return result, nil
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].modified.Equal(candidates[j].modified) {
			return candidates[i].path < candidates[j].path
		}
		return candidates[i].modified.After(candidates[j].modified)
	})
	if len(candidates) > 4 {
		candidates = candidates[:4]
	}
	for _, candidate := range candidates {
		note, cached := starters[candidate.path]
		if !cached {
			note, err = read(root, candidate.path)
			if err != nil {
				continue
			}
		}
		if !cached {
			note.Sensitive = sensitiveNote(note)
		}
		safe, ok := listingNote(note, "")
		if ok {
			safe.Content = ""
			result.Notes = append(result.Notes, safe)
		}
	}
	return result, nil
}
