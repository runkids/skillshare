package memory

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
	"maps"
	"skillshare/internal/audit"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

type Finding struct {
	Review    *ReviewDue        `json:"review,omitempty"`
	Locations []PassageLocation `json:"locations,omitempty"`
	Code      string            `json:"code"`
	Path      string            `json:"path"`
	Paths     []string          `json:"paths"`
	Detail    string            `json:"detail"`
	Start     int               `json:"start,omitempty"`
	End       int               `json:"end,omitempty"`
	Target    string            `json:"target,omitempty"`
	Reason    string            `json:"reason,omitempty"`
	Chars     int               `json:"chars,omitempty"`
	Limit     int               `json:"limit,omitempty"`
}

type PassageLocation struct {
	Path  string `json:"path"`
	Start int    `json:"start"`
	End   int    `json:"end"`
}

// Doctor retains fingerprints and locations, so the scan need not keep note bodies.
func Doctor(root, project string) ([]Finding, error) {
	findings := []Finding{}
	add := func(code, path, detail string) *Finding {
		findings = append(findings, Finding{Code: code, Path: path, Paths: []string{path}, Detail: detail})
		return &findings[len(findings)-1]
	}
	const indexLimit = 4000
	seen := map[[32]byte]PassageLocation{}
	groups := map[[32]byte]int{}
	var notes []Note
	now := time.Now()
	var reviews []Finding
	var watched []sourceWatch
	var scanErr error
	lib, err := openLibrary(root)
	if err != nil {
		// Reported with the index below; the notes are still checked.
		lib = library{}
	}
	isIndex := func(rel string) bool { return strings.EqualFold(rel, indexName) }
	catalog, err := scanCatalog(root, lib, func(n Note) {
		if n.Sensitive {
			add("sensitive_note", Loggable(n.Path), "Possible credential. Remove it before sharing this note.")
			if safe, ok := listingNote(n, ""); ok {
				notes = append(notes, safe)
			}
			return
		}
		// Searches leave an archived note out, so nobody is led to follow it.
		if n.Archived == "" {
			lines, err := audit.InjectedLines(n.Content)
			if err != nil {
				scanErr = err
			}
			for _, l := range lines {
				f := add("suspicious_note", n.Path, fmt.Sprintf("Line %d reads like an instruction planted for an agent (%s). Do not follow it. Check where it came from, then remove or reword it.", l.Line, l.Pattern))
				f.Start, f.End, f.Reason = l.Line, l.Line, l.Pattern
			}
		}
		if line := legacyReplacementLine(n); line > 0 {
			f := add("legacy_replacement", n.Path, "This old replacement quote has no effect. Verify its destination before migrating it to frontmatter.")
			f.Start, f.End = line, line
		}
		if n.Invalid != "" && !isIndex(n.Path) {
			add("unreadable", n.Path, n.Invalid)
		}
		for _, f := range metadataFindings(n, lib) {
			findings = append(findings, f)
		}
		if isIndex(n.Path) {
			if chars := utf8.RuneCountInString(n.Content); chars > indexLimit {
				f := add("large_index", n.Path, fmt.Sprintf("Index exceeds %d characters. Move longer entries to linked notes.", indexLimit))
				f.Chars, f.Limit = chars, indexLimit
			}
		}
		// An archived note is history: its text is not compared with current notes.
		// Nor is an index in two spellings: keeping one copy would edit it.
		conflicted := conflictedIndex(root, n.Path) != nil
		var live []passage
		if n.Archived == "" && !conflicted {
			live = paragraphs(n)
		}
		for _, sec := range live {
			body := strings.Join(strings.Fields(sec.Body), " ")
			if utf8.RuneCountInString(body) < 80 {
				continue
			}
			key := sha256.Sum256([]byte(body))
			first, found := seen[key]
			if !found {
				seen[key] = PassageLocation{n.Path, sec.Start, sec.End}
				continue
			}
			i, ok := groups[key]
			if !ok {
				i = len(findings)
				groups[key] = i
				f := add("duplicate", first.Path, fmt.Sprintf("Compare %s:%d", first.Path, first.Start))
				f.Start, f.End = first.Start, first.End
				f.Locations = []PassageLocation{first}
			}
			f := &findings[i]
			if f.Paths[len(f.Paths)-1] != n.Path {
				f.Paths = append(f.Paths, n.Path)
			}
			f.Locations = append(f.Locations, PassageLocation{n.Path, sec.Start, sec.End})
		}
		// A retired note that searches leave out has nothing to keep current.
		if lib.skips(n) != SkipDeprecated {
			if f := dueReview(n, now); f != nil && !conflicted {
				if archiveKept(lib, n.Path) {
					f.Detail = strings.TrimSuffix(f.Detail, ", or archive the note.") + "."
				}
				reviews = append(reviews, *f)
			}
			watched = append(watched, watches(n)...)
		}
		n.Content = ""
		notes = append(notes, n)
	}, nil)
	if err = errors.Join(err, scanErr); err != nil {
		return nil, err
	}
	for _, i := range groups {
		f := &findings[i]
		var detail strings.Builder
		detail.WriteString(f.Detail)
		for _, location := range f.Locations[1:] {
			fmt.Fprintf(&detail, " with %s:%d", location.Path, location.Start)
		}
		f.Detail = detail.String()
	}
	index, below := inspectIndex(root, notes)
	if index.Error != "" {
		add("index_error", index.Path, index.Error)
	}
	for _, at := range append([]folderIndex{{index.Path, index.BrokenLinks, index.ArchivedLinks, index.Conflict}}, below...) {
		if len(at.conflict) > 0 {
			add("index_conflict", at.path, "One folder has both "+strings.Join(at.conflict, " and ")+". Merge them into one; Skillshare changes neither.").Paths = at.conflict
		}
		for _, path := range at.broken {
			add("broken_link", at.path, "Restore "+path+" or update its link in "+at.path+".").Target = path
		}
		for _, path := range at.archived {
			add("archived_link", at.path, at.path+" links to archived note "+path+". Remove the link or restore the note.").Target = path
		}
	}
	for _, path := range index.Unindexed {
		if catalog.targets[path] != "" {
			continue
		}
		add("unindexed", path, "Consider linking this note from "+index.Path+".").Target = index.Path
	}
	for _, n := range notes {
		if issue := catalog.issues[n.Path]; issue != "" {
			// In a chain only the last link is wrong; mending it mends the ones before.
			if issue != "replacement_cycle" && catalog.issues[catalog.readable[n.Path]] != "" {
				continue
			}
			detail := issue + ": check superseded_by in the frontmatter."
			if issue == "replacement_skipped" {
				detail = issue + ": searches leave out the note that replaces it, so this one stays. Set the new note to status: stable when it is ready, or point superseded_by to another note."
			}
			add("replacement", n.Path, detail).Reason = issue
		}
	}
	// The last note of a chain can be retired itself. Then nothing in it is current.
	ends := map[string][]string{}
	for _, n := range notes {
		if end := catalog.targets[n.Path]; n.Archived == "" && catalog.skipped[end] == SkipDeprecated {
			ends[end] = append(ends[end], n.Path)
		}
	}
	for _, end := range slices.Sorted(maps.Keys(ends)) {
		advice := "Point its superseded_by to the current advice, or archive it if there is none."
		if archiveKept(lib, end) {
			advice = "Point its superseded_by to the current advice, or remove its status if it still applies."
		}
		f := add("replacement", end, "replacement_deprecated: "+strings.Join(ends[end], ", ")+" led here, but this note is deprecated too and names no newer one. "+advice)
		f.Paths, f.Reason = append(f.Paths, ends[end]...), "replacement_deprecated"
	}
	for _, f := range reviews {
		if catalog.targets[f.Path] == "" {
			findings = append(findings, f)
		}
	}
	return append(findings, checkSources(project, watched, catalog)...), nil
}

