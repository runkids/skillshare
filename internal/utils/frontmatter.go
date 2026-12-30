package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// IsRootFrontmatterLine reports whether a nonblank, noncomment line shares the
// first content line's indentation. Initialize *indent to -1 for each
// frontmatter block.
func IsRootFrontmatterLine(raw string, indent *int) bool {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed[0] == '#' {
		return false
	}
	lineIndent := len(raw) - len(strings.TrimLeft(raw, " \t"))
	if *indent < 0 {
		*indent = lineIndent
	}
	return lineIndent == *indent
}

// ParseSkillName reads the SKILL.md and extracts the top-level "name" from frontmatter.
// It reads line by line and stops at a plain top-level name line ("name", 'name' and
// name : count; top-level keys share the first key's indent). Any other form YAML
// allows (flow mapping, block scalar, alias, merge key, explicit key, ...) leaves the
// scan without a name, and then the whole block is decoded.
func ParseSkillName(skillPath string) (string, error) {
	name, literal, indent := "", "", -1
	path := filepath.Join(skillPath, "SKILL.md")
	err := scanLenientBlock(path, func(raw []byte) bool {
		line := string(raw)
		trimmed := strings.TrimLeft(line, " \t")
		if !IsRootFrontmatterLine(line, &indent) {
			return true
		}
		key, value, ok := strings.Cut(trimmed, ":")
		if !ok || strings.Trim(strings.TrimSpace(key), `"'`) != "name" {
			return true
		}
		if v := strings.TrimSpace(value); v != "" && strings.ContainsRune("*|>&!", rune(v[0])) {
			return false // alias, block scalar, anchor or tag: decode the whole block
		}
		// The line alone decodes quotes and a trailing comment. When it does not decode to
		// a string (a multi-line quoted scalar, a number), the whole block is decoded, and
		// the line read as is is kept for frontmatter YAML rejects.
		var fm map[string]any
		if yaml.Unmarshal([]byte("name:"+value), &fm) == nil {
			if v, isString := fm["name"].(string); isString {
				name = v
				return false
			}
		}
		literal = strings.Trim(strings.TrimSpace(value), `"'`)
		return false
	})
	if err != nil || name != "" {
		return name, err
	}
	raw, err := readLenientBlock(path)
	if err != nil {
		return "", err
	}
	if name, isString := decodeFrontmatter(raw)["name"].(string); isString {
		return name, nil
	}
	return literal, nil
}

// isYAMLBlockIndicator returns true for YAML block scalar indicators (>, >-, >+, |, |-, |+).
func isYAMLBlockIndicator(s string) bool {
	switch s {
	case ">", ">-", ">+", "|", "|-", "|+":
		return true
	}
	return false
}

// resolveField looks up a field in the frontmatter map.
// Priority: metadata.<field> > top-level <field>.
// The boolean distinguishes an explicit null from an absent field.
func resolveField(fm map[string]any, field string) (any, bool) {
	if md, ok := fm["metadata"].(map[string]any); ok {
		if val, ok := md[field]; ok {
			return val, true
		}
	}
	val, ok := fm[field]
	return val, ok
}

// ParseFrontmatterList reads a SKILL.md file and extracts a YAML list field from frontmatter.
// Supports both inline [a, b] and block (- a\n- b) formats.
// Returns nil when the field is absent or the file cannot be read.
func ParseFrontmatterList(filePath, field string) []string {
	raw, err := readLenientBlock(filePath)
	if err != nil {
		return nil
	}
	return stringList(raw, decodeFrontmatter(raw), field)
}

// ParseAgentRouting reads the target restrictions and the shape of the
// top-level tools field in one pass. Nested metadata is not an Agent option.
func ParseAgentRouting(path string) (targets []string, nonMappingTools bool) {
	raw, err := readLenientBlock(path)
	if err != nil {
		return nil, false
	}
	fm := decodeFrontmatter(raw)
	tools, present := fm["tools"]
	_, mapping := tools.(map[string]any)
	return stringList(raw, fm, "targets"), present && !mapping
}

// ParseFrontmatterListFromBytes parses a YAML list field from pre-read content.
// Same as ParseFrontmatterList but avoids re-reading the file.
func ParseFrontmatterListFromBytes(content []byte, field string) []string {
	raw := locateFrontmatter(content, lenientBlock).withoutLastNewline()
	return stringList(raw, decodeFrontmatter(raw), field)
}

// Only use this hint when YAML decoding failed. Never infer a destination
// from a broken document.
var targetsKey = regexp.MustCompile(`(?m)(?:^|[,{])[ \t]*(?:targets|"targets"|'targets')[ \t]*:`)

// A nil targets list means unrestricted. A non-nil empty slice reserves an
// unreadable restriction so discovery cannot silently route it to every tool.
func stringList(raw []byte, fm map[string]any, field string) []string {
	value, present := resolveField(fm, field)
	if field == "targets" {
		if (fm == nil && targetsKey.Match(raw)) || (present && value == nil) {
			return []string{}
		}
		switch v := value.(type) {
		case string:
			v = strings.TrimSpace(v)
			if v == "" {
				return []string{}
			}
			return []string{v}
		case []any, nil:
		default:
			return []string{}
		}
	}
	list, _ := value.([]any)
	var result []string
	for _, item := range list {
		s, ok := item.(string)
		if field == "targets" && (!ok || strings.TrimSpace(s) == "") {
			return []string{}
		}
		if ok {
			result = append(result, s)
		}
	}
	return result
}

