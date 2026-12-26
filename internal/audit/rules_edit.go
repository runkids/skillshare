package audit

import (
	"reflect"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// editRulesText applies the difference between a rules file and want to its
// text, so the comments and the layout of everything else stay as the user
// wrote them. ok is false when the file is laid out in a way this cannot edit;
// the result is parsed again, so ok never comes with other content than want.
func editRulesText(data []byte, want *rulesFile) (out []byte, ok bool) {
	old, err := parseRulesFile(data)
	if err != nil {
		return nil, false
	}
	out = data
	if !equalBool(old.Builtin, want.Builtin) {
		if out, ok = editBuiltinKey(out, want.Builtin); !ok {
			return nil, false
		}
	}
	if !equalRules(old.Rules, want.Rules) {
		if out, ok = editRuleList(out, want.Rules); !ok {
			return nil, false
		}
	}
	got, err := parseRulesFile(out)
	return out, err == nil && equalBool(got.Builtin, want.Builtin) && equalRules(got.Rules, want.Rules)
}

func equalBool(a, b *bool) bool {
	return (a == nil) == (b == nil) && (a == nil || *a == *b)
}

func equalRules(a, b []yamlRule) bool {
	return len(a) == len(b) && (len(a) == 0 || reflect.DeepEqual(a, b))
}

// editBuiltinKey sets the top-level `builtin` key, or removes it for nil. A new
// key goes in front of the first one.
func editBuiltinKey(data []byte, want *bool) ([]byte, bool) {
	var doc yaml.Node
	if yaml.Unmarshal(data, &doc) != nil {
		return nil, false
	}
	if len(doc.Content) == 0 && want != nil { // only comments
		text := string(data)
		if text != "" && !strings.HasSuffix(text, "\n") {
			text += "\n"
		}
		return []byte(text + "builtin: " + strconv.FormatBool(*want) + "\n"), true
	}
	if len(doc.Content) != 1 {
		return nil, false
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode || root.Style&yaml.FlowStyle != 0 || len(root.Content) == 0 {
		return nil, false
	}
	lines := strings.SplitAfter(string(data), "\n")
	for i := 0; i+1 < len(root.Content); i += 2 {
		key, value := root.Content[i], root.Content[i+1]
		if key.Value != "builtin" {
			continue
		}
		at, col := key.Line-1, value.Column-1
		if value.Line != key.Line || value.Value == "" || !strings.HasPrefix(lines[at][min(col, len(lines[at])):], value.Value) {
			return nil, false
		}
		if want == nil {
			lines = slices.Delete(lines, at, at+1)
		} else {
			lines[at] = lines[at][:col] + strconv.FormatBool(*want) + lines[at][col+len(value.Value):]
		}
		return []byte(strings.Join(lines, "")), true
	}
	if want != nil {
		first := root.Content[0]
		indent := strings.Repeat(" ", first.Column-1)
		lines = slices.Insert(lines, first.Line-1, indent+"builtin: "+strconv.FormatBool(*want)+"\n")
	}
	return []byte(strings.Join(lines, "")), true
}

// openRuleList gives a file without rules a `rules:` line to add them under: the
// switch alone writes `rules: []`, and a file that only sets it has no such key.
func openRuleList(data []byte) []byte {
	var f map[string]any
	if yaml.Unmarshal(data, &f) != nil {
		return data
	}
	text := string(data)
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	if _, found := f["rules"]; !found {
		return []byte(text + "rules:\n")
	}
	lines := strings.SplitAfter(text, "\n")
	for i, line := range lines {
		if rest, found := strings.CutPrefix(line, "rules: []"); found {
			lines[i] = "rules:" + rest
		}
	}
	return []byte(strings.Join(lines, ""))
}

// editRuleList applies the difference between the rules in data and want.
func editRuleList(data []byte, want []yamlRule) (out []byte, ok bool) {
	data = openRuleList(data)
	old, err := parseRulesYAML(data)
	if err != nil {
		return nil, false
	}
	var doc yaml.Node
	if yaml.Unmarshal(data, &doc) != nil || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, false
	}
	text := string(data)
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	lines := strings.SplitAfter(text, "\n")
	lines = lines[:len(lines)-1]

	// Where the list starts, and where the section after it does.
	var key, list *yaml.Node
	limit := len(lines)
	for i := 0; i+1 < len(doc.Content[0].Content); i += 2 {
		k := doc.Content[0].Content[i]
		if key != nil {
			limit = k.Line - 1
			break
		}
		if k.Value == "rules" {
			key, list = k, doc.Content[0].Content[i+1]
		}
	}
	if key == nil || strings.TrimSpace(strings.SplitN(lines[key.Line-1], "#", 2)[0]) != "rules:" || len(list.Content) != len(old) {
		return nil, false
	}

	type span struct{ start, end int }
	spans := make([]span, len(old))
	for i, item := range list.Content {
		start := item.Line - 1
		if item.Kind != yaml.MappingNode || item.Style&yaml.FlowStyle != 0 || !strings.HasPrefix(strings.TrimSpace(lines[start]), "- ") {
			return nil, false
		}
		end := limit
		if i+1 < len(list.Content) {
			end = list.Content[i+1].Line - 1
		}
		// The comments in front of the next rule are not part of this one.
		for end > start+1 && isBlankOrComment(lines[end-1]) {
			end--
		}
		spans[i] = span{start, end}
	}

	// The mutations change, remove or append rules, but never reorder them.
	kept := make([]int, len(old)) // index into want, or -1
	next := 0
	for i, r := range old {
		kept[i] = -1
		if next < len(want) && want[next].ID == r.ID && want[next].Pattern == r.Pattern {
			kept[i] = next
			next++
		}
	}

	// From the end, so the line numbers before it stay valid.
	at, indent := key.Line, "  "
	if n := len(spans); n > 0 {
		at = spans[n-1].end
		first := lines[spans[n-1].start]
		indent = first[:strings.Index(first, "-")]
	}
	var added []string
	for _, r := range want[next:] {
		added = append(added, indent+"- "+strings.Join(ruleFields(r), "\n"+indent+"  ")+"\n")
	}
	lines = slices.Insert(lines, at, added...)
	for i := len(old) - 1; i >= 0; i-- {
		if kept[i] < 0 {
			lines = slices.Delete(lines, spans[i].start, spans[i].end)
			continue
		}
		if lines, ok = editRule(lines, list.Content[i], spans[i].end, old[i], want[kept[i]]); !ok {
			return nil, false
		}
	}

	return []byte(strings.Join(lines, "")), true
}

// editRule sets the fields the mutations change, enabled and severity, in the
// lines of one rule that end before end.
func editRule(lines []string, item *yaml.Node, end int, old, want yamlRule) ([]string, bool) {
	enabled := func(r yamlRule) string {
		if r.Enabled == nil {
			return ""
		}
		return strconv.FormatBool(*r.Enabled)
	}
	for _, f := range []struct{ name, old, want string }{
		{"severity", old.Severity, want.Severity}, {"enabled", enabled(old), enabled(want)},
	} {
		if f.old == f.want {
			continue
		}
		i := 0
		for i < len(item.Content) && item.Content[i].Value != f.name {
			i += 2
		}
		if i >= len(item.Content) {
			lines = slices.Insert(lines, end, strings.Repeat(" ", item.Column-1)+f.name+": "+f.want+"\n")
			end++
			continue
		}
		value := item.Content[i+1]
		at, col := value.Line-1, value.Column-1
		size := len(value.Value)
		if value.Style&(yaml.DoubleQuotedStyle|yaml.SingleQuotedStyle) != 0 {
			size += 2
		}
		line := lines[at]
		switch {
		case f.want != "" && col+size < len(line) && strings.Contains(line[col:col+size], value.Value):
			lines[at] = line[:col] + f.want + line[col+size:]
		case f.want == "" && strings.HasPrefix(strings.TrimSpace(line), f.name+":"):
			lines[at] = "" // deleting it would move the lines the other field is on
		default:
			return nil, false
		}
	}
	return lines, true
}

// ruleFields are the lines of a rule the mutations append.
func ruleFields(r yamlRule) []string {
	var fields []string
	if r.ID != "" {
		fields = append(fields, "id: "+r.ID)
	}
	if r.Pattern != "" {
		fields = append(fields, "pattern: "+r.Pattern)
	}
	if r.Severity != "" {
		fields = append(fields, "severity: "+r.Severity)
	}
	if r.Enabled != nil {
		fields = append(fields, "enabled: "+strconv.FormatBool(*r.Enabled))
	}
	return fields
}

func isBlankOrComment(line string) bool {
	line = strings.TrimSpace(line)
	return line == "" || strings.HasPrefix(line, "#")
}
