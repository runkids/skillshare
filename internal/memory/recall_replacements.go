package memory

import (
	"net/url"
	"path"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

// ListWithReplacements resolves the full graph even when the dashboard
// filters the visible list. The legacy CLI list keeps its original shape.
func ListWithReplacements(root, query string) (visible, all []Note, err error) {
	visible = []Note{}
	query = strings.ToLower(strings.TrimSpace(query))
	catalog, err := scanCatalog(root, func(note Note) {
		match := matchesNote(note, query)
		note.Content = ""
		all = append(all, note)
		if match {
			visible = append(visible, note)
		}
	})
	for i := range visible {
		visible[i].SupersededBy = catalog.targets[visible[i].Path]
	}
	sortNotes(visible)
	return visible, all, err
}

// A catalog lives for one request. Visitors consume bodies during the walk;
// only relative paths and replacement metadata survive the scan.
type noteCatalog struct {
	readable map[string]string
	targets  map[string]string
	issues   map[string]string
	archived map[string]bool
}

func scanCatalog(root string, visit func(Note)) (noteCatalog, error) {
	next := map[string]string{}
	issues := map[string]string{}
	archived := map[string]bool{}
	err := visitNotes(root, func(note Note) {
		if visit != nil {
			visit(note)
		}
		if note.Archived != "" {
			archived[note.Path] = true
		}
		if note.Invalid != "" || strings.TrimSpace(note.Content) == "" {
			return
		}
		rel := note.Path
		target, warning := replacementMarker(note)
		next[rel] = target
		if warning != "" {
			issues[rel] = warning
		}
	})
	if err != nil {
		return noteCatalog{}, err
	}

	valid := map[string]string{}
	for source, target := range next {
		if target == "" || issues[source] != "" || valid[source] != "" {
			continue
		}
		seen := map[string]bool{}
		current := source
		var warning string
		for {
			if _, exists := next[current]; !exists {
				warning = "replacement_missing"
				break
			}
			if seen[current] {
				warning = "replacement_cycle"
				break
			}
			if issues[current] != "" {
				warning = issues[current]
				break
			}
			if valid[current] != "" {
				current = valid[current]
				break
			}
			if next[current] == "" {
				break
			}
			seen[current] = true
			current = next[current]
		}
		for rel := range seen {
			if warning != "" {
				issues[rel] = warning
			} else {
				valid[rel] = current
			}
		}
	}
	return noteCatalog{readable: next, targets: valid, issues: issues, archived: archived}, nil
}

// Only explicit top-level quote lines near the start can redirect a note.
// Parsing the document keeps examples in code blocks inert.
func replacementMarker(note Note) (string, string) {
	const prefix = "Superseded by "
	// The archive marker is not part of the note: it must not join the quote
	// below it or use up the lines a redirect may stand in.
	content := note.body()
	if !strings.Contains(content, prefix) {
		return "", ""
	}
	source := []byte(content)
	doc := goldmark.DefaultParser().Parse(text.NewReader(source))
	target := ""
	for block := doc.FirstChild(); block != nil; block = block.NextSibling() {
		if block.Kind() != ast.KindBlockquote {
			continue
		}
		for p := block.FirstChild(); p != nil; p = p.NextSibling() {
			if p.Kind() != ast.KindParagraph {
				continue
			}
			for i := 0; i < p.Lines().Len(); i++ {
				line := p.Lines().At(i)
				if strings.Count(content[:line.Start], "\n") >= 20 {
					return target, ""
				}
				value := strings.TrimSpace(string(line.Value(source)))
				if !strings.HasPrefix(value, prefix+"[") || !strings.HasSuffix(value, ")") {
					continue
				}
				_, dest, ok := strings.Cut(value, "](")
				if !ok {
					continue
				}
				u, err := url.Parse(strings.TrimSuffix(dest, ")"))
				if err != nil || u.Scheme != "" || u.Host != "" || strings.HasPrefix(u.Path, "/") || !strings.EqualFold(path.Ext(u.Path), ".md") {
					return "", "replacement_invalid"
				}
				rel := path.Join(path.Dir(note.Path), u.Path)
				if strings.HasPrefix(rel, "../") || strings.ContainsAny(rel, "\\:") {
					return "", "replacement_invalid"
				}
				if target != "" && target != rel {
					return "", "replacement_conflict"
				}
				target = rel
			}
		}
	}
	return target, ""
}
