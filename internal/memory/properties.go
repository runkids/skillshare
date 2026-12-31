package memory

import (
	"errors"
	"net/url"
	"path"
	"reflect"
	"slices"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Errors for a change of properties that the note cannot take.
var (
	ErrRetired      = errors.New("this note is archived or replaced; bring it back before changing its status")
	ErrReplacement  = errors.New("choose a current note of this folder as the replacement")
	ErrNoProperties = errors.New("a change log and the index of a folder below the root have no frontmatter of their own")
	errStatus       = errors.New("status must be draft or stable; archive a note or name its replacement to retire it")
)

// Properties are changes to a note's frontmatter. A nil field stays as it is
// and an empty one is taken out. Verifications are not among them: nobody but
// the person who checked the note can say so.
type Properties struct {
	Type        *string   `json:"type"`
	Description *string   `json:"description"`
	Tags        *[]string `json:"tags"`
	Status      *string   `json:"status"`
	// SupersededBy is the path of the newer note inside the folder.
	SupersededBy *string `json:"superseded_by"`
	// ReviewDays alone gives a note without a date its first one. It never moves a
	// date that is there: that would confirm the note without anybody's word.
	ReviewDays *int    `json:"review_days"`
	StaleAfter *string `json:"stale_after"`
	// Sources is the list as it should be. Entries that stay keep everything
	// else they say, and new ones go last.
	Sources *[]Source `json:"sources"`
}

// PlanProperties returns content, the text of the note at rel, with p applied.
// It writes nothing. Whatever p does not name keeps its bytes; a block that
// cannot be changed that way is refused with ErrFrontmatter.
func PlanProperties(root, rel, content string, p Properties, now time.Time) (string, error) {
	lib, err := openLibrary(root)
	if err != nil {
		return "", err
	}
	if archiveKept(lib, rel) && (strings.Contains(rel, "/") || strings.EqualFold(rel, logName)) {
		return "", ErrNoProperties
	}
	meta, _, _ := parseMeta(content)
	if meta == nil {
		meta = &Meta{}
	}
	var edits []metaEdit
	text := func(key string, value *string) {
		if value != nil {
			s := oneLine(*value)
			edits = append(edits, metaEdit{key: key, value: plain(s), remove: s == ""})
		}
	}
	text("type", p.Type)
	text("description", p.Description)
	retired := meta.Status == StatusDeprecated && (meta.archivedAt != "" || meta.supersededBy != "")
	status := p.Status
	if status != nil && !slices.Contains([]string{"", StatusDraft, StatusStable}, *status) {
		return "", errStatus
	}
	if p.SupersededBy != nil {
		if meta.archivedAt != "" && meta.Status == StatusDeprecated {
			return "", ErrRetired
		}
		link := ""
		if *p.SupersededBy != "" {
			if link, err = replacementLink(root, lib, rel, *p.SupersededBy); err != nil {
				return "", err
			}
			deprecated := StatusDeprecated
			status = &deprecated
		} else if status == nil && meta.Status == StatusDeprecated {
			current := ""
			status = &current
		}
		edits = append(edits, metaEdit{key: keySupersededBy, value: plain(link), remove: link == ""})
	} else if status != nil && retired {
		return "", ErrRetired
	}
	text(keyStatus, status)
	first := false
	if p.ReviewDays != nil {
		days := *p.ReviewDays
		if days < 0 || days > MaxReviewDays {
			return "", errReviewDays
		}
		if first = days > 0 && p.StaleAfter == nil && meta.StaleAfter == ""; !first {
			edits = append(edits, metaEdit{key: keyReviewInterval, value: formatInterval(days), remove: days == 0})
		}
	}
	if p.StaleAfter != nil && *p.StaleAfter == "" {
		edits = append(edits, metaEdit{key: keyStaleAfter, remove: true})
	}
	if len(edits) > 0 {
		if content, err = editMeta(content, edits...); err != nil {
			return "", err
		}
	}
	if first {
		if content, err = PlanReview(content, ReviewPlan{Days: *p.ReviewDays}, now); err != nil {
			return "", err
		}
	}
	if p.StaleAfter != nil && *p.StaleAfter != "" {
		if content, err = PlanReview(content, ReviewPlan{Until: *p.StaleAfter}, now); err != nil {
			return "", err
		}
	}
	if p.Tags != nil {
		if content, err = editTags(content, *p.Tags); err != nil {
			return "", err
		}
	}
	if p.Sources != nil {
		return editSources(content, *p.Sources)
	}
	return content, nil
}

// PropertyState is what the frontmatter of a text says, for a form to start from.
type PropertyState struct {
	// Metadata is nil when the text has no frontmatter.
	Metadata *Meta `json:"metadata,omitempty"`
	// SupersededBy is a path inside the folder, or the link as written if it leads out of it.
	SupersededBy string `json:"superseded_by,omitempty"`
	// Archived notes keep their status until they are restored.
	Archived bool `json:"archived,omitempty"`
}

// ReadProperties reads content as the text of the note at rel.
func ReadProperties(rel, content string) PropertyState {
	meta, _, _ := parseMeta(content)
	state := PropertyState{Metadata: meta}
	if meta == nil || meta.Status != StatusDeprecated {
		return state
	}
	state.Archived = meta.archivedAt != ""
	if to, ok := linkedPath(rel, meta.supersededBy); ok {
		state.SupersededBy = to
	} else {
		state.SupersededBy = meta.supersededBy
	}
	return state
}

// replacementLink writes a link from rel to the note at to, which must be one a
// search would show: a chain that ends nowhere hides both notes.
func replacementLink(root string, lib library, rel, to string) (string, error) {
	if archiveKept(lib, rel) {
		return "", ErrArchiveKept
	}
	note, err := Read(root, to)
	if err != nil {
		return "", err
	}
	m := note.Metadata
	if note.Path == rel || lib.isIndex(note.Path) || lib.skips(note) != "" ||
		m != nil && m.Status == StatusDeprecated {
		return "", ErrReplacement
	}
	up := strings.Count(rel, "/")
	from, dest := strings.Split(rel, "/"), strings.Split(note.Path, "/")
	same := 0
	for same < up && same < len(dest)-1 && from[same] == dest[same] {
		same++
	}
	link := strings.Repeat("../", up-same) + strings.Join(dest[same:], "/")
	if up == same {
		link = "./" + link
	}
	link = (&url.URL{Path: link}).EscapedPath()
	if got, ok := linkedPath(rel, link); !ok || got != path.Clean(note.Path) {
		return "", ErrReplacement
	}
	return link, nil
}

// plain writes s as YAML on one line, with quotes only where it needs them.
func plain(s string) string {
	out, err := yaml.Marshal(s)
	if text := strings.TrimSuffix(string(out), "\n"); err == nil && !strings.Contains(text, "\n") {
		return text
	}
	return quoted(s)
}

// listBlock is the place of one key's value in a block, by line.
type listBlock struct {
	content    string
	fm         frontmatter
	lines      []string
	key, value *yaml.Node
	// from is the line of the key, to the one after the value's last.
	from, to int
	eol      string
}

// openList finds key. Its value is nil when the note has none. Only what can be
// told apart by lines is opened: no comment or anchor would go unnoticed.
func openList(content, key string) (listBlock, bool) {
	b := listBlock{content: content, eol: "\n"}
	if strings.Contains(content, "\r\n") {
		b.eol = "\r\n"
	}
	fm, found := splitFrontmatter(content)
	if !found {
		return b, true
	}
	mapping, broken := yamlMapping(content[fm.start:fm.end])
	if broken || mapping != nil && mapping.Style&yaml.FlowStyle != 0 {
		return b, false
	}
	if mapping == nil {
		return b, true
	}
	b.fm, b.lines = fm, strings.SplitAfter(strings.TrimSuffix(content[fm.start:fm.end], "\n"), "\n")
	b.lines[len(b.lines)-1] += "\n"
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value != key {
			continue
		}
		b.key, b.value = mapping.Content[i], mapping.Content[i+1]
		b.from, b.to = b.key.Line-1, len(b.lines)
		if i+2 < len(mapping.Content) {
			b.to = mapping.Content[i+2].Line - 1
		}
		for b.to > b.from+1 && loose(b.lines[b.to-1]) {
			b.to--
		}
		return b, b.from < b.to && !anchored(b.value)
	}
	return b, true
}

