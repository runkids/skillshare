package memory

import (
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"golang.org/x/text/unicode/norm"
)

// Only the last notebook is kept in RAM. A request builds its own view, so a
// removed or unreadable file never comes back through a previous search.
type searchIndex struct {
	root    string
	prior   *searchSnapshot
	current *searchSnapshot
	warm    bool
	probes  []signature
	filters map[string]signature
}

type searchSnapshot struct {
	root     string
	docs     map[string]*searchDocument
	bytes    int
	files    []fileCheck
	dirs     []fileCheck
	library  library
	catalog  noteCatalog
	complete bool
}

const maxSnapshotBytes = 32 << 20

var recentSearch atomic.Pointer[searchSnapshot]

type searchDocument struct {
	note     Note
	stamp    fileStamp
	filter   signature
	deferred bool
	parse    sync.Once
	linkOnce sync.Once
	offset   int
	sections []passage
	hints    map[int][]string
	links    map[string]bool
}

func newSearchIndex(root string, task taskQuery) *searchIndex {
	idx := &searchIndex{root: root, probes: querySignatures(task), current: &searchSnapshot{root: root, docs: map[string]*searchDocument{}, complete: true}}
	if prior := recentSearch.Load(); prior != nil && prior.root == root {
		idx.prior = prior
		if view := prior.refresh(); view != nil {
			idx.current = view
			idx.warm = true
		}
	}
	return idx
}

type fileStamp struct {
	dev, ino                         uint64
	size, ctime, cnano, mtime, mnano int64
}
type fileCheck struct {
	path  string
	stamp fileStamp
	doc   *searchDocument
}

func (idx *searchIndex) directory(dir string) {
	idx.current.dirs = append(idx.current.dirs, fileCheck{path: dir, stamp: stamp(dir)})
}

// Validate directories before trusting any saved path. For in-place edits,
// copy the view only on the first change. Rebuild the catalog if an edit
// affects visibility, replacement chains, or notebook configuration.
func (s *searchSnapshot) refresh() *searchSnapshot {
	if !s.complete || len(s.dirs) == 0 {
		return nil
	}
	resolved, err := filepath.EvalSymlinks(s.root)
	if err != nil || resolved != s.dirs[0].path {
		return nil
	}
	for _, dir := range s.dirs {
		if dir.stamp == (fileStamp{}) || stamp(dir.path) != dir.stamp {
			return nil
		}
	}
	view := s
	for i, file := range s.files {
		st := stamp(file.path)
		if st == (fileStamp{}) {
			return nil
		}
		if st == file.stamp {
			continue
		}
		old := file.doc.note
		if s.library.isIndex(old.Path) {
			return nil
		}
		n, err := Read(s.root, old.Path)
		if err != nil || old.Sensitive || sensitiveNote(n) || !sameCatalogEntry(s.library, old, n) {
			return nil
		}
		if view == s {
			copied := *s
			copied.files = slices.Clone(s.files)
			copied.docs = maps.Clone(s.docs)
			view = &copied
		}
		d := &searchDocument{note: n, stamp: st, filter: noteSignature(n)}
		view.files[i] = fileCheck{file.path, st, d}
		view.docs[n.Path] = d
		view.bytes += len(n.Content) - len(old.Content)
	}
	return view
}

func sameCatalogEntry(lib library, a, b Note) bool {
	at, aw := replacementTarget(a)
	bt, bw := replacementTarget(b)
	return at == bt && aw == bw && lib.skips(a) == lib.skips(b) &&
		(a.Archived == "") == (b.Archived == "") &&
		(strings.TrimSpace(a.Content) == "") == (strings.TrimSpace(b.Content) == "")
}

func (idx *searchIndex) library() (library, error) {
	if idx.warm {
		return idx.current.library, nil
	}
	lib, err := openLibrary(idx.root)
	if err != nil {
		idx.current.complete = false
	}
	for i, index := range lib.indexes {
		if sensitiveNote(index) {
			lib.indexes[i] = Note{Path: index.Path, Version: index.Version, Sensitive: true}
		}
	}
	idx.current.library = lib
	return lib, err
}

