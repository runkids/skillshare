package memory

import (
	"errors"
	"strconv"
	"strings"

	"skillshare/internal/utils"
)

// LineRange uses Recall's one-based inclusive source coordinates.
type LineRange struct{ Start, End int }

func ParseLineRange(raw string) (LineRange, error) {
	left, right, _ := strings.Cut(raw, ":")
	a, e1 := strconv.Atoi(left)
	b, e2 := strconv.Atoi(right)
	if e1 != nil || e2 != nil || a <= 0 || b < a {
		return LineRange{}, errors.New("--lines requires a positive inclusive range, such as 3:7")
	}
	return LineRange{a, b}, nil
}

func (r LineRange) bounds(content string) (int, int, error) {
	start, offset, lineNumber := 0, 0, 0
	for line := range strings.Lines(content) {
		lineNumber++
		if lineNumber == r.Start {
			start = offset
		}
		offset += len(line)
		if lineNumber == r.End && r.Start > 0 && r.Start <= r.End {
			return start, offset, nil
		}
	}
	return 0, 0, errors.New("line range outside note")
}

// Slice returns just the requested text. The caller keeps the whole file version.
func (r LineRange) Slice(n Note) (string, error) {
	a, b, err := r.bounds(n.Content)
	return n.Content[a:b], err
}

// Replace only prepares the text. Write rechecks the version under its lock.
func (r LineRange) Replace(n Note, replacement string) (string, error) {
	a, b, err := r.bounds(n.Content)
	if err != nil {
		return "", err
	}
	_, replacement = utils.SplitBOM(replacement)
	if strings.TrimSpace(replacement) == "" {
		return "", errors.New("supply replacement lines; an empty edit is not allowed")
	}
	meta, before, broken := parseMeta(n.Content)
	fm, _ := splitFrontmatter(n.Content)
	if (meta != nil || broken) && a < fm.body {
		return "", errors.New("use a versioned full edit for frontmatter")
	}
	if a == 0 {
		_, body := utils.SplitBOM(n.Content)
		a = len(n.Content) - len(body)
	}
	selected := n.Content[a:b]
	eol := "\n"
	if strings.Contains(selected, "\r\n") || !strings.Contains(selected, "\n") && strings.Contains(n.Content, "\r\n") {
		eol = "\r\n"
	}
	replacement = strings.TrimSuffix(strings.ReplaceAll(replacement, "\r\n", "\n"), "\n")
	replacement = strings.ReplaceAll(replacement, "\n", eol)
	if strings.HasSuffix(selected, "\n") {
		replacement += eol
	}
	after := n.Content[:a] + replacement + n.Content[b:]
	// A body edit must not turn ordinary prose into lifecycle metadata.
	_, next, invalid := parseMeta(after)
	if before != next || broken != invalid {
		return "", errors.New("line edit would change frontmatter")
	}
	return after, nil
}
