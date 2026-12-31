package memory

import (
	"strings"
	"time"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

// Suggestions contain locations, never the proposal or saved text. The peer
// in a preview is in the proposed version, not the current file.
type Suggestion struct {
	Reason   string           `json:"reason"`
	Location PassageLocation  `json:"location"`
	Peer     *PassageLocation `json:"peer,omitempty"`
}

type Suggestions struct {
	Action     string       `json:"action,omitempty"`
	Items      []Suggestion `json:"suggestions"`
	Omitted    int          `json:"omitted,omitempty"`
	Unreadable int          `json:"unreadable,omitempty"`
}

func (s *Suggestions) add(reason string, at PassageLocation, peer *PassageLocation) {
	if len(s.Items) >= 20 {
		s.Omitted++
		return
	}
	at.Path = Loggable(at.Path)
	if peer != nil {
		peer.Path = Loggable(peer.Path)
	}
	s.Items = append(s.Items, Suggestion{reason, at, peer})
}

// Include prose in list items (notably inline index facts), but never
// quotations, fenced examples, or navigation-only links.
func facts(n Note, visit func(string, PassageLocation)) {
	body := n.body()
	raw := []byte(body)
	tree := markdown.Parse(text.NewReader(raw))
	offset, line := 0, n.bodyLine()+1
	_ = ast.Walk(tree, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch node.Kind() {
		case ast.KindBlockquote:
			return ast.WalkSkipChildren, nil
		case ast.KindTextBlock, ast.KindParagraph:
			lines := node.Lines()
			if lines.Len() == 0 {
				return ast.WalkSkipChildren, nil
			}
			if child := node.FirstChild(); child != nil && child.NextSibling() == nil && (child.Kind() == ast.KindLink || child.Kind() == ast.KindImage || child.Kind() == ast.KindCodeSpan) {
				return ast.WalkSkipChildren, nil
			}
			start, end := lines.At(0).Start, lines.At(lines.Len()-1).Stop
			line += strings.Count(body[offset:start], "\n")
			offset = start
			last := line + strings.Count(strings.TrimSuffix(body[start:end], "\n"), "\n")
			value := strings.TrimSpace(string(lines.Value(raw)))
			if value != "" {
				visit(value, PassageLocation{n.Path, line, last})
			}
			return ast.WalkSkipChildren, nil
		}
		return ast.WalkContinue, nil
	})
}

// SuggestReview gathers merge candidates and reasons to check a note before
// retiring it. A deadline, missing source or successor is not a deletion order.
func SuggestReview(root, project string) (Suggestions, error) {
	return (&Suggestions{Items: []Suggestion{}}).compare(root, project, newFactIndex(), nil)
}

func (s *Suggestions) compare(root, project string, idx *factIndex, edited *draftChanges) (Suggestions, error) {
	preview := edited != nil
	// As in Doctor, an unreadable root index is counted by the walk below.
	lib, _ := openLibrary(root)
	var watched []sourceWatch
	var unreadable []string
	now := time.Now()
	visit := func(n Note) {
		if n.Sensitive {
			return
		}
		if n.Invalid != "" {
			s.Unreadable++
			return
		}
		skip := lib.skips(n)
		if n.Archived != "" || n.Starter || (skip != "" && skip != SkipIndex) || conflictedIndex(root, n.Path) != nil {
			return
		}
		if n.Metadata != nil && n.Metadata.Status == StatusDeprecated {
			if !preview && n.Metadata.supersededBy != "" && !archiveKept(lib, n.Path) {
				s.add("check_replacement", PassageLocation{n.Path, 1, max(1, n.bodyLine())}, nil)
			}
			return
		}
		if !preview {
			if f := dueReview(n, now); f != nil {
				s.add(f.Code, PassageLocation{n.Path, f.Start, f.Start}, nil)
			}
			watched = append(watched, watches(n)...)
		}
		facts(n, func(value string, loc PassageLocation) {
			if preview && n.Path == edited.path && !edited.retained[loc.Start] {
				return
			}
			f := fingerprint(value, loc)
			if at, reason := idx.match(f); reason != "" {
				s.add(reason, f.at, &at)
			}
			if !preview {
				idx.add(f)
			}
		})
	}
	if preview {
		err := visitNotes(root, &unreadable, visit)
		s.Unreadable += len(unreadable)
		return *s, err
	}
	catalog, err := scanCatalog(root, lib, visit, &unreadable)
	if err != nil {
		return Suggestions{}, err
	}
	s.Unreadable += len(unreadable)
	for _, f := range checkSources(project, watched, catalog) {
		s.add(f.Code, PassageLocation{f.Path, f.Start, f.Start}, nil)
	}
	return *s, nil
}
