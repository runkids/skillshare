package memory

import (
	"errors"
	"net/url"
	"path"
	"sort"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

type IndexStatus struct {
	// Path is the index as the disk spells it; empty when there is none.
	Path        string   `json:"path"`
	Version     string   `json:"version"`
	Unindexed   []string `json:"unindexed"`
	BrokenLinks []string `json:"broken_links"`
	// ArchivedLinks are index links to archived notes, for the user to review.
	ArchivedLinks []string `json:"archived_links"`
	// Conflict holds both names when index.md and INDEX.md exist side by side.
	Conflict []string `json:"conflict,omitempty"`
	// Folders are the indexes below the root, in a folder that declares the format.
	// Elsewhere a file of that name can be an ordinary note.
	Folders []string `json:"folders,omitempty"`
	// Log says Skillshare records changes in log.md.
	Log bool `json:"log,omitempty"`
	// Declared says the index declares the Open Knowledge Format.
	Declared bool   `json:"declared,omitempty"`
	Error    string `json:"error,omitempty"`
}

type links struct {
	// notes are the linked Markdown files, and the possible index files of linked folders.
	notes map[string]bool
	// missing may be reported when absent. A link to a folder needs no index
	// there, and a path that starts with a slash may mean the disk.
	missing map[string]bool
}

// indexLinks resolves ordinary Markdown links from where the index stands,
// excluding examples in code blocks.
func indexLinks(index Note) links {
	found := links{map[string]bool{}, map[string]bool{}}
	doc := markdown.Parse(text.NewReader([]byte(index.body())))
	_ = ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		link, ok := node.(*ast.Link)
		if !entering || !ok {
			return ast.WalkContinue, nil
		}
		dest := string(link.Destination)
		rel, ok := linkedPath(index.Path, dest)
		switch {
		case !ok:
		case strings.EqualFold(path.Ext(rel), ".md"):
			found.notes[rel] = true
			if !strings.HasPrefix(dest, "/") {
				found.missing[rel] = true
			}
		case strings.HasSuffix(dest, "/"):
			for _, name := range []string{indexName, "INDEX.md"} {
				found.notes[path.Join(rel, name)] = true
			}
		}
		return ast.WalkContinue, nil
	})
	return found
}

// InspectIndex compares the notes with the index at the root and the ones in
// folders below it. A folder without an index needs none.
func InspectIndex(root string, notes []Note) IndexStatus {
	status, _ := inspectIndex(root, notes)
	return status
}

// folderIndex is what is wrong with the index of a folder below the root.
type folderIndex struct {
	path                       string
	broken, archived, conflict []string
}

