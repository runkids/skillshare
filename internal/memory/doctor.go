package memory

import (
	"crypto/sha256"
	"fmt"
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
	today := time.Now().Format(time.DateOnly)
	var reviews []Finding
	var watches []sourceWatch
	var watchList *[]sourceWatch
	if project != "" {
		watchList = &watches
	}
	catalog, err := scanCatalog(root, func(n Note) {
		if n.Invalid != "" && n.Path != "INDEX.md" {
			add("unreadable", n.Path, n.Invalid)
		}
		if n.Path == "INDEX.md" {
			if chars := utf8.RuneCountInString(n.Content); chars > indexLimit {
				f := add("large_index", n.Path, fmt.Sprintf("Index exceeds %d characters. Move longer entries to linked notes.", indexLimit))
				f.Chars, f.Limit = chars, indexLimit
			}
		}
		// An archived note is history: its text is not compared with current notes.
		var live []passage
		if n.Archived == "" {
			live = paragraphs(n, watchList)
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
		if f := dueReview(n, today); f != nil {
			reviews = append(reviews, *f)
		}
		n.Content = ""
		notes = append(notes, n)
	})
	if err != nil {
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
	index := InspectIndex(root, notes)
	if index.Error != "" {
		add("index_error", "INDEX.md", index.Error)
	}
	for _, path := range index.BrokenLinks {
		f := add("broken_link", "INDEX.md", "Restore "+path+" or update its link in INDEX.md.")
		f.Target = path
	}
	for _, path := range index.ArchivedLinks {
		f := add("archived_link", "INDEX.md", "INDEX.md links to archived note "+path+". Remove the link or restore the note.")
		f.Target = path
	}
	for _, path := range index.Unindexed {
		if catalog.targets[path] != "" {
			continue
		}
		add("unindexed", path, "Consider linking this note from INDEX.md.")
	}
	for _, n := range notes {
		if issue := catalog.issues[n.Path]; issue != "" {
			add("replacement", n.Path, issue+": check the Superseded by link.").Reason = issue
		}
	}
	for _, f := range reviews {
		if catalog.targets[f.Path] == "" {
			findings = append(findings, f)
		}
	}
	return append(findings, checkSources(project, watches, catalog)...), nil
}