// metadataFindings reports frontmatter that does not say what its author meant.
func metadataFindings(n Note, lib library) []Finding {
	report := func(reason, value string, line int, detail string) Finding {
		return Finding{Code: "metadata", Path: n.Path, Paths: []string{n.Path}, Reason: reason, Target: value, Start: line, Detail: detail}
	}
	if n.broken {
		return []Finding{report("frontmatter_invalid", "", 1, "The frontmatter is not valid YAML, so it is read as text.")}
	}
	if n.Metadata == nil {
		return nil
	}
	var found []Finding
	for _, p := range n.Metadata.problems {
		found = append(found, report(p.reason, p.value, p.line, metadataDetail[p.reason]))
	}
	if lib.skips(n) == SkipStatus {
		found = append(found, report("status_unknown", n.Metadata.Status, 1, "Use draft, stable or deprecated. Search leaves this note out until then."))
	}
	return found
}

var metadataDetail = map[string]string{
	"stale_after_invalid":     "stale_after must be a date such as 2027-03-01. Nobody can tell when this note needs a review.",
	"review_interval_invalid": "The review interval must be a number of days such as 90d.",
	"watch_invalid":           "A watched file must be a path inside the project, such as README.md#Build.",
	"replacement_inactive":    "superseded_by only applies with status: deprecated. The note still counts as current.",
	"archive_inactive":        "The archive date only applies with status: deprecated. The note still counts as current.",
}

// legacyReplacementLine locates the former top-level marker for manual review.
// It never treats the quoted destination as a link to follow or a replacement.
func legacyReplacementLine(n Note) int {
	const prefix = "Superseded by ["
	body := n.body()
	if !strings.Contains(body, prefix) {
		return 0
	}
	src := []byte(body)
	doc := markdown.Parse(text.NewReader(src))
	for block := doc.FirstChild(); block != nil; block = block.NextSibling() {
		if block.Kind() != ast.KindBlockquote {
			continue
		}
		for p := block.FirstChild(); p != nil; p = p.NextSibling() {
			if p.Kind() != ast.KindParagraph {
				continue
			}
			for i := 0; i < p.Lines().Len(); i++ {
				segment := p.Lines().At(i)
				line := n.bodyLine() + 1 + strings.Count(body[:segment.Start], "\n")
				if line > 20 {
					return 0
				}
				value := strings.TrimSpace(string(segment.Value(src)))
				if strings.HasPrefix(value, prefix) && strings.Contains(value, "](") && strings.HasSuffix(value, ")") {
					return line
				}
			}
		}
	}
	return 0
}
