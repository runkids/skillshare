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
	Topic   string   `json:"topic,omitempty"`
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
	direct                      int
}

// History selects retired notes. The two kinds are independent: either can
// be searched without the other.
type History struct{ Superseded, Archived bool }

func (a rankedHit) before(b rankedHit) bool {
	if a.direct != b.direct {
		return a.direct > b.direct
	}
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
	history, archived, brief bool
}

// Briefing can request the link graph alone by omitting the query.
func searchCatalog(root, query string, opts searchOptions) ([]Hit, noteCatalog, error) {
	task := parseTask(query)
	var candidates []rankedHit
	leads := map[string]Hit{}
	catalog, err := scanCatalog(root, func(note Note) {
		if len(task.terms) == 0 || note.Invalid != "" || (opts.brief && note.Path == "INDEX.md") || (note.Archived != "" && !opts.archived) {
			return
		}
		path := strings.ToLower(note.Path)
		// Sections come from the body, so the marker is never an excerpt; their
		// lines still count from the top of the file.
		offset := strings.Count(note.Content[:note.marker], "\n")
		sections, hints := splitSections(note.body(), 6, true)
		start := len(candidates)
		var trail topicTrail
		for i, section := range sections {
			keywords := hints[section.Start]
			section.Start += offset
			section.End += offset
			hit := rankSection(note.Path, path, section, keywords, task, trail.next(section), i == 0)
			hit.Archived = note.Archived != ""
			if i == 0 {
				leads[note.Path] = hit.Hit
			}
			if len(hit.Matched) > 0 {
				candidates = append(candidates, hit)
			}
		}
		// When the task already gets a passage from this note, a bare
		// navigation heading should not consume another slot in the brief.
		if opts.brief && slices.ContainsFunc(candidates[start:], func(h rankedHit) bool { return h.Excerpt != "" }) {
			kept := slices.DeleteFunc(candidates[start:], func(h rankedHit) bool { return h.Excerpt == "" })
			candidates = candidates[:start+len(kept)]
		}
	})
	if err != nil {
		return nil, noteCatalog{}, err
	}
	return rankedResults(candidates, leads, catalog, opts), catalog, nil
}

func rankSection(rel, path string, section passage, hints []string, task taskQuery, parents []string, first bool) rankedHit {
	hit := rankedHit{Hit: Hit{Path: rel, Heading: section.Heading, Start: section.Start, End: section.End}}
	prose := section.Body
	heading, body := strings.ToLower(section.Heading), strings.ToLower(prose)
	pos := -1
	match := func(term string) bool {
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
		} else {
			return false
		}
		if index >= 0 && (pos < 0 || index < pos) {
			pos = index
		}
		return true
	}
	for _, term := range task.terms {
		if match(term) {
			hit.direct++
		}
	}
	if hit.direct < len(task.terms) && len(task.pairs) > 0 {
		for _, word := range task.terms {
			if slices.Contains(hit.Matched, word) {
				continue
			}
			for _, pair := range task.pairs[word] {
				if !slices.Contains(hit.Matched, pair) {
					match(pair)
				}
			}
		}
	}
	// A parent can complete a local match, including a partial Han match.
	if len(hit.Matched) > 0 && len(task.terms) > 1 && hit.direct < len(task.terms) {
		for _, parent := range parents {
			lower := strings.ToLower(parent)
			for _, term := range task.terms {
				if strings.Contains(lower, term) && !slices.Contains(hit.Matched, term) {
					hit.Matched = append(hit.Matched, term)
					hit.direct++
				}
			}
		}
	}
	hit.Partial = hit.direct < len(task.terms)
	if first || len(hit.Matched) > 0 {
		hit.Topic = taskTopic(rel, parents, section.Heading, hit.Matched)
		hit.Excerpt = recallExcerpt(prose, utf8.RuneCountInString(body[:max(0, pos)]))
	}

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
