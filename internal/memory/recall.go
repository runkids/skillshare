package memory

import (
	"cmp"
	"errors"
	"os"
	"slices"
	"strings"
	"unicode/utf8"
)

const DefaultRecallLimit = 5

type Hit struct {
	RelatedTo string `json:"related_to,omitempty"`
	Relation  string `json:"relation,omitempty"`
	Topic     string `json:"topic,omitempty"`
	Path      string `json:"path"`
	Heading   string `json:"heading"`
	Start     int    `json:"start"`
	End       int    `json:"end"`
	// Version is the file's, as show and write use it.
	Version string   `json:"version"`
	Excerpt string   `json:"excerpt"`
	Matched []string `json:"matched"`
	Partial bool     `json:"partial"`
	// Missing are the query's terms of which nothing was found here.
	Missing []string `json:"missing,omitempty"`
	// Where says which parts hold a term: heading, path, keywords (a tag
	// too), frontmatter, text or context (a heading above). With Via, they are the old note's.
	Where []string `json:"where,omitempty"`
	// Keywords are the matched terms found only in the section's `> Keywords:` hints
	// or in the title, description and tags of the frontmatter.
	Keywords []string `json:"keywords,omitempty"`
	Archived bool     `json:"archived,omitempty"`
	// Skipped says why a normal search leaves this note out.
	Skipped string `json:"skipped,omitempty"`
	// Status is the note's own status when it is not a current one and nothing else says so.
	Status   string `json:"status,omitempty"`
	Replaces string `json:"replaces,omitempty"`
	// Via is the superseded note that matched when this section itself does not.
	Via     string `json:"via,omitempty"`
	Warning string `json:"warning,omitempty"`
}

type rankedHit struct {
	Hit
	headingMatches, pathMatches int
	direct, whole, turn         int
}

const (
	inHeading  = "heading"
	inPath     = "path"
	inKeywords = "keywords"
	inAbout    = "frontmatter"
	inText     = "text"
	inContext  = "context"
)

func (h *rankedHit) foundIn(part string) {
	if !slices.Contains(h.Where, part) {
		h.Where = append(h.Where, part)
	}
}

// History selects notes a normal search leaves out. The kinds are independent:
// each can be searched without the others.
type History struct {
	Related              bool
	Superseded, Archived bool
	// Skipped includes the index, log, draft and deprecated notes of a folder
	// that declares the format.
	Skipped bool
}

// Why a search has no hits.
const (
	StateMissing = "missing"
	StateEmpty   = "empty"
	StateNoMatch = "no_match"
)

// Reasons for LeftOut beside the Skip ones.
const (
	LeftArchived   = "archived"
	LeftSuperseded = "superseded"
)

// Results are the hits, and what may hold more.
type Results struct {
	State string `json:"state,omitempty"`
	// Terms is the query as it was searched for.
	Terms []string `json:"terms"`
	Hits  []Hit    `json:"hits"`
	// Skipped counts all notes left out, by reason.
	Skipped map[string]int `json:"skipped,omitempty"`
	// LeftOut counts those that hold every term, by reason.
	LeftOut    map[string]int `json:"left_out,omitempty"`
	Unreadable []string       `json:"unreadable,omitempty"`
}

// order compares how well two sections answer. Equal ones are told apart by
// their place only.
func (a rankedHit) order(b rankedHit) int {
	return cmp.Or(
		cmp.Compare(b.direct, a.direct),
		cmp.Compare(len(b.Matched), len(a.Matched)),
		cmp.Compare(b.whole, a.whole),
		cmp.Compare(b.headingMatches, a.headingMatches),
		// A hint outranks prose. Sections without hints compare as before.
		cmp.Compare(len(b.Keywords), len(a.Keywords)),
		cmp.Compare(b.pathMatches, a.pathMatches),
	)
}

// rank sorts the best first. Where several sections answer equally well, each
// note gives one before any gives a second.
func rank(candidates []rankedHit) {
	slices.SortFunc(candidates, func(a, b rankedHit) int {
		return cmp.Or(a.order(b), cmp.Compare(a.Path, b.Path), cmp.Compare(a.Start, b.Start))
	})
	// Equal hits of the same file are adjacent. Number each run in place.
	rounds := false
	for i := range candidates {
		h := &candidates[i]
		h.turn = 0
		if i > 0 && candidates[i-1].Path == h.Path && candidates[i-1].order(*h) == 0 {
			h.turn = candidates[i-1].turn + 1
			rounds = true
		}
	}
	if rounds {
		slices.SortStableFunc(candidates, func(a, b rankedHit) int {
			return cmp.Or(a.order(b), cmp.Compare(a.turn, b.turn))
		})
	}
}

