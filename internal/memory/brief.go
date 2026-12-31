package memory

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"
)

const DefaultBriefBudget = 2000

type PinBudgetError struct {
	Chars int
	Index string
}

func (e *PinBudgetError) Error() string {
	return "pinned guidance exceeds budget; read " + e.Index + " or increase --budget"
}

type BriefOptions struct {
	Related, Compact bool
}

type BriefSection struct {
	RelatedTo string   `json:"related_to,omitempty"`
	Relation  string   `json:"relation,omitempty"`
	Topic     string   `json:"topic,omitempty"`
	Matched   []string `json:"matched,omitempty"`
	Version   string   `json:"version,omitempty"`
	Key       string   `json:"key"`
	Kind      string   `json:"kind"`
	Path      string   `json:"path"`
	Start     int      `json:"start"`
	End       int      `json:"end"`
	Heading   string   `json:"heading"`
	Chars     int      `json:"chars"`
	Included  bool     `json:"included"`
	Excluded  bool     `json:"excluded"`
}

type Briefing struct {
	// State says why no note answers the query: missing, empty or no_match.
	State      string `json:"state,omitempty"`
	Budget     int    `json:"budget"`
	Used       int    `json:"used"`
	Archived   int    `json:"archived"`
	Superseded int    `json:"superseded"`
	// Skipped counts notes left out for another reason, by reason.
	Skipped map[string]int `json:"skipped,omitempty"`
	// LeftOut counts the notes left out that hold every term of the query.
	LeftOut    map[string]int `json:"left_out,omitempty"`
	Unreadable []string       `json:"unreadable,omitempty"`
	Sections   []BriefSection `json:"sections"`
	Omitted    int            `json:"omitted"`
	Text       string         `json:"text"`
	Truncated  bool           `json:"truncated"`
}

// Brief packs whole entries in priority order. Pins must fit even when no
// space remains to display the optional omission notice.
func Brief(root, projectRoot, query string, budget int, handoffs bool, exclude ...string) (Briefing, error) {
	return TaskBrief(root, projectRoot, query, budget, handoffs, BriefOptions{}, exclude...)
}