// inspectIndex also returns the folder indexes that need attention. An index in
// two spellings gets no other advice: every repair would edit one of them.
func inspectIndex(root string, notes []Note) (IndexStatus, []folderIndex) {
	status := IndexStatus{Unindexed: []string{}, BrokenLinks: []string{}, ArchivedLinks: []string{}}
	lib, err := openLibrary(root)
	status.Conflict = conflictedIndex(root, indexName)
	if err != nil {
		status.Error = err.Error()
		if names, err := rootFiles(root, indexName); err == nil && len(names) > 0 {
			status.Path = names[0]
		}
	} else if len(lib.indexes) > 0 {
		status.Path, status.Version, status.Declared = lib.indexes[0].Path, lib.indexes[0].Version, lib.okf
		status.Log = lib.log
	}

	archived, present, linked := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, note := range notes {
		present[note.Path] = true
		archived[note.Path] = note.Archived != ""
	}
	// follow counts what an index lists and returns its links that lead nowhere
	// or to an archived note.
	follow := func(index Note) (broken, old []string) {
		if sensitiveNote(index) {
			return nil, nil
		}
		found := indexLinks(index)
		for rel := range found.notes {
			linked[rel] = true
			// Never suggested for the index; an existing link is the user's to review.
			if archived[rel] {
				old = append(old, rel)
			}
		}
		for rel := range found.missing {
			if !present[rel] && !holdsSecret(rel) {
				broken = append(broken, rel)
			}
		}
		sort.Strings(broken)
		sort.Strings(old)
		return broken, old
	}

	var below []folderIndex
	twice := map[string]bool{}
	for _, note := range notes {
		if !strings.Contains(note.Path, "/") || !strings.EqualFold(path.Base(note.Path), indexName) {
			continue
		}
		conflict := conflictedIndex(root, note.Path)
		if lib.okf && len(conflict) == 0 {
			status.Folders = append(status.Folders, note.Path)
		}
		// One of the two can be a link or a folder, which is no note, so the first one seen reports.
		if len(conflict) > 0 && !twice[conflict[0]] {
			below = append(below, folderIndex{path: note.Path, conflict: conflict})
		}
		for _, rel := range conflict {
			twice[rel] = true
		}
		if note.Invalid != "" {
			continue
		}
		index, err := Read(root, note.Path)
		if err != nil {
			continue
		}
		broken, old := follow(index)
		// Elsewhere a file of this name can be an ordinary note.
		if lib.okf && conflict == nil && len(broken)+len(old) > 0 {
			below = append(below, folderIndex{path: note.Path, broken: broken, archived: old})
		}
	}
	sort.Strings(status.Folders)
	sort.Slice(below, func(i, j int) bool { return below[i].path < below[j].path })
	if len(lib.indexes) != 1 || sensitiveNote(lib.indexes[0]) {
		return status, below
	}
	broken, old := follow(lib.indexes[0])
	status.BrokenLinks = append(status.BrokenLinks, broken...)
	status.ArchivedLinks = append(status.ArchivedLinks, old...)
	for _, note := range notes {
		// A log is history, and a retired note is not advice to lead anyone to.
		// Of two indexes, one goes once they are merged.
		if reason := lib.skips(note); reason == SkipLog || reason == SkipDeprecated || twice[note.Path] {
			continue
		}
		if !note.Sensitive && note.Archived == "" && !lib.isIndex(note.Path) && note.Invalid == "" && !linked[note.Path] {
			status.Unindexed = append(status.Unindexed, note.Path)
		}
	}
	sort.Strings(status.Unindexed)
	return status, below
}

// LinkFromIndex appends one explicit link without interpreting user-owned sections.
func LinkFromIndex(root, rel, version, token string) (Note, error) {
	// Archiving a note does not change the index version. Recheck both
	// files under the same lock used by Archive before publishing the link.
	lock, err := lockWrites()
	if err != nil {
		return Note{}, err
	}
	defer lock.Close()
	plan, err := PlanIndexLink(root, rel, version, token)
	if err != nil {
		return Note{}, err
	}
	return writeLocked(root, plan.Path, plan.After, version)
}

type IndexLink struct {
	Path   string `json:"path"`
	Before string `json:"before"`
	After  string `json:"after"`
	Token  string `json:"token"`
}

func PlanIndexLink(root, rel, version, token string) (IndexLink, error) {
	plan, err := planIndexLink(root, rel, version)
	if err == nil && token != "" && token != plan.Token {
		return IndexLink{}, ErrConflict
	}
	return plan, err
}

func planIndexLink(root, rel, version string) (IndexLink, error) {
	note, err := Read(root, rel)
	if err != nil {
		return IndexLink{}, err
	}
	if sensitiveNote(note) {
		return IndexLink{}, ErrSecret
	}
	if note.Archived != "" {
		return IndexLink{}, ErrAlreadyArchived
	}
	name, err := indexFile(root)
	if err != nil {
		return IndexLink{}, err
	}
	index, err := Read(root, name)
	if err != nil {
		return IndexLink{}, err
	}
	if sensitiveNote(index) {
		return IndexLink{}, ErrSecret
	}
	if version == "" || index.Version != version {
		return IndexLink{}, ErrConflict
	}
	if indexLinks(index).notes[rel] {
		return IndexLink{name, index.Content, index.Content, bodyHash(index.Content)}, nil
	}
	title := strings.NewReplacer("\\", "\\\\", "[", "\\[", "]", "\\]", "\n", " ", "\r", " ").Replace(note.Title)
	dest := (&url.URL{Path: rel}).EscapedPath()
	content := index.Content
	if !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	content += "\n- [" + title + "](<" + dest + ">)\n"
	if len(content) > MaxNoteBytes {
		return IndexLink{}, errors.New("note must be UTF-8 text of at most 1 MiB")
	}
	return IndexLink{name, index.Content, content, bodyHash(content)}, nil
}
