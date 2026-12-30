package memory

import (
	"errors"
	"net/url"
	"path"
	"sort"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

type IndexStatus struct {
	Version     string   `json:"version"`
	Unindexed   []string `json:"unindexed"`
	BrokenLinks []string `json:"broken_links"`
	// ArchivedLinks are index links to archived notes, for the user to review.
	ArchivedLinks []string `json:"archived_links"`
	Error         string   `json:"error,omitempty"`
}

// indexLinks resolves ordinary Markdown links, excluding examples in code blocks.
func indexLinks(content string) map[string]bool {
	links := map[string]bool{}
	doc := goldmark.DefaultParser().Parse(text.NewReader([]byte(content)))
	_ = ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		link, ok := node.(*ast.Link)
		if !entering || !ok {
			return ast.WalkContinue, nil
		}
		u, err := url.Parse(string(link.Destination))
		if err == nil && u.Scheme == "" && u.Host == "" && u.Path != "" && !strings.HasPrefix(u.Path, "/") {
			p := path.Clean(u.Path)
			if !strings.HasPrefix(p, "../") && strings.EqualFold(path.Ext(p), ".md") {
				links[p] = true
			}
		}
		return ast.WalkContinue, nil
	})
	return links
}

func InspectIndex(root string, notes []Note) IndexStatus {
	status := IndexStatus{Unindexed: []string{}, BrokenLinks: []string{}, ArchivedLinks: []string{}}
	index, err := Read(root, "INDEX.md")
	if err != nil {
		status.Error = err.Error()
		return status
	}
	status.Version = index.Version
	links := indexLinks(index.Content)
	present := map[string]bool{}
	for _, note := range notes {
		present[note.Path] = true
		switch {
		case note.Archived != "":
			// Never suggested for the index; an existing link is the user's to review.
			if links[note.Path] {
				status.ArchivedLinks = append(status.ArchivedLinks, note.Path)
			}
		case note.Path != "INDEX.md" && note.Invalid == "" && !links[note.Path]:
			status.Unindexed = append(status.Unindexed, note.Path)
		}
	}
	for link := range links {
		if !present[link] {
			status.BrokenLinks = append(status.BrokenLinks, link)
		}
	}
	sort.Strings(status.Unindexed)
	sort.Strings(status.BrokenLinks)
	sort.Strings(status.ArchivedLinks)
	return status
}

// LinkFromIndex appends one explicit link without interpreting user-owned sections.
func LinkFromIndex(root, rel, version string) (Note, error) {
	plan, err := PlanIndexLink(root, rel, version)
	if err != nil {
		return Note{}, err
	}
	return Write(root, "INDEX.md", plan.After, version)
}

type IndexLink struct {
	Before string `json:"before"`
	After  string `json:"after"`
	Token  string `json:"token"`
}

func PlanIndexLink(root, rel, version string) (IndexLink, error) {
	note, err := Read(root, rel)
	if err != nil {
		return IndexLink{}, err
	}
	index, err := Read(root, "INDEX.md")
	if err != nil {
		return IndexLink{}, err
	}
	if version == "" || index.Version != version {
		return IndexLink{}, ErrConflict
	}
	if indexLinks(index.Content)[rel] {
		return IndexLink{index.Content, index.Content, bodyHash(index.Content)}, nil
	}
	title := strings.NewReplacer("\\", "\\\\", "[", "\\[", "]", "\\]", "\n", " ", "\r", " ").Replace(note.Title)
	dest := (&url.URL{Path: rel}).EscapedPath()
	content := index.Content
	if !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	content += "\n- [" + title + "](<" + dest + ">)\n"
	if len(content) > MaxNoteBytes {
		return IndexLink{}, errors.New("note must be UTF-8 text of at most 1 MiB")
	}
	return IndexLink{index.Content, content, bodyHash(content)}, nil
}
