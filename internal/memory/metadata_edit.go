package memory

import (
	"errors"
	"reflect"
	"strings"

	"gopkg.in/yaml.v3"
	"skillshare/internal/utils"
)

// ErrFrontmatter refuses an edit that could change something else in the block.
var ErrFrontmatter = errors.New("this note's frontmatter cannot be changed safely; edit it by hand")

// metaEdit sets key to a value written as YAML, or removes it.
type metaEdit struct {
	key, value string
	remove     bool
}

// editMeta changes only the lines of the named keys. New keys go last, so
// removing them again gives the same bytes. It adds the block when the note has
// none and removes it once nothing is left in it. The result is read back:
// every other key must still hold the same value.
func editMeta(content string, edits ...metaEdit) (string, error) {
	eol := "\n"
	if strings.Contains(content, "\r\n") {
		eol = "\r\n"
	}
	fm, found := splitFrontmatter(content)
	var mapping *yaml.Node
	if found {
		var broken bool
		if mapping, broken = yamlMapping(content[fm.start:fm.end]); broken {
			return "", ErrFrontmatter
		}
	}
	if mapping == nil {
		bom, rest := utils.SplitBOM(content)
		content = bom + "---" + eol + "---" + eol + rest
		at := len(bom) + 3 + len(eol)
		fm = frontmatter{open: len(bom), start: at, end: at, body: at + 3 + len(eol)}
	} else if mapping.Style&yaml.FlowStyle != 0 {
		return "", ErrFrontmatter
	}
	before, ok := decodeMapping(content[fm.start:fm.end])
	if !ok {
		return "", ErrFrontmatter
	}
	block := content[fm.start:fm.end]
	for _, edit := range edits {
		if block, ok = editKey(block, edit, eol); !ok {
			return "", ErrFrontmatter
		}
	}
	after, ok := decodeMapping(block)
	if !ok {
		return "", ErrFrontmatter
	}
	for _, edit := range edits {
		want, valid := decodeMapping(edit.key + ": " + edit.value + "\n")
		value, has := after[edit.key]
		if !valid || has == edit.remove || has && !reflect.DeepEqual(value, want[edit.key]) {
			return "", ErrFrontmatter
		}
		delete(before, edit.key)
		delete(after, edit.key)
	}
	if !reflect.DeepEqual(before, after) {
		return "", ErrFrontmatter
	}
	return putBlock(content, fm, block)
}

// putBlock writes block in place of the one at fm. A block without a key would be
// read as Markdown, so a blank one goes, and one that still holds a comment is
// refused: the comment would show up as a heading of the note.
func putBlock(content string, fm frontmatter, block string) (string, error) {
	if strings.TrimSpace(block) == "" {
		return content[:fm.open] + content[fm.body:], nil
	}
	if mapping, _ := yamlMapping(block); mapping == nil {
		return "", ErrFrontmatter
	}
	return content[:fm.start] + block + content[fm.end:], nil
}

func decodeMapping(block string) (map[string]any, bool) {
	fields := map[string]any{}
	if err := yaml.Unmarshal([]byte(block), &fields); err != nil {
		return nil, false
	}
	if fields == nil {
		fields = map[string]any{}
	}
	return fields, true
}

func editKey(block string, edit metaEdit, eol string) (string, bool) {
	mapping, broken := yamlMapping(block)
	if broken {
		return "", false
	}
	indent := ""
	if mapping != nil {
		for i := 0; i+1 < len(mapping.Content); i += 2 {
			key, value := mapping.Content[i], mapping.Content[i+1]
			if i == 0 {
				indent = strings.Repeat(" ", key.Column-1)
			}
			if key.Value != edit.key {
				continue
			}
			lines := strings.SplitAfter(block, "\n")
			at := key.Line - 1
			if at >= len(lines) {
				return "", false
			}
			if edit.remove {
				return strings.Join(append(lines[:at:at], lines[at+1:]...), ""), true
			}
			from, to, ok := valueSpan(lines[at], key, value)
			if !ok {
				return "", false
			}
			before := lines[at][:from]
			switch {
			case edit.value == "":
				before = strings.TrimSuffix(before, " ")
			case strings.HasSuffix(before, ":"):
				before += " "
			}
			lines[at] = before + edit.value + lines[at][to:]
			return strings.Join(lines, ""), true
		}
	}
	if edit.remove {
		return block, true
	}
	line := indent + edit.key + ":"
	if edit.value != "" {
		line += " " + edit.value
	}
	return block + line + eol, true
}

// valueSpan returns where a one-line scalar stands in the line of its key. Any
// other value is not edited.
func valueSpan(line string, key, value *yaml.Node) (from, to int, ok bool) {
	runes := []rune(line)
	if value.Kind != yaml.ScalarNode || value.Anchor != "" || value.Style&(yaml.LiteralStyle|yaml.FoldedStyle|yaml.TaggedStyle) != 0 || key.Column > len(runes) {
		return 0, 0, false
	}
	if value.Tag == "!!null" && value.Value == "" {
		at := len(string(runes[:key.Column-1])) + len(key.Value)
		return at + 1, at + 1, at < len(line) && line[at] == ':'
	}
	if value.Line != key.Line || value.Column < 1 || value.Column > len(runes) {
		return 0, 0, false
	}
	from = len(string(runes[:value.Column-1]))
	rest := strings.TrimRight(line[from:], "\r\n")
	switch {
	case value.Style&yaml.DoubleQuotedStyle != 0:
		for i := 1; i < len(rest); i++ {
			if rest[i] == '\\' {
				i++
			} else if rest[i] == '"' {
				return from, from + i + 1, true
			}
		}
		return 0, 0, false
	case value.Style&yaml.SingleQuotedStyle != 0:
		for i := 1; i < len(rest); i++ {
			if rest[i] != '\'' {
				continue
			}
			if i+1 < len(rest) && rest[i+1] == '\'' {
				i++
				continue
			}
			return from, from + i + 1, true
		}
		return 0, 0, false
	}
	for _, mark := range []string{" #", "\t#"} {
		if i := strings.Index(rest, mark); i >= 0 {
			rest = rest[:i]
		}
	}
	return from, from + len(strings.TrimRight(rest, " \t")), true
}

// rawValue is the value of key as written, for putting it back unchanged.
func rawValue(content, key string) (raw string, found, ok bool) {
	fm, open := splitFrontmatter(content)
	if !open {
		return "", false, true
	}
	mapping, broken := yamlMapping(content[fm.start:fm.end])
	if broken {
		return "", false, false
	}
	if mapping == nil {
		return "", false, true
	}
	lines := strings.SplitAfter(content[fm.start:fm.end], "\n")
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		k := mapping.Content[i]
		if k.Value != key {
			continue
		}
		if k.Line > len(lines) {
			return "", true, false
		}
		from, to, ok := valueSpan(lines[k.Line-1], k, mapping.Content[i+1])
		if !ok {
			return "", true, false
		}
		return lines[k.Line-1][from:to], true, true
	}
	return "", false, true
}

// quoted writes s as a double-quoted YAML scalar on one line.
func quoted(s string) string {
	node := yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Style: yaml.DoubleQuotedStyle, Value: s}
	out, err := yaml.Marshal(&node)
	if err != nil {
		return `""`
	}
	return strings.TrimSuffix(string(out), "\n")
}
