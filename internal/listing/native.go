// Package listing writes an Agent's native skill listing limit, such as Claude
// Code's skillListingBudgetFraction, from a target's skills.listing_budget.
// It owns only the one key it writes and records that ownership, so a value
// someone else set is reported instead of overwritten.
package listing

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"github.com/pelletier/go-toml/v2/unstable"
	"github.com/tailscale/hujson"
)

// FormatValue is the canonical text of a listing limit, used to compare and
// record values independently of how a file spells them.
func FormatValue(v float64) string {
	return strconv.FormatFloat(v, 'g', -1, 64)
}

func isTOML(path string) bool {
	return strings.EqualFold(filepath.Ext(path), ".toml")
}

// readFile returns a native file's bytes, or nil when it does not exist. It
// refuses symlinks and other non-regular files, like the hooks and MCP writers.
func readFile(path string) ([]byte, os.FileMode, error) {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		// A new file is private, like the MCP writer's: the Agent may later
		// keep tokens or credentials in it.
		return nil, 0o600, nil
	}
	if err != nil {
		return nil, 0, err
	}
	if !info.Mode().IsRegular() {
		return nil, 0, fmt.Errorf("%s must be a regular file, not a symlink or directory", path)
	}
	data, err := os.ReadFile(path)
	return data, info.Mode().Perm(), err
}

// currentValue reads the key from a file's bytes. present is false when the
// file or the key does not exist.
func currentValue(path string, data []byte, key string) (value string, present bool, err error) {
	if len(bytes.TrimSpace(data)) == 0 {
		return "", false, nil
	}
	parts := strings.Split(key, ".")
	var doc map[string]any
	if isTOML(path) {
		if err := toml.Unmarshal(data, &doc); err != nil {
			return "", false, fmt.Errorf("cannot parse %s: %w", path, err)
		}
	} else {
		standard, err := hujson.Standardize(append([]byte(nil), data...))
		if err != nil {
			return "", false, fmt.Errorf("cannot parse %s: %w", path, err)
		}
		if err := json.Unmarshal(standard, &doc); err != nil {
			return "", false, fmt.Errorf("cannot parse %s: %w", path, err)
		}
	}
	var node any = doc
	for _, part := range parts {
		table, ok := node.(map[string]any)
		if !ok {
			return "", false, nil
		}
		if node, ok = table[part]; !ok {
			return "", false, nil
		}
	}
	switch v := node.(type) {
	case float64:
		return FormatValue(v), true, nil
	case int64:
		return FormatValue(float64(v)), true, nil
	case string:
		// Quoted, so a number written as a string never matches a number.
		return strconv.Quote(v), true, nil
	default:
		return fmt.Sprint(v), true, nil
	}
}

// setValue returns data with key set to value, keeping every other byte.
// createdTable reports a TOML table added for the key.
func setValue(path string, data []byte, key string, value float64, unit string) (out []byte, createdTable bool, err error) {
	if isTOML(path) {
		return setTOML(data, key, value, unit)
	}
	out, err = setJSON(data, key, value)
	return out, false, err
}

// removeValue returns data without key. dropTable also removes the key's
// table when skillshare created it and nothing else is left in it.
func removeValue(path string, data []byte, key string, dropTable bool) ([]byte, error) {
	if isTOML(path) {
		return removeTOML(data, key, dropTable)
	}
	return removeJSON(data, key)
}

// JSON: one top-level member of a settings file such as Claude Code's
// settings.json. Comments and formatting of the other members stay.

