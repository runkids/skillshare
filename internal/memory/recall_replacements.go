package memory

import (
	"net/url"
	"path"
	"strings"
)

// ListWithReplacements resolves the full graph even when the dashboard
// filters the visible list. The legacy CLI list keeps its original shape.
func ListWithReplacements(root, query string) (visible, all []Note, err error) {
	if holdsSecret(query) {
		return nil, nil, ErrSecret
	}
	visible = []Note{}
	query = fold(strings.TrimSpace(query))
	// An index that cannot be read is reported beside the list.
	lib, _ := openLibrary(root)
	catalog, err := scanCatalog(root, lib, func(note Note) {
		note, ok := listingNote(note, query)
		if !ok {
			return
		}
		// The log names every note, so its text would match each search for a path.
		if lib.isLog(note.Path) {
			note.Content = ""
		}
		match := matchesNote(note, query)
		note.Content = ""
		note.Kept = archiveKept(lib, note.Path)
		all = append(all, note)
		if match {
			visible = append(visible, note)
		}
	}, nil)
	for i := range visible {
		visible[i].SupersededBy = catalog.targets[visible[i].Path]
	}
	sortNotes(visible)
	return visible, all, err
}

// A catalog holds only paths and replacement metadata. Search can reuse
// it while the files and library policy still agree.
type noteCatalog struct {
	readable map[string]string
	targets  map[string]string
	issues   map[string]string
	archived map[string]bool
	// skipped says why a folder that declares the format leaves a note out.
	skipped map[string]string
}

// A folder that cannot be read ends the scan, or is named in unreadable when the
// caller only looks for something.
func scanCatalog(root string, lib library, visit func(Note), unreadable *[]string) (noteCatalog, error) {
	return scanIndexed(root, lib, nil, visit, unreadable)
}

func scanIndexed(root string, lib library, idx *searchIndex, visit func(Note), unreadable *[]string) (noteCatalog, error) {
	if idx != nil && idx.warm {
		return idx.current.catalog, nil
	}
	skipped := map[string]string{}
	next := map[string]string{}
	issues := map[string]string{}
	archived := map[string]bool{}
	err := visitIndexed(root, unreadable, idx, func(note Note) {
		if visit != nil {
			visit(note)
		}
		if note.Sensitive {
			skipped[note.Path] = SkipSensitive
			return
		}
		if note.Archived != "" {
			archived[note.Path] = true
		}
		if reason := lib.skips(note); reason != "" {
			skipped[note.Path] = reason
		}
		if note.Invalid != "" || strings.TrimSpace(note.Content) == "" {
			return
		}
		rel := note.Path
		target, warning := replacementTarget(note)
		next[rel] = target
		if warning != "" {
			issues[rel] = warning
		}
	})
	if err != nil {
		return noteCatalog{}, err
	}

	valid := map[string]string{}
	for source, target := range next {
		if target == "" || issues[source] != "" || valid[source] != "" {
			continue
		}
		seen := map[string]bool{}
		current := source
		var warning string
		for {
			if _, exists := next[current]; !exists {
				warning = "replacement_missing"
				break
			}
			if seen[current] {
				warning = "replacement_cycle"
				break
			}
			if issues[current] != "" {
				warning = issues[current]
				break
			}
			if valid[current] != "" {
				current = valid[current]
				break
			}
			if next[current] == "" {
				switch skipped[current] {
				case SkipIndex, SkipLog:
					warning = "replacement_invalid"
				case SkipDraft, SkipStatus:
					// It cannot answer yet. Hiding the old note too would leave nothing.
					warning = "replacement_skipped"
				}
				break
			}
			seen[current] = true
			current = next[current]
		}
		for rel := range seen {
			if warning != "" {
				issues[rel] = warning
			} else {
				valid[rel] = current
			}
		}
	}
	return noteCatalog{readable: next, targets: valid, issues: issues, archived: archived, skipped: skipped}, nil
}

// replacementTarget resolves the superseded_by of a deprecated note: a path from
// the note, or from the notes folder when it starts with a slash.
func replacementTarget(note Note) (target, warning string) {
	m := note.Metadata
	if m == nil || m.Status != StatusDeprecated || m.supersededBy == "" {
		return "", ""
	}
	rel, ok := linkedPath(note.Path, m.supersededBy)
	if !ok || !strings.EqualFold(path.Ext(rel), ".md") {
		return "", "replacement_invalid"
	}
	return rel, ""
}

// linkedPath resolves a link written in the file from against the notes folder.
// It refuses other sites and paths that leave the folder.
func linkedPath(from, dest string) (string, bool) {
	u, err := url.Parse(dest)
	if err != nil || u.Scheme != "" || u.Host != "" || u.Path == "" || strings.ContainsAny(u.Path, "\\:") {
		return "", false
	}
	base := path.Dir(from)
	if strings.HasPrefix(u.Path, "/") {
		base = "."
	}
	rel := path.Join(base, strings.TrimPrefix(u.Path, "/"))
	return rel, rel != ".." && !strings.HasPrefix(rel, "../")
}

func (c noteCatalog) skipCounts() map[string]int {
	counts := map[string]int{}
	for _, reason := range c.skipped {
		counts[reason]++
	}
	return counts
}
