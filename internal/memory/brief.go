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

type Briefing struct {
	Omitted   int    `json:"omitted"`
	Text      string `json:"text"`
	Truncated bool   `json:"truncated"`
}

// Brief packs whole entries in priority order. Pins must fit even when no
// space remains to display the optional omission notice.
func Brief(root, projectRoot, query string, budget int, handoffs bool) (Briefing, error) {
	if budget < 1 || budget > 20000 {
		return Briefing{}, errors.New("budget must be between 1 and 20000")
	}
	if handoffs && projectRoot == "" {
		return Briefing{}, errors.New("handoffs require project mode")
	}
	index, err := Read(root, "INDEX.md")
	if err != nil {
		return Briefing{}, err
	}
	var pins []string
	for _, section := range markdownSections(index.Content, 2) {
		if section.Level == 2 && section.Heading == "Pinned" && section.Body != "" {
			pins = append(pins, fmt.Sprintf("INDEX.md:%d Pinned\n%s", section.Start, section.Body))
		}
	}
	var text strings.Builder
	text.WriteString(strings.Join(pins, "\n"))
	size := utf8.RuneCountInString(text.String())
	if size > budget {
		return Briefing{}, &PinBudgetError{Chars: size}
	}
	budget -= size
	var b Briefing
	appendEntry := func(entry string) bool {
		if text.Len() != 0 {
			entry = "\n" + entry
		}
		size := utf8.RuneCountInString(entry)
		if size > budget {
			b.Omitted++
			return false
		}
		text.WriteString(entry)
		budget -= size
		return true
	}
	if handoffs {
		list, err := ListHandoffs(projectRoot)
		if err != nil {
			return Briefing{}, err
		}
		for _, task := range list.Active {
			appendEntry("Handoff: " + task.ID + " (" + task.Status + ")")
		}
	}
	included := map[string]bool{"INDEX.md": true}
	hits, catalog, err := searchCatalog(root, query, searchOptions{limit: DefaultRecallLimit, skipIndex: true})
	if err != nil {
		return Briefing{}, err
	}
	for _, hit := range hits {
		entry := fmt.Sprintf("%s:%d-%d %s\n%s", hit.Path, hit.Start, hit.End, hit.Heading, hit.Excerpt)
		if hit.Warning != "" {
			entry += "\nWarning: " + hit.Warning
		}
		if hit.Replaces != "" {
			entry += "\nReplaces: " + hit.Replaces
		}
		if appendEntry(strings.TrimSpace(entry)) {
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
		if !included[path] {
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
		appendEntry(entry)
	}
	b.Truncated = b.Omitted > 0
	if b.Truncated && budget >= 2 {
		appendEntry("…")
	}
	b.Text = text.String()
	return b, nil
}