func setJSON(data []byte, key string, value float64) ([]byte, error) {
	if strings.Contains(key, ".") {
		return nil, fmt.Errorf("nested JSON keys are not supported: %s", key)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		data = []byte("{}\n")
	}
	v, err := hujson.Parse(data)
	if err != nil {
		return nil, err
	}
	root, ok := v.Value.(*hujson.Object)
	if !ok {
		return nil, fmt.Errorf("the file is not a JSON object")
	}
	literal := hujson.Value{Value: hujson.Literal(FormatValue(value))}
	if m := jsonMember(root, key); m != nil {
		literal.BeforeExtra = m.Value.BeforeExtra
		literal.AfterExtra = m.Value.AfterExtra
		m.Value = literal
	} else {
		before := "\n" + jsonIndent(root)
		if len(root.Members) == 0 {
			// Comments inside an empty object stay above the new member.
			before = strings.TrimRight(string(root.AfterExtra), " \t\r\n") + before
			root.AfterExtra = hujson.Extra("\n")
		}
		name := hujson.Value{BeforeExtra: hujson.Extra(before), Value: hujson.String(key)}
		literal.BeforeExtra = hujson.Extra(" ")
		root.Members = append(root.Members, hujson.ObjectMember{Name: name, Value: literal})
	}
	return finishJSON(v, data)
}

func removeJSON(data []byte, key string) ([]byte, error) {
	v, err := hujson.Parse(data)
	if err != nil {
		return nil, err
	}
	root, ok := v.Value.(*hujson.Object)
	if !ok {
		return nil, fmt.Errorf("the file is not a JSON object")
	}
	for i := range root.Members {
		if jsonName(root.Members[i].Name) != key {
			continue
		}
		// Comments before the key belong to the previous line or section, so
		// they move to whatever follows it.
		kept := keptComments(root.Members[i].Name.BeforeExtra)
		root.Members = append(root.Members[:i], root.Members[i+1:]...)
		if i < len(root.Members) {
			next := &root.Members[i].Name
			next.BeforeExtra = append(hujson.Extra(endComments(kept, next.BeforeExtra)), next.BeforeExtra...)
			break
		}
		after := hujson.Extra(endComments(kept, root.AfterExtra))
		if i > 0 {
			// The new last member keeps no trailing comma: hujson writes one
			// when its value has anything after it.
			last := &root.Members[i-1].Value
			after = append(append(hujson.Extra(nil), last.AfterExtra...), after...)
			last.AfterExtra = nil
		}
		root.AfterExtra = append(after, root.AfterExtra...)
		break
	}
	return finishJSON(v, data)
}

func finishJSON(v hujson.Value, original []byte) ([]byte, error) {
	out := v.Pack()
	if bytes.HasSuffix(original, []byte("\n")) && !bytes.HasSuffix(out, []byte("\n")) {
		out = append(out, '\n')
	}
	if bytes.Contains(original, []byte("\r\n")) {
		out = bytes.ReplaceAll(bytes.ReplaceAll(out, []byte("\r\n"), []byte("\n")), []byte("\n"), []byte("\r\n"))
	}
	if _, err := hujson.Parse(out); err != nil {
		return nil, fmt.Errorf("edited JSON does not parse: %w", err)
	}
	return out, nil
}

// keptComments is the part of a removed member's leading extra that holds
// comments, without the line break and indentation that led to the member.
func keptComments(extra hujson.Extra) string {
	s := string(extra)
	if strings.TrimSpace(s) == "" {
		return ""
	}
	return strings.TrimRight(s, " \t\r\n")
}

// endComments ends kept comments with a line break when a line comment would
// otherwise run into the text that follows on the same line.
func endComments(kept string, following hujson.Extra) string {
	if strings.Contains(kept, "//") && !strings.HasPrefix(strings.TrimLeft(string(following), " \t"), "\n") && !strings.HasPrefix(strings.TrimLeft(string(following), " \t"), "\r\n") {
		return kept + "\n"
	}
	return kept
}

func jsonName(v hujson.Value) string {
	if lit, ok := v.Value.(hujson.Literal); ok {
		return lit.String()
	}
	return ""
}

func jsonMember(obj *hujson.Object, name string) *hujson.ObjectMember {
	for i := range obj.Members {
		if jsonName(obj.Members[i].Name) == name {
			return &obj.Members[i]
		}
	}
	return nil
}

// jsonIndent reuses the file's indent unit, two spaces for an empty object.
func jsonIndent(root *hujson.Object) string {
	if len(root.Members) > 0 {
		before := string(root.Members[0].Name.BeforeExtra)
		if i := strings.LastIndex(before, "\n"); i >= 0 {
			if ws := before[i+1:]; ws != "" && strings.TrimLeft(ws, " \t") == "" {
				return ws
			}
		}
	}
	return "  "
}