// loose is a line that holds no value: blank, or a comment.
func loose(line string) bool {
	line = strings.TrimSpace(line)
	return line == "" || strings.HasPrefix(line, "#")
}

func anchored(n *yaml.Node) bool {
	return n.Anchor != "" || n.Kind == yaml.AliasNode || slices.ContainsFunc(n.Content, anchored)
}

func commented(n *yaml.Node) bool {
	return n.LineComment != "" || n.HeadComment != "" || slices.ContainsFunc(n.Content, commented)
}

// replace puts lines in place of from up to to and reads the result back: every
// other key must hold what it held.
func (b listBlock) replace(from, to int, lines ...string) (string, error) {
	block := strings.Join(slices.Concat(b.lines[:from], lines, b.lines[to:]), "")
	before, ok := decodeMapping(strings.Join(b.lines, ""))
	after, valid := decodeMapping(block)
	if !ok || !valid {
		return "", ErrFrontmatter
	}
	delete(before, b.key.Value)
	delete(after, b.key.Value)
	if !reflect.DeepEqual(before, after) {
		return "", ErrFrontmatter
	}
	return putBlock(b.content, b.fm, block)
}

// editTags keeps the form of the list, on one line or an item a line.
func editTags(content string, tags []string) (string, error) {
	meta, _, _ := parseMeta(content)
	count := func(list []string, tag string) (n int) {
		for _, other := range list {
			if other == tag {
				n++
			}
		}
		return n
	}
	var want []string
	for _, tag := range tags {
		// A new tag is there once. One the note repeats stays as often as it is.
		if tag = oneLine(tag); tag != "" && (!slices.Contains(want, tag) || meta != nil && count(want, tag) < count(meta.Tags, tag)) {
			want = append(want, tag)
		}
	}
	if meta == nil && len(want) == 0 || meta != nil && slices.Equal(meta.Tags, want) {
		return content, nil
	}
	b, ok := openList(content, "tags")
	if !ok {
		return "", ErrFrontmatter
	}
	list := yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq", Style: yaml.FlowStyle}
	for _, tag := range want {
		node := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: tag}
		if b.value != nil {
			// A tag that stays keeps how it is written.
			for _, old := range items(b.value) {
				if scalar(old) == tag {
					node = &yaml.Node{Kind: yaml.ScalarNode, Tag: old.Tag, Value: old.Value, Style: old.Style}
				}
			}
		}
		list.Content = append(list.Content, node)
	}
	out, err := yaml.Marshal(&list)
	flow := strings.TrimSuffix(string(out), "\n")
	if err != nil || strings.Contains(flow, "\n") {
		return "", ErrFrontmatter
	}
	if b.value == nil {
		return checkTags(want)(editMeta(content, metaEdit{key: "tags", value: flow}))
	}
	// An entry that is no word is not among the tags, and writing them again would lose it.
	nested := func(n *yaml.Node) bool { return n.Kind != yaml.ScalarNode }
	if commented(b.value) || slices.ContainsFunc(items(b.value), nested) || slices.ContainsFunc(b.lines[b.from:b.to], loose) {
		return "", ErrFrontmatter
	}
	var lines []string
	head := b.lines[b.from][:strings.Index(b.lines[b.from], "tags")]
	switch {
	case len(want) == 0:
	case b.value.Kind == yaml.SequenceNode && b.value.Style&yaml.FlowStyle == 0 && len(b.value.Content) > 0:
		line := b.lines[b.value.Content[0].Line-1]
		indent := line[:len(line)-len(strings.TrimLeft(line, " "))]
		lines = append(lines, b.lines[b.from])
		for _, node := range list.Content {
			item, err := yaml.Marshal(node)
			if err != nil {
				return "", ErrFrontmatter
			}
			lines = append(lines, indent+"- "+strings.TrimSuffix(string(item), "\n")+b.eol)
		}
	default:
		lines = append(lines, head+"tags: "+flow+b.eol)
	}
	return checkTags(want)(b.replace(b.from, b.to, lines...))
}

