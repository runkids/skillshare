package memory

import (
	"slices"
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
	sections, _ := splitSections(content, maxLevel, false)
	return sections
}

// Search reads keyword quotes from the same tree as headings. Brief's pinned
// section instead keeps the original Markdown, including any quote lines.
func splitSections(content string, maxLevel int, search bool) ([]passage, map[int][]string) {
	hints := map[int][]string{}
	var omit []int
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
		kept := lines[body:end]
		if len(omit) > 0 {
			kept = nil
			from := body
			for _, at := range omit {
				kept = append(kept, lines[from:at]...)
				from = at + 1
			}
			kept = append(kept, lines[from:end]...)
			omit = nil
		}
		section.Body = strings.TrimSpace(strings.Join(kept, "\n"))
		section.End = end
		if section.Heading != "" || section.Body != "" || len(hints[section.Start]) > 0 {
			sections = append(sections, section)
		}
	}
	offset, line := 0, 0
	for node := doc.FirstChild(); node != nil; node = node.NextSibling() {
		if search && node.Kind() == ast.KindBlockquote {
			for p := node.FirstChild(); p != nil; p = p.NextSibling() {
				if p.Kind() != ast.KindParagraph {
					continue
				}
				for i := 0; i < p.Lines().Len(); i++ {
					seg := p.Lines().At(i)
					raw := string(seg.Value(source))
					value, ok := strings.CutPrefix(strings.TrimSpace(raw), "Keywords:")
					watch := watchTarget(content, seg.Start, raw) != ""
					review := i+1 < p.Lines().Len() && reviewAt(content, seg.Start-2) != nil
					if !ok && !review && !watch {
						continue
					}
					line += strings.Count(content[offset:seg.Start], "\n")
					offset = seg.Start
					omit = append(omit, line)
					if watch {
						continue
					}
					if review {
						omit = append(omit, line+1)
						i++
						continue
					}
					for _, hint := range strings.Split(strings.ToLower(value), ",") {
						if hint = strings.TrimSpace(hint); hint != "" && !slices.Contains(hints[section.Start], hint) {
							hints[section.Start] = append(hints[section.Start], hint)
						}
					}
				}
			}
			continue
		}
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
	return sections, hints
}

// Parse actual Markdown paragraphs so unrelated lists and fenced examples
// cannot hide or manufacture duplicate prose.
func paragraphs(n Note, watches *[]sourceWatch) []passage {
	content := n.Content
	source := []byte(content)
	doc := goldmark.DefaultParser().Parse(text.NewReader(source))
	var result []passage
	offset, line := 0, 1
	for node := doc.FirstChild(); node != nil; node = node.NextSibling() {
		if watches != nil && node.Kind() == ast.KindBlockquote {
			offset, line = watchQuote(n, node, source, watches, offset, line)
		}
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
