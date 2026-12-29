package memory

import (
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

type passage struct {
	Level         int
	Heading, Body string
	Start, End    int
}

// markdownSections returns top-level sections with inclusive, one-based lines.
// Heading-like text inside fenced examples belongs to the surrounding section.
func markdownSections(content string, maxLevel int) []passage {
	source := []byte(content)
	doc := goldmark.DefaultParser().Parse(text.NewReader(source))
	lines := strings.Split(strings.TrimSuffix(content, "\n"), "\n")
	var sections []passage
	section := passage{Start: 1}
	body := 0
	finish := func(end int) {
		for end > body && strings.TrimSpace(lines[end-1]) == "" {
			end--
		}
		section.Body = strings.TrimSpace(strings.Join(lines[body:end], "\n"))
		section.End = end
		if section.Heading != "" || section.Body != "" {
			sections = append(sections, section)
		}
	}
	offset, line := 0, 0
	for node := doc.FirstChild(); node != nil; node = node.NextSibling() {
		h, ok := node.(*ast.Heading)
		if !ok || h.Level > maxLevel || h.Lines().Len() == 0 {
			continue
		}
		start := h.Lines().At(0).Start
		line += strings.Count(content[offset:start], "\n")
		offset = start
		finish(line)
		section = passage{Level: h.Level, Heading: strings.TrimSpace(string(h.Lines().Value(source))), Start: line + 1}
		body = line + h.Lines().Len()
		if !strings.HasPrefix(strings.TrimSpace(lines[line]), "#") {
			body++ // Setext underline
		}
	}
	finish(len(lines))
	return sections
}

// Parse actual Markdown paragraphs so unrelated lists and fenced examples
// cannot hide or manufacture duplicate prose.
func paragraphs(content string) []passage {
	source := []byte(content)
	doc := goldmark.DefaultParser().Parse(text.NewReader(source))
	var result []passage
	offset, line := 0, 1
	for node := doc.FirstChild(); node != nil; node = node.NextSibling() {
		if node.Kind() != ast.KindParagraph || node.Lines().Len() == 0 {
			continue
		}
		start := node.Lines().At(0).Start
		line += strings.Count(content[offset:start], "\n")
		offset = start
		result = append(result, passage{Body: string(node.Lines().Value(source)), Start: line, End: line + node.Lines().Len() - 1})
	}
	return result
}