func checkTags(want []string) func(string, error) (string, error) {
	return func(content string, err error) (string, error) {
		if err != nil {
			return "", err
		}
		if meta, _, _ := parseMeta(content); meta == nil && len(want) > 0 || meta != nil && !slices.Equal(meta.Tags, want) {
			return "", ErrFrontmatter
		}
		return content, nil
	}
}

func sameValue(a, b *yaml.Node) bool {
	var x, y any
	return a.Decode(&x) == nil && b.Decode(&y) == nil && reflect.DeepEqual(x, y)
}

// editSources takes out the entries that are not in want and adds the new ones.
// An entry can hold more than a form shows, so none is ever written again.
func editSources(content string, want []Source) (string, error) {
	b, ok := openList(content, "sources")
	if !ok {
		return "", ErrFrontmatter
	}
	var added []Source
	for _, source := range want {
		if source = (Source{oneLine(source.Resource), oneLine(source.Title)}); source.Resource != "" {
			added = append(added, source)
		}
	}
	keep := []*yaml.Node{}
	var drop []int
	if b.value != nil {
		for i, item := range items(b.value) {
			source := Source{oneLine(scalar(field(item, "resource"))), oneLine(scalar(field(item, "title")))}
			if at := slices.Index(added, source); at >= 0 {
				added = slices.Delete(added, at, at+1)
			} else if source.Resource != "" {
				drop = append(drop, i)
				continue
			}
			keep = append(keep, item)
		}
		// Two entries can look the same in a form and still say different things: which one was
		// taken out is not known.
		for _, i := range drop {
			gone := items(b.value)[i]
			for _, item := range keep {
				if oneLine(scalar(field(item, "resource"))) == oneLine(scalar(field(gone, "resource"))) &&
					oneLine(scalar(field(item, "title"))) == oneLine(scalar(field(gone, "title"))) && !sameValue(item, gone) {
					return "", ErrFrontmatter
				}
			}
		}
	}
	if len(drop)+len(added) == 0 {
		return content, nil
	}
	item := func(indent string, source Source) []string {
		lines := []string{indent + "- resource: " + plain(source.Resource) + b.eol}
		if source.Title != "" {
			lines = append(lines, indent+"  title: "+plain(source.Title)+b.eol)
		}
		return lines
	}
	expected := len(keep) + len(added)
	check := func(content string, err error) (string, error) {
		if err != nil {
			return "", err
		}
		after, ok := openList(content, "sources")
		if !ok || (after.value == nil) != (expected == 0) || after.value != nil && len(items(after.value)) != expected {
			return "", ErrFrontmatter
		}
		for i, old := range keep {
			if !sameValue(old, items(after.value)[i]) {
				return "", ErrFrontmatter
			}
		}
		for i, source := range added {
			node := items(after.value)[len(keep)+i]
			if scalar(field(node, "resource")) != source.Resource || oneLine(scalar(field(node, "title"))) != source.Title {
				return "", ErrFrontmatter
			}
		}
		return content, nil
	}
	if b.value == nil {
		// The key and its list are made with a value that takes one line.
		made, err := editMeta(content, metaEdit{key: "sources"})
		if err != nil {
			return "", err
		}
		if b, ok = openList(made, "sources"); !ok {
			return "", ErrFrontmatter
		}
	}
	line := b.lines[b.from]
	indent := line[:len(line)-len(strings.TrimLeft(line, " "))] + "  "
	lines := []string{line}
	if len(items(b.value)) > 0 {
		if b.value.Kind != yaml.SequenceNode || b.value.Style&yaml.FlowStyle != 0 {
			return "", ErrFrontmatter
		}
		starts := make([]int, len(b.value.Content)+1)
		for i, node := range b.value.Content {
			starts[i] = node.Line - 1
			if starts[i] <= b.from || !strings.HasPrefix(strings.TrimSpace(b.lines[starts[i]]), "-") {
				return "", ErrFrontmatter
			}
		}
		starts[len(starts)-1] = b.to
		first := b.lines[starts[0]]
		indent = first[:len(first)-len(strings.TrimLeft(first, " "))]
		lines = slices.Clone(b.lines[b.from:starts[0]])
		for i := range b.value.Content {
			entry := b.lines[starts[i]:starts[i+1]]
			if !slices.Contains(drop, i) {
				lines = append(lines, entry...)
			} else if commented(b.value.Content[i]) || slices.ContainsFunc(entry, loose) {
				return "", ErrFrontmatter
			}
		}
	}
	for _, source := range added {
		lines = append(lines, item(indent, source)...)
	}
	if expected == 0 {
		if strings.Contains(lines[0], "#") || len(lines) > 1 {
			return "", ErrFrontmatter
		}
		lines = nil
	}
	return check(b.replace(b.from, b.to, lines...))
}