// Recall searches the selected directory directly, including edits made outside skillshare.
func Recall(root, query string, limit int, history History) (Results, error) {
	if holdsSecret(query) {
		return Results{}, ErrSecret
	}
	if limit < 1 || limit > 50 {
		return Results{}, errors.New("limit must be between 1 and 50")
	}
	task := parseTask(query)
	if len(task.terms) == 0 {
		return Results{}, errors.New("recall requires a search query")
	}
	idx := newSearchIndex(root, task)
	lib, err := idx.library()
	if err != nil {
		// Notes stay searchable without a readable index.
		lib = library{}
	}
	found, err := searchCatalog(idx, task, lib, searchOptions{limit: limit, related: history.Related, history: history.Superseded, archived: history.Archived, skipped: history.Skipped})
	if err != nil {
		return Results{}, err
	}
	results := Results{State: found.state, Terms: found.terms, Hits: found.hits, LeftOut: found.leftOut, Unreadable: found.unreadable}
	if !history.Skipped {
		results.Skipped = found.catalog.skipCounts()
	} else if count := found.catalog.skipCounts()[SkipSensitive]; count > 0 {
		results.Skipped = map[string]int{SkipSensitive: count}
	}
	return results, nil
}

type searchResult struct {
	hits       []Hit
	terms      []string
	catalog    noteCatalog
	state      string
	leftOut    map[string]int
	unreadable []string
}

type searchOptions struct {
	limit int
	// history shows superseded notes themselves; archived includes archived ones.
	history, archived, skipped, brief, related bool
}