// TOML: one key of a table, written as "key = value" under "[table]", such as
// Codex's [skills] max_context_tokens. Other lines stay byte for byte.

type tomlKeyLine struct {
	start, end int // the key's line, including its newline
	keyEnd     int // where the key itself ends, before " = value"
}

type tomlLayout struct {
	tableHeader *tomlKeyLine // the [table] line
	tableEnd    int          // where the table's lines end
	keyLine     *tomlKeyLine // the key's line inside the table or as a dotted root key
	tableKeys   int          // key/value lines inside the table
	// rootDottedEnd is the end of the last "table.other = ..." line at the
	// root, which defines the table without a header; 0 when there is none.
	rootDottedEnd int
}

func lineBounds(data []byte, offset int) tomlKeyLine {
	start := bytes.LastIndexByte(data[:offset], '\n') + 1
	end := len(data)
	if i := bytes.IndexByte(data[offset:], '\n'); i >= 0 {
		end = offset + i + 1
	}
	return tomlKeyLine{start: start, end: end}
}

func layoutTOML(data []byte, table, key string) (tomlLayout, error) {
	var parser unstable.Parser
	parser.Reset(data)
	layout := tomlLayout{tableEnd: -1}
	var current []string
	for parser.NextExpression() {
		expr := parser.Expression()
		if expr.Kind != unstable.Table && expr.Kind != unstable.ArrayTable && expr.Kind != unstable.KeyValue {
			continue
		}
		var keys []string
		first, keyEnd := -1, -1
		it := expr.Key()
		for it.Next() {
			node := it.Node()
			if first == -1 {
				first = int(node.Raw.Offset)
			}
			keyEnd = int(node.Raw.Offset + node.Raw.Length)
			keys = append(keys, string(node.Data))
		}
		if first < 0 {
			continue
		}
		line := lineBounds(data, first)
		line.keyEnd = keyEnd
		if expr.Kind != unstable.KeyValue {
			if layout.tableHeader != nil && layout.tableEnd < 0 {
				layout.tableEnd = line.start
			}
			current = keys
			if len(keys) == 1 && keys[0] == table {
				if expr.Kind == unstable.ArrayTable {
					return layout, fmt.Errorf("[[%s]] is an array of tables; skillshare cannot set %s.%s in it", table, table, key)
				}
				h := line
				layout.tableHeader = &h
			}
			continue
		}
		inTable := len(current) == 1 && current[0] == table
		switch {
		case inTable && len(keys) == 1 && keys[0] == key:
			l := line
			layout.keyLine = &l
			layout.tableKeys++
		case inTable:
			layout.tableKeys++
		case len(current) == 0 && len(keys) >= 1 && keys[0] == table:
			if len(keys) == 1 {
				return layout, fmt.Errorf("%s is an inline table; write it as a [%s] table so skillshare can set %s in it", table, table, key)
			}
			if len(keys) == 2 && keys[1] == key {
				l := line
				layout.keyLine = &l
			}
			layout.rootDottedEnd = line.end
		}
	}
	if err := parser.Error(); err != nil {
		return layout, fmt.Errorf("cannot parse the file: %w", err)
	}
	if layout.tableHeader != nil && layout.tableEnd < 0 {
		layout.tableEnd = len(data)
	}
	return layout, nil
}

func tomlParts(key string) (string, string, error) {
	parts := strings.Split(key, ".")
	if len(parts) != 2 {
		return "", "", fmt.Errorf("only table.key TOML keys are supported: %s", key)
	}
	return parts[0], parts[1], nil
}

func tomlNumber(value float64, unit string) string {
	if unit != "fraction" && value == math.Trunc(value) {
		return strconv.FormatInt(int64(value), 10)
	}
	return FormatValue(value)
}

