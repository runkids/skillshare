package memory

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

// ReviewDue describes the reminder and the exact revision its date belongs to.
type ReviewDue struct {
	Verified string `json:"verified"`
	Due      string `json:"due"`
	Today    string `json:"today"`
	Version  string `json:"version"`
}

var reviewPair = regexp.MustCompile(`^> Verified: (\d{4}-\d{2}-\d{2})\r?\n> Review after: ([1-9][0-9]*)d(?:\r?\n|$)`)

// The parser points just past the "> " quote prefix.
func reviewAt(content string, start int) []string {
	if start < 0 || (start > 0 && content[start-1] != '\n') {
		return nil
	}
	return reviewPair.FindStringSubmatch(content[start:])
}

// Only adjacent lines in a top-level quote opt in. Fenced examples and
// ambiguous schedules must never cause an edit to the wrong date.
func dueReview(n Note, today string) *Finding {
	if n.Invalid != "" || n.Archived != "" || !strings.Contains(n.Content, "> Verified: ") {
		return nil
	}
	doc := goldmark.DefaultParser().Parse(text.NewReader([]byte(n.Content)))
	var match []string
	var offset int
	for b := doc.FirstChild(); b != nil; b = b.NextSibling() {
		if b.Kind() != ast.KindBlockquote {
			continue
		}
		for p := b.FirstChild(); p != nil; p = p.NextSibling() {
			if p.Kind() != ast.KindParagraph {
				continue
			}
			for i := 0; i+1 < p.Lines().Len(); i++ {
				start := p.Lines().At(i).Start - 2
				if m := reviewAt(n.Content, start); m != nil {
					if match != nil {
						return nil
					}
					match, offset = m, start
				}
			}
		}
	}
	if match == nil {
		return nil
	}
	verified, err := time.Parse(time.DateOnly, match[1])
	if err != nil {
		return nil
	}
	days, err := strconv.Atoi(match[2])
	// A longer interval cannot fit in the four-digit calendar.
	if err != nil || days > 3652425 {
		return nil
	}
	due := verified.AddDate(0, 0, days)
	if due.Year() > 9999 || due.Format(time.DateOnly) > today {
		return nil
	}
	review := &ReviewDue{Verified: match[1], Due: due.Format(time.DateOnly), Today: today, Version: n.Version}
	return &Finding{Code: "review_due", Path: n.Path, Paths: []string{n.Path}, Start: 1 + strings.Count(n.Content[:offset], "\n"), Review: review,
		Detail: "Review due " + review.Due + ". Last verified " + review.Verified + ". Check the advice before updating Verified. The note remains active."}
}
