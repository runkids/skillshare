package memory

import (
	"errors"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"
)

const DefaultRecallLimit = 5

type Hit struct {
	Path    string   `json:"path"`
	Heading string   `json:"heading"`
	Start   int      `json:"start"`
	End     int      `json:"end"`
	Excerpt string   `json:"excerpt"`
	Matched []string `json:"matched"`
	Partial bool     `json:"partial"`
	// Keywords are the matched terms found only in the section's `> Keywords:` hints.
	Keywords []string `json:"keywords,omitempty"`
	Archived bool     `json:"archived,omitempty"`
	Replaces string   `json:"replaces,omitempty"`
	Warning  string   `json:"warning,omitempty"`
}

type rankedHit struct {
	Hit
	headingMatches, pathMatches int
}

// History selects retired notes. The two kinds are independent: either can
// be searched without the other.
type History struct{ Superseded, Archived bool }

func (a rankedHit) before(b rankedHit) bool {
	if len(a.Matched) != len(b.Matched) {
		return len(a.Matched) > len(b.Matched)
	}
	if a.headingMatches != b.headingMatches {
		return a.headingMatches > b.headingMatches
	}
	// A hint outranks prose. Sections without hints compare as before.
	if len(a.Keywords) != len(b.Keywords) {
		return len(a.Keywords) > len(b.Keywords)
	}
	if a.pathMatches != b.pathMatches {
		return a.pathMatches > b.pathMatches
	}
	if a.Path != b.Path {
		return a.Path < b.Path
	}
	return a.Start < b.Start
}

// Recall searches the selected directory directly, including edits made outside skillshare.
func Recall(root, query string, limit int, history History) ([]Hit, error) {
	if limit < 1 || limit > 50 {
		return nil, errors.New("limit must be between 1 and 50")
	}
	if strings.TrimSpace(query) == "" {
		return nil, errors.New("recall requires a search query")
	}
	hits, _, err := searchCatalog(root, query, searchOptions{limit: limit, history: history.Superseded, archived: history.Archived})
	return hits, err
}

type searchOptions struct {
	limit int
	// history shows superseded notes themselves; archived includes archived ones.
	history, archived, skipIndex bool
}

// Briefing can request the link graph alone by omitting the query.
func searchCatalog(root, query string, opts searchOptions) ([]Hit, noteCatalog, error) {
	terms := []string{}
	seen := map[string]bool{}
	for _, term := range strings.Fields(strings.ToLower(query)) {
		if !seen[term] {
			terms = append(terms, term)
			seen[term] = true
		}
	}
	var candidates []rankedHit
	leads := map[string]Hit{}
	catalog, err := scanCatalog(root, func(note Note) {
		if len(terms) == 0 || note.Invalid != "" || (opts.skipIndex && note.Path == "INDEX.md") || (note.Archived != "" && !opts.archived) {
			return
		}
		path := strings.ToLower(note.Path)
		// Sections come from the body, so the marker is never an excerpt; their
		// lines still count from the top of the file.
		offset := strings.Count(note.Content[:note.marker], "\n")
		sections, hints := splitSections(note.body(), 6, true)
		for i, section := range sections {
			keywords := hints[section.Start]
			section.Start += offset
			section.End += offset
			hit := rankSection(note.Path, path, section, keywords, terms, i == 0)
			hit.Archived = note.Archived != ""
			if i == 0 {
				leads[note.Path] = hit.Hit
			}
			if len(hit.Matched) > 0 {
				candidates = append(candidates, hit)
			}
		}
	})
	if err != nil {
		return nil, noteCatalog{}, err
	}
	return rankedResults(candidates, leads, catalog, opts), catalog, nil
}

func rankSection(rel, path string, section passage, hints, terms []string, first bool) rankedHit {
	hit := rankedHit{Hit: Hit{Path: rel, Heading: section.Heading, Start: section.Start, End: section.End}}
	prose := section.Body
	heading, body := strings.ToLower(section.Heading), strings.ToLower(prose)
	pos := -1
	for _, term := range terms {
		inHeading, inPath := strings.Contains(heading, term), strings.Contains(path, term)
		if inHeading {
			hit.headingMatches++
		}
		if inPath {
			hit.pathMatches++
		}
		index := strings.Index(body, term)
		// A term counts once, in the best place that holds it.
		inHint := !inHeading && slices.ContainsFunc(hints, func(hint string) bool { return strings.Contains(hint, term) })
		if inHint {
			hit.Keywords = append(hit.Keywords, term)
		}
		if inHeading || inPath || inHint || index >= 0 {
			hit.Matched = append(hit.Matched, term)
		}
		if index >= 0 && (pos < 0 || index < pos) {
			pos = index
		}
	}
	if first || len(hit.Matched) > 0 {
		hit.Excerpt = recallExcerpt(prose, utf8.RuneCountInString(body[:max(0, pos)]))
	}

	hit.Partial = len(hit.Matched) < len(terms)
	return hit
}

func rankedResults(candidates []rankedHit, leads map[string]Hit, catalog noteCatalog, opts searchOptions) []Hit {
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].before(candidates[j]) })
	hits := []Hit{}
	// Prefer the best matching current section over the first section. Resolve
	// redirects before limiting results so a lower-ranked source still gets credit.
	replaces := map[string]string{}
	if !opts.history {
		for i := len(candidates) - 1; i >= 0; i-- {
			hit := candidates[i].Hit
			leads[hit.Path] = hit
			if target := catalog.targets[hit.Path]; target != "" {
				replaces[target] = hit.Path
			}
		}
	}
	for _, candidate := range candidates {
		hit := candidate.Hit
		hit.Warning = catalog.issues[hit.Path]
		if target := catalog.targets[hit.Path]; target != "" && !opts.history {
			current, ok := leads[target]
			if !ok {
				continue
			}
			current.Matched, current.Partial, current.Keywords = hit.Matched, hit.Partial, hit.Keywords
			hit = current
		}
		if source, ok := replaces[hit.Path]; ok && hit.Start == leads[hit.Path].Start {
			if source == "" {
				continue
			}
			hit.Replaces = source
			replaces[hit.Path] = ""
		}
		hits = append(hits, hit)
		if len(hits) == opts.limit {
			break
		}
	}
	return hits
}

func recallExcerpt(body string, pos int) string {
	const size = 240
	runes := []rune(body)
	start := max(0, min(pos-size/3, len(runes)-size))
	return strings.TrimSpace(string(runes[start:min(start+size, len(runes))]))
}
