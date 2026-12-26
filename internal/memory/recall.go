package memory

import (
	"errors"
	"sort"
	"strings"
	"unicode/utf8"
)

const DefaultRecallLimit = 5

type Hit struct {
	Path     string   `json:"path"`
	Heading  string   `json:"heading"`
	Start    int      `json:"start"`
	End      int      `json:"end"`
	Excerpt  string   `json:"excerpt"`
	Matched  []string `json:"matched"`
	Partial  bool     `json:"partial"`
	Replaces string   `json:"replaces,omitempty"`
	Warning  string   `json:"warning,omitempty"`
}

type rankedHit struct {
	Hit
	headingMatches, pathMatches int
}

func (a rankedHit) before(b rankedHit) bool {
	if len(a.Matched) != len(b.Matched) {
		return len(a.Matched) > len(b.Matched)
	}
	if a.headingMatches != b.headingMatches {
		return a.headingMatches > b.headingMatches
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
func Recall(root, query string, limit int, includeSuperseded bool) ([]Hit, error) {
	if limit < 1 || limit > 50 {
		return nil, errors.New("limit must be between 1 and 50")
	}
	if strings.TrimSpace(query) == "" {
		return nil, errors.New("recall requires a search query")
	}
	hits, _, err := searchCatalog(root, query, searchOptions{limit: limit, history: includeSuperseded})
	return hits, err
}

type searchOptions struct {
	limit              int
	history, skipIndex bool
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
		if len(terms) == 0 || note.Invalid != "" || (opts.skipIndex && note.Path == "INDEX.md") {
			return
		}
		path := strings.ToLower(note.Path)
		for i, section := range markdownSections(note.Content, 6) {
			hit := rankSection(note.Path, path, section, terms, i == 0)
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

func rankSection(rel, path string, section passage, terms []string, first bool) rankedHit {
	hit := rankedHit{Hit: Hit{Path: rel, Heading: section.Heading, Start: section.Start, End: section.End}}
	heading, body := strings.ToLower(section.Heading), strings.ToLower(section.Body)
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
		if inHeading || inPath || index >= 0 {
			hit.Matched = append(hit.Matched, term)
		}
		if index >= 0 && (pos < 0 || index < pos) {
			pos = index
		}
	}
	if first || len(hit.Matched) > 0 {
		hit.Excerpt = recallExcerpt(section.Body, utf8.RuneCountInString(body[:max(0, pos)]))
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
			current.Matched, current.Partial = hit.Matched, hit.Partial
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