// Briefing can request the link graph alone by omitting the query.
func searchCatalog(idx *searchIndex, task taskQuery, lib library, opts searchOptions) (searchResult, error) {
	root := idx.root
	result := searchResult{terms: task.terms, leftOut: map[string]int{}}
	var candidates []rankedHit
	leads := map[string]Hit{}
	total := 0 // files that say something: neither the log nor an untouched starter
	graph := make(linkGraph)
	catalog, err := scanIndexed(root, lib, idx, func(note Note) {
		if note.Invalid != "" {
			result.unreadable = append(result.unreadable, note.Path)
		}
	}, &result.unreadable)
	if err != nil {
		return searchResult{}, err
	}
	for i, path := range result.unreadable {
		result.unreadable[i] = Loggable(path)
	}
	result.catalog = catalog
	if len(task.terms) == 0 {
		idx.finish(catalog, result.unreadable)
		return result, nil
	}
	bounded := opts.history || len(catalog.targets) == 0
	for _, f := range idx.current.files {
		if catalog.skipped[f.doc.note.Path] == SkipSensitive {
			total++
			continue
		}
		doc := idx.resolve(f.doc)
		if doc == nil {
			result.unreadable = append(result.unreadable, f.doc.note.Path)
			continue
		}
		note := doc.note
		if !lib.isLog(note.Path) && !isStarter(note.Path, note.Content) {
			total++
		}
		skipped := lib.skips(note)
		left := ""
		if note.Archived != "" && !opts.archived {
			left = LeftArchived
		} else if skipped != "" && !opts.skipped {
			left = skipped
		} else if opts.brief && lib.isIndex(note.Path) {
			left = SkipIndex
		}
		if left != "" {
			if holdsAll(note, task.terms) {
				result.leftOut[left]++
			}
			continue
		}
		if opts.related && linkable(note.Path) {
			graph.connect(note.Path, doc.connections())
		}
		if !doc.matches(idx.probes) {
			continue
		}
		doc.prepare()
		path := fold(note.Path)
		sections, hints, offset := doc.sections, doc.hints, doc.offset
		start := len(candidates)
		var trail topicTrail
		for i, section := range sections {
			keywords := hints[section.Start]
			section.Start += offset
			section.End += offset
			hit := rankSection(note.Path, path, section, keywords, task, trail.next(section), i == 0, note.Metadata)
			hit.Archived, hit.Skipped, hit.Status, hit.Version = note.Archived != "", skipped, note.UnusualStatus(), note.Version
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
		// A completed file's turns cannot change when another file arrives.
		// Keep a bounded batch unless redirects may coalesce distinct hits.
		if bounded && len(candidates) >= 2*opts.limit {
			rank(candidates)
			clear(candidates[opts.limit:])
			candidates = candidates[:opts.limit]
		}
	}
	// A matching old note can point at a current note with no query terms.
	for _, c := range candidates {
		target := catalog.targets[c.Path]
		if target != "" && !opts.history {
			if _, ok := leads[target]; !ok {
				if hit, ok := idx.lead(target, catalog, opts); ok {
					leads[target] = hit
				}
			}
		}
	}
	result.hits = rankedResults(candidates, leads, catalog, opts, result.leftOut)
	if opts.related {
		result.hits = graph.expand(result.hits, idx, catalog, opts)
	}
	idx.finish(catalog, result.unreadable)
	switch {
	case len(result.hits) > 0:
	case total == 0 && len(result.unreadable) == 0:
		result.state = StateEmpty
		if _, err := os.Stat(root); os.IsNotExist(err) {
			result.state = StateMissing
		}
	default:
		result.state = StateNoMatch
	}
	return result, nil
}

// holdsAll reports whether a note that is left out would answer the whole query.
func holdsAll(note Note, terms []string) bool {
	text := fold(note.Path + "\n" + note.Content)
	return !slices.ContainsFunc(terms, func(term string) bool { return !strings.Contains(text, term) })
}

func rankSection(rel, path string, section passage, hints []string, task taskQuery, parents []string, first bool, meta *Meta) rankedHit {
	hit := rankedHit{Hit: Hit{Path: rel, Heading: section.Heading, Start: section.Start, End: section.End}}
	prose := section.Body
	heading, body := strings.ToLower(section.Heading), strings.ToLower(prose)
	// What the frontmatter says is about the whole note, so its first section answers for it.
	about := ""
	if first && meta != nil {
		hints, about = append(slices.Clone(hints), meta.hints...), meta.text
	}
	pos := -1
	match := func(term string) (found, whole bool) {
		part := func(name, text string) bool {
			at, word := find(text, term)
			if at < 0 {
				return false
			}
			hit.foundIn(name)
			found, whole = true, whole || word
			if name == inText && (pos < 0 || at < pos) {
				pos = at
			}
			return true
		}
		headed := part(inHeading, heading)
		if headed {
			hit.headingMatches++
		}
		if part(inPath, path) {
			hit.pathMatches++
		}
		part(inText, body)
		// A term counts once, in the best place that holds it.
		if !headed && slices.ContainsFunc(hints, func(hint string) bool { return part(inKeywords, hint) }) {
			hit.Keywords = append(hit.Keywords, term)
		}
		if !found {
			part(inAbout, about)
		}
		if found {
			hit.Matched = append(hit.Matched, term)
		}
		return found, whole
	}
	for _, term := range task.terms {
		if found, whole := match(term); found {
			hit.direct++
			if whole {
				hit.whole++
			}
		}
	}
	inPieces := map[string]bool{}
	if hit.direct < len(task.terms) && len(task.pairs)+len(task.runs) > 0 {
		all := strings.Join(append([]string{heading, path, body, about}, hints...), "\n")
		for _, word := range task.terms {
			if slices.Contains(hit.Matched, word) {
				continue
			}
			pieces := task.pairs[word]
			for _, run := range task.runs[word] {
				pieces = append(slices.Clip(pieces), run.in(all)...)
			}
			for _, piece := range pieces {
				if slices.Contains(hit.Matched, piece) {
					inPieces[word] = true
				} else if found, _ := match(piece); found {
					inPieces[word] = true
				}
			}
		}
	}
	// A parent can complete a local match, including a partial Han match.
	if len(hit.Matched) > 0 && len(task.terms) > 1 && hit.direct < len(task.terms) {
		context := parents
		if meta != nil {
			context = append(slices.Clone(parents), meta.hints...)
		}
		for _, parent := range context {
			lower := strings.ToLower(parent)
			for _, term := range task.terms {
				if slices.Contains(hit.Matched, term) {
					continue
				}
				if at, whole := find(lower, term); at >= 0 {
					hit.foundIn(inContext)
					hit.Matched = append(hit.Matched, term)
					hit.direct++
					if whole {
						hit.whole++
					}
				}
			}
		}
	}
	hit.Partial = hit.direct < len(task.terms)
	for _, term := range task.terms {
		if !slices.Contains(hit.Matched, term) && !inPieces[term] {
			hit.Missing = append(hit.Missing, term)
		}
	}
	if len(hit.Matched) > 0 {
		hit.Topic = taskTopic(rel, parents, section.Heading, hit.Matched)
		hit.Excerpt = recallExcerpt(prose, utf8.RuneCountInString(body[:max(0, pos)]))
	}

	return hit
}

// rankedResults adds to leftOut the superseded notes that match while their
// replacement cannot be shown.
func rankedResults(candidates []rankedHit, leads map[string]Hit, catalog noteCatalog, opts searchOptions, leftOut map[string]int) []Hit {
	rank(candidates)
	hits := []Hit{}
	// Prefer the best matching current section over the first section. Resolve
	// redirects before limiting results so a lower-ranked source still gets credit.
	replaces, hidden := map[string]string{}, map[string]bool{}
	if !opts.history && len(catalog.targets) != 0 {
		for i := len(candidates) - 1; i >= 0; i-- {
			hit := candidates[i].Hit
			leads[hit.Path] = hit
			target := catalog.targets[hit.Path]
			if target == "" {
				continue
			}
			replaces[target] = hit.Path
			if _, ok := leads[target]; !ok && !hit.Partial && !hidden[hit.Path] {
				hidden[hit.Path] = true
				leftOut[LeftSuperseded]++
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
			// A replacement that matches by itself says what it holds.
			if len(current.Matched) == 0 {
				current.Matched, current.Partial, current.Keywords, current.Missing, current.Where = hit.Matched, hit.Partial, hit.Keywords, hit.Missing, hit.Where
				current.Via = hit.Path
			}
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
	start := 0
	if pos > size/3 {
		start = max(0, min(pos-size/3, utf8.RuneCountInString(body)-size))
	}
	left, n := 0, 0
	for at := range body {
		if n == start {
			left = at
		}
		if n == start+size {
			return strings.TrimSpace(body[left:at])
		}
		n++
	}
	return strings.TrimSpace(body[left:])
}