// TaskBrief supports a compact agent response without changing dashboard previews.
func TaskBrief(root, projectRoot, query string, budget int, handoffs bool, opts BriefOptions, exclude ...string) (Briefing, error) {
	if holdsSecret(query) {
		return Briefing{}, ErrSecret
	}
	if budget < 1 || budget > 20000 {
		return Briefing{}, errors.New("budget must be between 1 and 20000")
	}

	task := parseTask(query)
	idx := newSearchIndex(root, task)
	lib, err := idx.library()
	if err != nil {
		return Briefing{}, err
	}
	excluded := make(map[string]bool, len(exclude))
	for _, key := range exclude {
		excluded[key] = true
	}
	b := Briefing{Budget: budget, Sections: []BriefSection{}}
	var text strings.Builder
	appendEntry := func(section BriefSection, entry string) bool {
		section.Key = fmt.Sprintf("%s:%d:%d:%s", section.Kind, section.Start, section.End, section.Path)
		section.Chars = utf8.RuneCountInString(entry)
		cost := section.Chars
		if text.Len() != 0 {
			cost++
		}
		switch {
		case section.Kind != "pinned" && excluded[section.Key]:
			section.Excluded = true
		case cost > budget && section.Kind != "pinned":
			b.Omitted++
		default:
			if text.Len() != 0 {
				text.WriteByte('\n')
			}
			text.WriteString(entry)
			budget -= cost
			section.Included = true
		}
		if !opts.Compact || section.Included {
			b.Sections = append(b.Sections, section)
		}
		return section.Included || section.Excluded
	}
	included := map[string]bool{}
	links := map[string]bool{}
	for _, index := range lib.indexes {
		if index.Sensitive {
			continue
		}
		included[index.Path] = true
		if !opts.Compact || strings.TrimSpace(query) == "" {
			for link := range indexLinks(index).notes {
				links[link] = true
			}
		}
		if !strings.Contains(index.body(), "Pinned") {
			continue
		}
		for _, section := range markdownSections(index.body(), 2) {
			if section.Level == 2 && section.Heading == "Pinned" && section.Body != "" {
				start, end := section.Start+index.bodyLine(), section.End+index.bodyLine()
				appendEntry(BriefSection{Kind: "pinned", Version: index.Version, Path: index.Path, Start: start, End: end, Heading: section.Heading}, fmt.Sprintf("%s:%d Pinned\n%s", index.Path, start, section.Body))
			}
		}
		if budget < 0 {
			return Briefing{}, &PinBudgetError{Chars: utf8.RuneCountInString(text.String()), Index: index.Path}
		}
	}
	if handoffs {
		tasks, err := listHandoffs(projectRoot, false, false)
		if err != nil {
			return Briefing{}, err
		}
		for _, task := range tasks.Active {
			if holdsSecret(task.ID) {
				continue
			}
			appendEntry(BriefSection{Kind: "handoff", Path: task.ID, Heading: task.ID}, "Handoff: "+task.ID+" ("+task.Status+")")
		}
	}
	found, err := searchCatalog(idx, task, lib, searchOptions{limit: DefaultRecallLimit, brief: true, related: opts.Related})
	if err != nil {
		return Briefing{}, err
	}
	hits, catalog := found.hits, found.catalog
	b.State, b.LeftOut, b.Unreadable = found.state, found.leftOut, found.unreadable
	b.Archived = len(catalog.archived)
	b.Superseded = len(catalog.targets)
	b.Skipped = catalog.skipCounts()
	for _, hit := range hits {
		entry := fmt.Sprintf("%s:%d-%d %s\n%s", hit.Path, hit.Start, hit.End, hit.Heading, hit.Excerpt)
		if hit.Status != "" {
			entry += "\nStatus: " + hit.Status
		}
		if hit.Warning != "" {
			entry += "\nWarning: " + hit.Warning
		}
		if hit.Replaces != "" {
			entry += "\nReplaces: " + hit.Replaces
		}
		if hit.Via != "" {
			entry += " (only that note matched)"
		}
		kind := "match"
		if hit.RelatedTo != "" {
			kind = "related"
			entry = fmt.Sprintf("Related to %s (%s)\n%s", hit.RelatedTo, hit.Relation, entry)
		}
		if appendEntry(BriefSection{Kind: kind, RelatedTo: hit.RelatedTo, Relation: hit.Relation, Topic: hit.Topic, Matched: hit.Matched, Version: hit.Version, Path: hit.Path, Start: hit.Start, End: hit.End, Heading: hit.Heading}, strings.TrimSpace(entry)) {
			included[hit.Path] = true
		}
	}
	paths := make([]string, 0, len(links))
	for path := range links {
		if _, ok := catalog.readable[path]; !ok {
			continue
		}
		if target := catalog.targets[path]; target != "" {
			path = target
		}
		// The index of a folder is still the way into it.
		if skip := catalog.skipped[path]; !included[path] && !catalog.archived[path] && (skip == "" || skip == SkipIndex) {
			paths = append(paths, path)
			included[path] = true
		}
	}
	sort.Strings(paths)
	for i, path := range paths {
		if opts.Compact && budget < 6 {
			b.Omitted += len(paths) - i
			break
		}
		entry := "- " + path
		if catalog.issues[path] != "" {
			entry += " (" + catalog.issues[path] + ")"
		}
		appendEntry(BriefSection{Kind: "index", Path: path, Heading: path}, entry)
	}
	b.Truncated = b.Omitted > 0
	if b.Truncated && budget >= 2 {
		if text.Len() != 0 {
			text.WriteByte('\n')
		}
		text.WriteString("…")
	}
	b.Text = text.String()
	b.Used = utf8.RuneCountInString(b.Text)
	return b, nil
}