func setTOML(data []byte, key string, value float64, unit string) (out []byte, createdTable bool, err error) {
	table, name, err := tomlParts(key)
	if err != nil {
		return nil, false, err
	}
	layout, err := layoutTOML(data, table, name)
	if err != nil {
		return nil, false, err
	}
	nl := "\n"
	if bytes.Contains(data, []byte("\r\n")) {
		nl = "\r\n"
	}
	number := tomlNumber(value, unit)
	var buf bytes.Buffer
	switch {
	case layout.keyLine != nil:
		// Only the value changes: indentation and a trailing comment stay.
		start, end, err := tomlValueSpan(data, *layout.keyLine)
		if err != nil {
			return nil, false, err
		}
		buf.Write(data[:start])
		buf.WriteString(number)
		buf.Write(data[end:])
	case layout.tableHeader != nil:
		header := *layout.tableHeader
		buf.Write(data[:header.end])
		if header.end == len(data) && !bytes.HasSuffix(data, []byte("\n")) {
			buf.WriteString(nl)
		}
		buf.WriteString(name + " = " + number + nl)
		buf.Write(data[header.end:])
	case layout.rootDottedEnd > 0:
		// Dotted keys already define the table, so a [table] header would
		// define it twice; add one more dotted key next to them.
		buf.Write(data[:layout.rootDottedEnd])
		if !bytes.HasSuffix(data[:layout.rootDottedEnd], []byte("\n")) {
			buf.WriteString(nl)
		}
		buf.WriteString(table + "." + name + " = " + number + nl)
		buf.Write(data[layout.rootDottedEnd:])
	default:
		createdTable = true
		buf.Write(data)
		if len(data) > 0 && !bytes.HasSuffix(data, []byte("\n")) {
			buf.WriteString(nl)
		}
		if len(bytes.TrimSpace(data)) > 0 {
			buf.WriteString(nl)
		}
		buf.WriteString("[" + table + "]" + nl + name + " = " + number + nl)
	}
	var check map[string]any
	if err := toml.Unmarshal(buf.Bytes(), &check); err != nil {
		return nil, false, fmt.Errorf("edited TOML does not parse: %w", err)
	}
	return buf.Bytes(), createdTable, nil
}

// tomlValueSpan finds the value of a "key = value" line: after the key and the
// equals sign, up to whitespace or a comment. skillshare only rewrites a value
// it wrote itself, which is a bare number.
func tomlValueSpan(data []byte, line tomlKeyLine) (int, int, error) {
	i := line.keyEnd
	for i < line.end && (data[i] == ' ' || data[i] == '\t') {
		i++
	}
	if i >= line.end || data[i] != '=' {
		return 0, 0, fmt.Errorf("cannot find the value of the key on its line")
	}
	i++
	for i < line.end && (data[i] == ' ' || data[i] == '\t') {
		i++
	}
	start := i
	for i < line.end && !strings.ContainsRune(" \t\r\n#", rune(data[i])) {
		i++
	}
	if start == i {
		return 0, 0, fmt.Errorf("cannot find the value of the key on its line")
	}
	return start, i, nil
}

func removeTOML(data []byte, key string, dropTable bool) ([]byte, error) {
	table, name, err := tomlParts(key)
	if err != nil {
		return nil, err
	}
	layout, err := layoutTOML(data, table, name)
	if err != nil {
		return nil, err
	}
	if layout.keyLine == nil {
		return data, nil
	}
	start, end := layout.keyLine.start, layout.keyLine.end
	if dropTable && layout.tableHeader != nil && layout.tableKeys == 1 &&
		layout.keyLine.start >= layout.tableHeader.start && layout.keyLine.start < layout.tableEnd &&
		len(bytes.TrimSpace(data[layout.tableHeader.end:layout.tableEnd])) == len(bytes.TrimSpace(data[start:end])) {
		start, end = layout.tableHeader.start, layout.tableEnd
		// Take the blank line that setTOML put before a new table.
		trimmed := bytes.TrimRight(data[:start], "\r\n")
		if len(trimmed) < start {
			if blank := data[len(trimmed):start]; bytes.Count(blank, []byte("\n")) >= 2 {
				start = len(trimmed) + bytes.IndexByte(blank, '\n') + 1
			}
		}
	}
	out := append(append([]byte(nil), data[:start]...), data[end:]...)
	var check map[string]any
	if err := toml.Unmarshal(out, &check); err != nil {
		return nil, fmt.Errorf("edited TOML does not parse: %w", err)
	}
	return out, nil
}