// decodeFrontmatter decodes the block a lenient reader found. It is nil when the block
// is empty or not a YAML mapping.
func decodeFrontmatter(raw []byte) map[string]any {
	var fm map[string]any
	if err := yaml.Unmarshal(raw, &fm); err != nil {
		return nil
	}
	return fm
}

// ParseFrontmatterMap returns the complete YAML frontmatter of SKILL.md content.
// The Agent Skills format requires the file to begin with it, closed by a second ---.
func ParseFrontmatterMap(content []byte) (map[string]any, error) {
	block := locateFrontmatter(content, strictBlock)
	if !block.open {
		return nil, fmt.Errorf("no frontmatter at the start")
	}
	if !block.closed {
		return nil, fmt.Errorf("unclosed frontmatter: no closing ---")
	}
	if len(bytes.TrimSpace(block.raw)) == 0 {
		return nil, fmt.Errorf("no frontmatter")
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(block.raw, &doc); err != nil {
		return nil, fmt.Errorf("invalid frontmatter: %w", err)
	}
	normalizeCoreScalars(&doc)
	var fm map[string]any
	if err := doc.Decode(&fm); err != nil {
		return nil, fmt.Errorf("invalid frontmatter: %w", err)
	}
	// A non-string key decodes to map[any]any, which JSON cannot carry.
	if _, err := json.Marshal(fm); err != nil {
		return nil, fmt.Errorf("frontmatter JSON cannot carry: %w", err)
	}
	return fm, nil
}

// ParseFrontmatterFields reads a SKILL.md file once and returns the values of
// multiple frontmatter fields. This avoids opening the same file repeatedly
// when multiple fields are needed (e.g. description + license).
// A dotted field such as "metadata.version" reads that nested scalar exactly as
// written, so an unquoted 1.10 stays "1.10". Other fields are top-level scalars.
// Use ParseFrontmatterMap for the complete structured frontmatter, including nested values.
func ParseFrontmatterFields(filePath string, fields []string) map[string]string {
	result := make(map[string]string, len(fields))
	if len(fields) == 0 {
		return result
	}

	raw, err := readLenientBlock(filePath)
	if err != nil {
		return result
	}
	fm := decodeFrontmatter(raw)
	var doc *yaml.Node // parsed on the first dotted field

	for _, field := range fields {
		if parent, key, nested := strings.Cut(field, "."); nested {
			if fm == nil {
				continue
			}
			if doc == nil {
				doc = &yaml.Node{}
				_ = yaml.Unmarshal(raw, doc) // fm decoded, so raw parses
			}
			if len(doc.Content) == 0 {
				continue
			}
			// mappingValue walks Content in pairs, so a list must not stand in for a mapping.
			p := mappingValue(doc.Content[0], parent)
			if p == nil || p.Kind != yaml.MappingNode {
				continue
			}
			if v := mappingValue(p, key); v != nil && v.Kind == yaml.ScalarNode && v.Tag != "!!null" {
				result[field] = v.Value
			}
			continue
		}
		val, ok := fm[field]
		if !ok || val == nil {
			continue
		}
		switch v := val.(type) {
		case string:
			result[field] = v
		case int:
			result[field] = fmt.Sprintf("%d", v)
		case float64:
			result[field] = fmt.Sprintf("%g", v)
		case bool:
			result[field] = fmt.Sprintf("%t", v)
		}
	}

	return result
}

// ReadSkillBody reads a file and returns everything after the YAML frontmatter.
// If no frontmatter is present, the entire content is returned.
// Returns "" on read error.
func ReadSkillBody(filePath string) string {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return ""
	}

	block := locateFrontmatter(scanLines(data), bodyBlock)
	if !block.open {
		return strings.TrimSpace(string(data))
	}
	if !block.closed {
		return ""
	}
	return strings.TrimSpace(string(block.body))
}

// ParseFrontmatterField reads a SKILL.md file and extracts the value of a given frontmatter field.
// It supports both inline values and YAML block scalars (>, >-, |, |-).
func ParseFrontmatterField(filePath, field string) string {
	prefix := field + ":"
	indent := -1
	val := ""
	var blockParts []string // set once val is a block scalar indicator
	err := scanLenientBlock(filePath, func(raw []byte) bool {
		if blockParts != nil {
			// The block scalar continues while lines are indented
			if len(raw) > 0 && (raw[0] == ' ' || raw[0] == '\t') {
				blockParts = append(blockParts, strings.TrimSpace(string(raw)))
				return true
			}
			return false
		}
		rawLine := string(raw)
		line := strings.TrimSpace(rawLine)
		if !IsRootFrontmatterLine(rawLine, &indent) || !strings.HasPrefix(line, prefix) {
			return true
		}
		val = strings.TrimSpace(strings.SplitN(line, ":", 2)[1])
		if isYAMLBlockIndicator(val) {
			blockParts = []string{}
			return true
		}
		return false
	})
	if err != nil {
		return ""
	}
	if blockParts != nil {
		return strings.Join(blockParts, " ")
	}
	return strings.Trim(val, `"'`)
}