func (idx *searchIndex) read(root, rel string) (Note, error) {
	if idx == nil {
		return Read(root, rel)
	}
	var old *searchDocument
	if idx.prior != nil {
		old = idx.prior.docs[rel]
	}
	p := filepath.Join(root, rel)
	st := stamp(p)
	keep := func(d *searchDocument) Note {
		n := d.note
		idx.current.bytes += len(n.Content)
		if idx.current.bytes > maxSnapshotBytes || len(idx.current.files) >= maxSignatures {
			// Keep the catalog, but avoid retaining an entire large library.
			d = &searchDocument{note: Note{Path: rel, Version: n.Version, Sensitive: n.Sensitive}, deferred: true, filter: d.filter}
		}
		idx.current.docs[rel] = d
		idx.current.files = append(idx.current.files, fileCheck{p, st, d})
		return n
	}
	if old != nil && st != (fileStamp{}) && st == old.stamp {
		return keep(old), nil
	}
	note, err := Read(root, rel)
	if err != nil {
		return Note{}, err
	}
	if old != nil && old.note.Version == note.Version {
		return keep(old), nil
	}
	if sensitiveNote(note) {
		// Never retain the contents or generate a search signature for this file.
		return keep(&searchDocument{note: Note{Path: rel, Version: note.Version, Sensitive: true}, stamp: st}), nil
	}
	d := &searchDocument{note: note, stamp: st}
	if idx.filters == nil && idx.prior == nil {
		idx.filters = loadSignatures(root)
	}
	if filter, ok := idx.filters[note.Version]; ok {
		d.filter = filter
	} else {
		d.filter = noteSignature(note)
	}
	return keep(d), nil
}

func (idx *searchIndex) resolve(d *searchDocument) *searchDocument {
	if d == nil || !d.deferred {
		return d
	}
	n, err := Read(idx.root, d.note.Path)
	if err != nil || n.Version != d.note.Version {
		return nil
	}
	return &searchDocument{note: n, filter: d.filter}
}

func (d *searchDocument) prepare() {
	d.parse.Do(func() {
		n := d.note
		d.offset = n.bodyLine()
		d.sections, d.hints = splitSections(norm.NFC.String(n.body()), 6, true)
		if len(d.sections) == 0 && n.Metadata != nil {
			d.sections, d.offset = []passage{{Heading: n.Title, Start: 1, End: max(1, d.offset)}}, 0
		}
	})
}

func (d *searchDocument) connections() map[string]bool {
	d.linkOnce.Do(func() {
		if strings.Contains(d.note.body(), "[") {
			d.links = indexLinks(d.note).notes
		}
	})
	return d.links
}

func (idx *searchIndex) finish(c noteCatalog, unreadable []string) {
	snap := idx.current
	if idx.warm {
		if snap != idx.prior && snap.bytes <= maxSnapshotBytes {
			recentSearch.Store(snap)
		}
		return
	}
	snap.catalog = c
	if len(unreadable) > 0 {
		snap.complete = false
	}
	for _, index := range snap.library.indexes {
		if d := snap.docs[index.Path]; d == nil || d.note.Version != index.Version {
			snap.complete = false
		}
	}
	for _, d := range snap.docs {
		if strings.EqualFold(d.note.Path, indexName) && !snap.library.isIndex(d.note.Path) {
			snap.complete = false
		}
	}
	if len(snap.docs) >= 256 && (idx.prior == nil || !sameVersions(idx.prior.docs, snap.docs)) {
		saveSignatures(idx.root, idx.filters, snap.docs)
	}
	if snap.bytes <= maxSnapshotBytes && len(snap.docs) <= maxSignatures {
		recentSearch.Store(snap)
	}
}

func sameVersions(a, b map[string]*searchDocument) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func (idx *searchIndex) lead(rel string, c noteCatalog, o searchOptions) (Hit, bool) {
	if c.skipped[rel] == SkipSensitive {
		return Hit{}, false
	}
	d := idx.resolve(idx.current.docs[rel])
	if d == nil || c.archived[rel] && !o.archived || c.skipped[rel] != "" && !o.skipped {
		return Hit{}, false
	}
	d.prepare()
	if len(d.sections) == 0 {
		return Hit{}, false
	}
	n := d.note
	i := 0
	if o.related && len(d.sections) > 1 && d.sections[0].Body == "" {
		i = 1
	}
	part := d.sections[i]
	return Hit{Path: rel, Version: n.Version, Topic: taskTopic(rel, nil, part.Heading, nil), Heading: part.Heading, Start: part.Start + d.offset, End: part.End + d.offset, Excerpt: recallExcerpt(part.Body, 0), Skipped: c.skipped[rel], Archived: c.archived[rel], Status: n.UnusualStatus(), Warning: c.issues[rel]}, true
}

func linkable(rel string) bool {
	base := path.Base(rel)
	return !strings.EqualFold(base, indexName) && !strings.EqualFold(base, logName)
}
