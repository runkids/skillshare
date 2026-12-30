package memory

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"
)

const DefaultBriefBudget = 2000

type PinBudgetError struct{ Chars int }

func (*PinBudgetError) Error() string {
	return "pinned guidance exceeds budget; read INDEX.md or increase --budget"
}

type BriefSection struct {
	Topic    string   `json:"topic,omitempty"`
	Matched  []string `json:"matched,omitempty"`
	Key      string   `json:"key"`
	Kind     string   `json:"kind"`
	Path     string   `json:"path"`
	Start    int      `json:"start"`
	End      int      `json:"end"`
	Heading  string   `json:"heading"`
	Chars    int      `json:"chars"`
	Included bool     `json:"included"`
	Excluded bool     `json:"excluded"`
}

type Briefing struct {
	Budget     int            `json:"budget"`
	Used       int            `json:"used"`
	Archived   int            `json:"archived"`
	Superseded int            `json:"superseded"`
	Sections   []BriefSection `json:"sections"`
	Omitted    int            `json:"omitted"`
	Text       string         `json:"text"`
	Truncated  bool           `json:"truncated"`
}

// Brief packs whole entries in priority order. Pins must fit even when no
// space remains to display the optional omission notice.
func Brief(root, projectRoot, query string, budget int, handoffs bool, exclude ...string) (Briefing, error) {
	if budget < 1 || budget > 20000 {
		return Briefing{}, errors.New("budget must be between 1 and 20000")
	}

	index, err := Read(root, "INDEX.md")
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
		b.Sections = append(b.Sections, section)
		return section.Included || section.Excluded
	}
	for _, section := range markdownSections(index.Content, 2) {
		if section.Level == 2 && section.Heading == "Pinned" && section.Body != "" {
			appendEntry(BriefSection{Kind: "pinned", Path: "INDEX.md", Start: section.Start, End: section.End, Heading: section.Heading}, fmt.Sprintf("INDEX.md:%d Pinned\n%s", section.Start, section.Body))
		}
	}
	if budget < 0 {
		return Briefing{}, &PinBudgetError{Chars: utf8.RuneCountInString(text.String())}
	}
	if handoffs {
		tasks, err := listHandoffs(projectRoot, false, false)
		if err != nil {
			return Briefing{}, err
		}
		for _, task := range tasks.Active {
			appendEntry(BriefSection{Kind: "handoff", Path: task.ID, Heading: task.ID}, "Handoff: "+task.ID+" ("+task.Status+")")
		}
	}
	included := map[string]bool{"INDEX.md": true}
	hits, catalog, err := searchCatalog(root, query, searchOptions{limit: DefaultRecallLimit, brief: true})
	if err != nil {
		return Briefing{}, err
	}
	b.Archived = len(catalog.archived)
	b.Superseded = len(catalog.targets)
	for _, hit := range hits {
		entry := fmt.Sprintf("%s:%d-%d %s\n%s", hit.Path, hit.Start, hit.End, hit.Heading, hit.Excerpt)
		if hit.Warning != "" {
			entry += "\nWarning: " + hit.Warning
		}
		if hit.Replaces != "" {
			entry += "\nReplaces: " + hit.Replaces
		}
		if appendEntry(BriefSection{Kind: "match", Topic: hit.Topic, Matched: hit.Matched, Path: hit.Path, Start: hit.Start, End: hit.End, Heading: hit.Heading}, strings.TrimSpace(entry)) {
			included[hit.Path] = true
		}
	}
	links := indexLinks(index.Content)
	paths := make([]string, 0, len(links))
	for path := range links {
		if _, ok := catalog.readable[path]; !ok {
			continue
		}
		if target := catalog.targets[path]; target != "" {
			path = target
		}
		if !included[path] && !catalog.archived[path] {
			paths = append(paths, path)
			included[path] = true
		}
	}
	sort.Strings(paths)
	for _, path := range paths {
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
