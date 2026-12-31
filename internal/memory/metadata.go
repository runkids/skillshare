package memory

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
	"skillshare/internal/utils"
)

// Frontmatter keys. The plain ones are defined by the Open Knowledge Format
// v0.3; the x-skillshare ones are extensions in the form it asks for.
const (
	keyStatus         = "status"
	keySupersededBy   = "superseded_by"
	keyStaleAfter     = "stale_after"
	keyFormatVersion  = "okf_version"
	keyPrefix         = "x-skillshare-"
	keyArchivedAt     = keyPrefix + "archived-at"
	keyArchiveReason  = keyPrefix + "archive-reason"
	keyArchivedStatus = keyPrefix + "archived-status"
	keyReviewInterval = keyPrefix + "review-interval"
	keyWatch          = keyPrefix + "watch"
	keyLog            = keyPrefix + "log"
)

// Values of status. A missing one means stable; any other value is kept as written.
const (
	StatusDraft      = "draft"
	StatusStable     = "stable"
	StatusDeprecated = "deprecated"
)

// Trust is what the current verification events of a note amount to.
const (
	TrustMachine = "machine-confirmed"
	TrustHuman   = "human-reviewed"
)

// Meta is the frontmatter of a note. A note without one has no Meta.
type Meta struct {
	Type        string   `json:"type,omitempty"`
	Title       string   `json:"title,omitempty"`
	Description string   `json:"description,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	Status      string   `json:"status,omitempty"`
	StaleAfter  string   `json:"stale_after,omitempty"`
	// ReviewDays is the interval that gives the next stale_after on confirmation.
	ReviewDays int `json:"review_days,omitempty"`
	// Trust and the latest event are empty when no current event confirms the note.
	Trust      string   `json:"trust,omitempty"`
	VerifiedAt string   `json:"verified_at,omitempty"`
	VerifiedBy string   `json:"verified_by,omitempty"`
	Sources    []Source `json:"sources,omitempty"`

	formatVersion             string
	supersededBy              string
	log                       string
	archivedAt, archiveReason string
	staleAt                   time.Time
	staleLine                 int
	watch                     []watchEntry
	problems                  []metaProblem
	// hints are the words that name the note; text is the rest of the
	// frontmatter but Skillshare's own keys. Both are lower case, for search.
	hints []string
	text  string
}

// Source names where a note comes from. It is shown, never opened.
type Source struct {
	Resource string `json:"resource"`
	Title    string `json:"title,omitempty"`
}

type watchEntry struct {
	target string
	line   int
}

// metaProblem is a value Doctor reports. line is counted in the file.
type metaProblem struct {
	reason, value string
	line          int
}

// frontmatter is the position of a note's YAML block: the opening line starts
// at open, the YAML at start, the closing line at end and the text at body.
type frontmatter struct{ open, start, end, body int }

// splitFrontmatter finds a block that starts on the first line and is closed.
// An empty block carries nothing and stays part of the text.
func splitFrontmatter(content string) (frontmatter, bool) {
	_, rest := utils.SplitBOM(content)
	open := len(content) - len(rest)
	line, _, ok := strings.Cut(rest, "\n")
	if !ok || strings.TrimSuffix(line, "\r") != "---" {
		return frontmatter{}, false
	}
	start := open + len(line) + 1
	for at := start; at < len(content); {
		line, _, more := strings.Cut(content[at:], "\n")
		next := at + len(line)
		if more {
			next++
		}
		if strings.TrimSuffix(line, "\r") == "---" {
			return frontmatter{open, start, at, next}, strings.TrimSpace(content[start:at]) != ""
		}
		at = next
	}
	return frontmatter{}, false
}

// parseMeta reads the block at the start of content and returns where the text
// after it starts: past the byte order mark when there is no block. Text between two rules that is no
// mapping is ordinary Markdown; broken YAML also stays visible as text, and
// only says so.
func parseMeta(content string) (*Meta, int, bool) {
	bom, _ := utils.SplitBOM(content)
	fm, ok := splitFrontmatter(content)
	if !ok {
		return nil, len(bom), false
	}
	mapping, broken := yamlMapping(content[fm.start:fm.end])
	if mapping == nil {
		return nil, len(bom), broken
	}
	return readMeta(mapping), fm.body, false
}

// yamlMapping returns the top-level mapping of a block, or whether it is broken.
func yamlMapping(text string) (*yaml.Node, bool) {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(text), &doc); err != nil {
		return nil, true
	}
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, false
	}
	seen := map[string]bool{}
	for i := 0; i < len(doc.Content[0].Content); i += 2 {
		key := doc.Content[0].Content[i].Value
		if seen[key] {
			return nil, true
		}
		seen[key] = true
	}
	// An alias repeats its anchor, so a small block can stand for a huge one.
	budget := 2*len(text) + 64<<10
	if spendAliases(&doc, &budget, 0); budget < 0 {
		return nil, true
	}
	return doc.Content[0], false
}

// spendAliases takes the size of n, with every alias written out, from budget.
func spendAliases(n *yaml.Node, budget *int, depth int) {
	if *budget -= len(n.Value) + 1; *budget < 0 {
		return
	}
	if n.Kind == yaml.AliasNode {
		if depth > 100 {
			*budget = -1
			return
		}
		spendAliases(n.Alias, budget, depth+1)
	}
	for _, child := range n.Content {
		spendAliases(child, budget, depth)
	}
}

// readMeta counts lines in the file: the YAML starts below the opening line.
func readMeta(mapping *yaml.Node) *Meta {
	const line = 1
	m := &Meta{}
	var text strings.Builder
	var generated time.Time
	var verified *yaml.Node
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		key, value := mapping.Content[i], resolved(mapping.Content[i+1])
		at := line + key.Line
		problem := func(reason, value string, line int) {
			m.problems = append(m.problems, metaProblem{reason, value, line})
		}
		if !strings.HasPrefix(key.Value, keyPrefix) {
			text.WriteString(key.Value + ": ")
			writeScalars(&text, value, 0)
			text.WriteByte('\n')
		}
		switch key.Value {
		case "type":
			m.Type = scalar(value)
		case "title":
			m.Title = oneLine(scalar(value))
		case "description":
			m.Description = oneLine(scalar(value))
		case "tags":
			for _, tag := range items(value) {
				if s := scalar(tag); s != "" {
					m.Tags = append(m.Tags, s)
				}
			}
		case keyStatus:
			if m.Status = scalar(value); value.Kind != yaml.ScalarNode {
				m.Status = "?"
			}
		case keySupersededBy:
			m.supersededBy = scalar(value)
		case keyFormatVersion:
			m.formatVersion = scalar(value)
		case keyLog:
			m.log = scalar(value)
		case keyStaleAfter:
			m.StaleAfter, m.staleLine = scalar(value), at
			if m.StaleAfter == "" && value.Kind == yaml.ScalarNode {
				break
			}
			if m.staleAt, _ = parseStamp(m.StaleAfter); m.staleAt.IsZero() {
				problem("stale_after_invalid", m.StaleAfter, at)
			}
		case keyReviewInterval:
			s := scalar(value)
			if m.ReviewDays = parseInterval(s); m.ReviewDays == 0 {
				problem("review_interval_invalid", s, at)
			}
		case keyArchivedAt:
			m.archivedAt = scalar(value)
		case keyArchiveReason:
			m.archiveReason = scalar(value)
		case keyWatch:
			for _, item := range items(value) {
				target := scalar(item)
				if at := line + item.Line; validWatch(target) {
					m.watch = append(m.watch, watchEntry{target, at})
				} else {
					problem("watch_invalid", target, at)
				}
			}
		case "generated":
			generated, _ = parseStamp(scalar(field(value, "at")))
		case "verified":
			verified = value
		case "sources":
			for _, item := range items(value) {
				if resource := scalar(field(item, "resource")); resource != "" {
					m.Sources = append(m.Sources, Source{resource, oneLine(scalar(field(item, "title")))})
				}
			}
		}
	}
	if m.Status != StatusDeprecated {
		if m.supersededBy != "" {
			m.problems = append(m.problems, metaProblem{"replacement_inactive", m.supersededBy, 1})
		}
		if m.archivedAt != "" {
			m.problems = append(m.problems, metaProblem{"archive_inactive", m.archivedAt, 1})
		}
	}
	for _, hint := range append([]string{m.Title, m.Description}, m.Tags...) {
		if hint != "" {
			m.hints = append(m.hints, fold(hint))
		}
	}
	m.text = fold(text.String())
	m.readTrust(verified, generated)
	return m
}

// readTrust counts only events made after the text was last generated: nobody
// has confirmed what was rewritten since.
func (m *Meta) readTrust(verified *yaml.Node, generated time.Time) {
	var latest time.Time
	for _, event := range items(verified) {
		by := scalar(field(event, "by"))
		at, ok := parseStamp(scalar(field(event, "at")))
		if by == "" || !ok || at.Before(generated) {
			continue
		}
		if m.Trust == "" {
			m.Trust = TrustMachine
		}
		if id, ok := strings.CutPrefix(by, "human:"); ok && id != "" {
			m.Trust = TrustHuman
		}
		if at.After(latest) {
			latest, m.VerifiedAt, m.VerifiedBy = at, scalar(field(event, "at")), by
		}
	}
}

func resolved(n *yaml.Node) *yaml.Node {
	if n != nil && n.Kind == yaml.AliasNode {
		return n.Alias
	}
	return n
}

// scalar is the value as written, so a date is not turned into a time.
func scalar(n *yaml.Node) string {
	n = resolved(n)
	if n == nil || n.Kind != yaml.ScalarNode || n.Tag == "!!null" {
		return ""
	}
	return strings.TrimSpace(n.Value)
}

// items reads one value as a list of one, as the format asks.
func items(n *yaml.Node) []*yaml.Node {
	n = resolved(n)
	switch {
	case n == nil || n.Kind == yaml.ScalarNode && scalar(n) == "":
		return nil
	case n.Kind == yaml.SequenceNode:
		return n.Content
	}
	return []*yaml.Node{n}
}

func field(n *yaml.Node, key string) *yaml.Node {
	n = resolved(n)
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1]
		}
	}
	return nil
}

// writeScalars does not follow aliases: their text is already where the anchor
// is, and following them could multiply it.
func writeScalars(b *strings.Builder, n *yaml.Node, depth int) {
	if n == nil || depth > 16 || n.Kind == yaml.AliasNode {
		return
	}
	if n.Kind == yaml.ScalarNode {
		b.WriteString(n.Value)
		return
	}
	for i, child := range n.Content {
		if i > 0 {
			if n.Kind == yaml.MappingNode && i%2 == 1 {
				b.WriteString(": ")
			} else {
				b.WriteString(", ")
			}
		}
		writeScalars(b, child, depth+1)
	}
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// parseStamp reads a date-time with an offset, or a date as the start of that day in UTC.
func parseStamp(s string) (time.Time, bool) {
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05Z07:00", time.DateOnly} {
		if at, err := time.Parse(layout, s); err == nil {
			return at, true
		}
	}
	return time.Time{}, false
}

var intervalDays = regexp.MustCompile(`^([1-9][0-9]*)d$`)

// MaxReviewDays keeps the next date inside a four-digit year.
const MaxReviewDays = 36500

func parseInterval(s string) int {
	m := intervalDays.FindStringSubmatch(s)
	if m == nil {
		return 0
	}
	days, err := strconv.Atoi(m[1])
	if err != nil || days > MaxReviewDays {
		return 0
	}
	return days
}

func formatInterval(days int) string { return strconv.Itoa(days) + "d" }

// UnusualStatus is the status of a note that is neither current, replaced nor archived.
func (n Note) UnusualStatus() string {
	m := n.Metadata
	if m == nil || m.Status == StatusStable || m.supersededBy != "" || n.Archived != "" {
		return ""
	}
	return m.Status
}
