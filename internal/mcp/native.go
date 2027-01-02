package mcp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"github.com/tailscale/hujson"
	"gopkg.in/yaml.v3"
)

// Native is a parsed target document; edits preserve unrelated source bytes.
type Native struct {
	Target  string
	Entries map[string]map[string]any
	data    []byte
	off     []string // claude-off: the list in file order, for index-based removal
	json    hujson.Value
	yaml    yaml.Node
	// museLegacy marks a Muse settings.json that keeps its servers under mcp_servers alone,
	// which stays so. museStale holds the entries under mcp_servers beside mcpServers, and
	// museShadowed those of them that mcpServers has too. museDrop names the ones the plan
	// found to be Skillshare's own copies, for Edit to remove.
	museLegacy   bool
	museStale    map[string]map[string]any
	museShadowed map[string]map[string]any
	museDrop     map[string]bool
	// openCodeV2 marks an OpenCode config that keeps its servers under mcp.servers;
	// openCodeFlat names any legacy flat entries under mcp beside it.
	openCodeV2   bool
	openCodeFlat map[string]bool
}

// museLegacyKey is the servers key Muse Code's user manual names. Muse still reads it, but a
// settings.json with both it and mcpServers turns MCP off for the session.
const museLegacyKey = "mcp_servers"

// openCodeV2Key is where OpenCode 2 nests servers inside opencode.json.
const openCodeV2Key = "mcp/servers"

// key is where this file keeps its servers.
func (n *Native) key() string {
	if n.museLegacy {
		return museLegacyKey
	}
	if n.openCodeV2 {
		return openCodeV2Key
	}
	return nativeKey(n.Target)
}

// openCodeServersSection reports whether an OpenCode mcp section nests its servers under
// mcp.servers: an object whose values are all objects. A V1 server literally named
// "servers" holds non-object fields such as type, command, url or enabled.
func openCodeServersSection(section map[string]any) bool {
	nested, ok := section["servers"].(map[string]any)
	if !ok {
		return false
	}
	for _, value := range nested {
		if !isObject(value) {
			return false
		}
	}
	return true
}

// claudeOffPrefix names the one destination that is not a map of servers: the list of
// server names Claude Code keeps per project in ~/.claude.json, which /mcp edits. The
// project root rides in the target so a backup can find the list again. Internal only:
// validTarget rejects it, so no source can select it.
const claudeOffPrefix = "claude-off:"

// shownTarget is the Agent a plan reports for a native target.
func shownTarget(target string) string {
	if strings.HasPrefix(target, claudeOffPrefix) {
		return "claude"
	}
	return target
}

func claudeProject(root string) string { return "/projects/" + pointerKey(root) }

func isTOMLTarget(target string) bool { return target == "codex" || target == "grok" }

func isYAMLTarget(target string) bool { return target == "goose" || target == "hermes" }

func nativeKey(target string) string {
	if format, ok := clientFormats[target]; ok {
		return format.key
	}
	if isTOMLTarget(target) {
		return "mcp_servers"
	}
	if openCodeFormat(target) {
		return "mcp"
	}
	if target == "vscode" {
		return "servers"
	}
	return "mcpServers"
}

func uniqueJSON(v *hujson.Value) error {
	if obj, ok := v.Value.(*hujson.Object); ok {
		seen := map[string]bool{}
		for i := range obj.Members {
			member := &obj.Members[i]
			var name string
			literal, ok := member.Name.Value.(hujson.Literal)
			if !ok {
				return fmt.Errorf("invalid JSON property")
			}
			if err := json.Unmarshal(literal, &name); err != nil {
				return fmt.Errorf("invalid JSON property")
			}
			if seen[name] {
				return fmt.Errorf("duplicate JSON property")
			}
			seen[name] = true
			if err := uniqueJSON(&member.Value); err != nil {
				return err
			}
		}
	}
	if arr, ok := v.Value.(*hujson.Array); ok {
		for i := range arr.Elements {
			if err := uniqueJSON(&arr.Elements[i]); err != nil {
				return err
			}
		}
	}
	return nil
}

// ParseNative fails closed on malformed files and duplicate JSON properties.
func ParseNative(target string, data []byte) (*Native, error) {
	root, offList := strings.CutPrefix(target, claudeOffPrefix)
	if !validTarget(target) && !offList {
		return nil, fmt.Errorf("unsupported MCP target")
	}
	n := &Native{Target: target, data: data, Entries: map[string]map[string]any{}}
	var document map[string]any
	if isYAMLTarget(target) {
		if len(data) == 0 {
			data = []byte("{}\n")
			n.data = data
		}
		if err := parseYAML(data, &n.yaml); err != nil {
			return nil, err
		}
		if err := plainYAML(&n.yaml); err != nil {
			return nil, err
		}
		if err := n.yaml.Decode(&document); err != nil {
			return nil, fmt.Errorf("invalid %s YAML configuration", target)
		}
	} else if isTOMLTarget(target) {
		if err := toml.Unmarshal(data, &document); err != nil {
			return nil, fmt.Errorf("invalid TOML; target was not changed")
		}
	} else {
		if len(data) == 0 {
			data = []byte("{}\n")
			n.data = data
		}
		var err error
		n.json, err = hujson.Parse(data)
		if err != nil {
			return nil, fmt.Errorf("invalid JSON/JSONC; target was not changed")
		}
		if err := uniqueJSON(&n.json); err != nil {
			return nil, err
		}
		standard := n.json.Clone()
		standard.Standardize()
		if err := json.Unmarshal(standard.Pack(), &document); err != nil || document == nil {
			return nil, fmt.Errorf("target configuration must be an object")
		}
	}
	if offList {
		projects, _ := document["projects"].(map[string]any)
		project, _ := projects[root].(map[string]any)
		list, _ := project["disabledMcpServers"].([]any)
		for _, raw := range list {
			if name, ok := raw.(string); ok {
				n.off = append(n.off, name)
				n.Entries[name] = map[string]any{}
			}
		}
		return n, nil
	}
	var piEntries map[string]json.RawMessage
	if target == "pi" {
		standard := n.json.Clone()
		standard.Standardize()
		var doc struct {
			Servers map[string]json.RawMessage `json:"mcpServers"`
		}
		_ = json.Unmarshal(standard.Pack(), &doc)
		piEntries = doc.Servers
	}
	if target == "openclaw" {
		if err := openClawInclude(document); err != nil {
			return nil, err
		}
	}
	if target == "muse" {
		_, canonical := document[nativeKey(target)]
		_, legacy := document[museLegacyKey]
		n.museLegacy = legacy && !canonical
		if legacy && canonical {
			stale, err := nativeSection(document, museLegacyKey)
			if err != nil {
				return nil, err
			}
			n.museStale, n.museShadowed, n.museDrop = map[string]map[string]any{}, map[string]map[string]any{}, map[string]bool{}
			for name, raw := range stale {
				entry, ok := raw.(map[string]any)
				if !ok {
					return nil, fmt.Errorf("native MCP entry must be an object")
				}
				n.museStale[name] = entry
			}
		}
	}
	var openCodeMCP map[string]any
	if target == "opencode" {
		var err error
		openCodeMCP, err = nativeSection(document, "mcp")
		if err != nil {
			return nil, err
		}
		n.openCodeV2 = openCodeServersSection(openCodeMCP)
	}
	servers, err := nativeSection(document, n.key())
	if err != nil {
		return nil, err
	}
	if servers != nil {
		for name, raw := range servers {
			entry, ok := raw.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("native MCP entry must be an object")
			}
			if target == "pi" {
				var options PiOptions
				if json.Unmarshal(piEntries[name], &options) == nil && options["toolExposure"] != nil {
					entry["toolExposure"] = options["toolExposure"]
				}
			}
			n.Entries[name] = entry
		}
	}
	if n.openCodeV2 {
		for _, name := range sortedKeys(openCodeMCP) {
			if name == "servers" || name == "timeout" {
				continue
			}
			entry, ok := openCodeMCP[name].(map[string]any)
			if !ok {
				continue
			}
			if _, both := n.Entries[name]; both {
				return nil, fmt.Errorf("MCP server %s is in both mcp and mcp.servers; keep one", name)
			}
			if n.openCodeFlat == nil {
				n.openCodeFlat = map[string]bool{}
			}
			n.openCodeFlat[name] = true
			n.Entries[name] = entry
		}
	}
	// A server under both keys reads as its copy in mcpServers.
	for name, entry := range n.museStale {
		if _, both := n.Entries[name]; both {
			n.museShadowed[name] = entry
		} else {
			n.Entries[name] = entry
		}
	}
	return n, nil
}

// museStaleGone reports whether a stale entry under mcp_servers goes in this edit: the plan
// judged one that mcpServers lacks as the entry itself, and dropped a shadowed one as its own.
func (n *Native) museStaleGone(name string, changes map[string]map[string]any) bool {
	_, changed := changes[name]
	_, shadowed := n.museShadowed[name]
	return changed && !shadowed || n.museDrop[name]
}

// museStaleLeft lists the servers that stay under mcp_servers beside mcpServers after changes.
func (n *Native) museStaleLeft(changes map[string]map[string]any) []string {
	var left []string
	for _, name := range sortedKeys(n.museStale) {
		if !n.museStaleGone(name, changes) {
			left = append(left, name)
		}
	}
	return left
}

// nativeSection finds the servers object at key. Parts of a key are separated by "/" for an
// Agent that nests the section, such as OpenClaw's mcp/servers; a missing part means no servers.
func nativeSection(document map[string]any, key string) (map[string]any, error) {
	var raw any = document
	for _, part := range strings.Split(key, "/") {
		parent, ok := raw.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("native MCP section must be an object")
		}
		if raw, ok = parent[part]; !ok {
			return nil, nil
		}
	}
	servers, ok := raw.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("native MCP section must be an object")
	}
	return servers, nil
}

// openClawInclude refuses a file that pulls its settings, its mcp section or its servers from
// another file with $include: OpenClaw's own writes refuse most of them, and an edit here would
// land in the wrong file.
func openClawInclude(document map[string]any) error {
	level := document
	for _, part := range []string{"", "mcp", "servers"} {
		if part != "" {
			level, _ = level[part].(map[string]any)
		}
		if _, ok := level["$include"]; ok {
			return fmt.Errorf("OpenClaw config uses $include; move mcp.servers into openclaw.json to sync it")
		}
	}
	return nil
}

func pointerKey(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "~", "~0"), "/", "~1")
}

// Edit replaces or removes whole owned entries, preserving all other entries.
func (n *Native) Edit(changes map[string]map[string]any) ([]byte, error) {
	if len(changes)+len(n.museDrop) == 0 {
		return append([]byte(nil), n.data...), nil
	}
	if isTOMLTarget(n.Target) {
		return n.editTOML(changes)
	}
	if isYAMLTarget(n.Target) {
		return n.editYAML(changes)
	}
	v := n.json.Clone()
	if root, ok := strings.CutPrefix(n.Target, claudeOffPrefix); ok {
		return n.editOffList(v, root, changes)
	}
	key := "/" + n.key()
	var patches []map[string]any
	// Each level the file lacks, outermost first: /mcp, then /mcp/servers.
	parts := strings.Split(n.key(), "/")
	if n.Target == "muse" && v.Find("/schema_version") == nil {
		// Muse fails every command on a settings file without schema_version. A new file
		// starts laid out, so layOut indents the servers to match.
		if len(bytes.TrimSpace(n.data)) <= 2 {
			v, _ = hujson.Parse([]byte("{\n  \"schema_version\": 1\n}\n"))
		} else {
			patches = append(patches, map[string]any{"op": "add", "path": "/schema_version", "value": 1})
		}
	}
	for i := range parts {
		if level := "/" + strings.Join(parts[:i+1], "/"); v.Find(level) == nil {
			patches = append(patches, map[string]any{"op": "add", "path": level, "value": map[string]any{}})
		}
	}
	names := make([]string, 0, len(changes))
	for name := range changes {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		entry := changes[name]
		if entry == nil {
			_, exists := n.Entries[name]
			if _, stale := n.museStale[name]; stale {
				_, exists = n.museShadowed[name]
			}
			if exists {
				if n.openCodeFlat[name] {
					patches = append(patches, map[string]any{"op": "remove", "path": "/mcp/" + pointerKey(name)})
				} else {
					patches = append(patches, map[string]any{"op": "remove", "path": key + "/" + pointerKey(name)})
				}
			}
		} else {
			patches = append(patches, map[string]any{"op": "add", "path": key + "/" + pointerKey(name), "value": entry})
			if n.openCodeFlat[name] {
				patches = append(patches, map[string]any{"op": "remove", "path": "/mcp/" + pointerKey(name)})
			}
		}
	}
	// A server Skillshare writes or drops leaves mcp_servers, and the key goes once it holds none.
	if n.museStale != nil {
		if len(n.museStaleLeft(changes)) == 0 {
			patches = append(patches, map[string]any{"op": "remove", "path": "/" + museLegacyKey})
		} else {
			for _, name := range sortedKeys(n.museStale) {
				if n.museStaleGone(name, changes) {
					patches = append(patches, map[string]any{"op": "remove", "path": "/" + museLegacyKey + "/" + pointerKey(name)})
				}
			}
		}
	}
	if len(patches) == 0 {
		return append([]byte(nil), n.data...), nil
	}
	// Keep URLs such as ?a=1&b=2 readable instead of \u0026-escaped.
	var patch bytes.Buffer
	encoder := json.NewEncoder(&patch)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(patches); err != nil {
		return nil, err
	}
	if err := v.Patch(patch.Bytes()); err != nil {
		return nil, fmt.Errorf("cannot safely edit native MCP entries")
	}
	layOut(&v, n.key(), changes)
	out := v.Pack()
	if _, err := ParseNative(n.Target, out); err != nil {
		return nil, err
	}
	return out, nil
}

// editOffList adds and removes names in Claude Code's per-project off list. Everything
// else in ~/.claude.json, Claude Code's own state, stays byte for byte.
func (n *Native) editOffList(v hujson.Value, root string, changes map[string]map[string]any) ([]byte, error) {
	var patches []map[string]any
	list := claudeProject(root) + "/disabledMcpServers"
	for _, step := range []struct {
		path  string
		value any
	}{{"/projects", map[string]any{}}, {claudeProject(root), map[string]any{}}, {list, []any{}}} {
		if v.Find(step.path) == nil {
			patches = append(patches, map[string]any{"op": "add", "path": step.path, "value": step.value})
		}
	}
	// Remove from the end so earlier indexes stay valid.
	for i := len(n.off) - 1; i >= 0; i-- {
		if entry, changed := changes[n.off[i]]; changed && entry == nil {
			patches = append(patches, map[string]any{"op": "remove", "path": fmt.Sprintf("%s/%d", list, i)})
		}
	}
	for _, name := range sortedKeys(changes) {
		if _, exists := n.Entries[name]; changes[name] != nil && !exists {
			patches = append(patches, map[string]any{"op": "add", "path": list + "/-", "value": name})
		}
	}
	patch, err := json.Marshal(patches)
	if err != nil {
		return nil, err
	}
	if len(patches) > 0 {
		if err := v.Patch(patch); err != nil {
			return nil, fmt.Errorf("cannot safely edit Claude Code's project settings")
		}
	}
	if len(bytes.TrimSpace(n.data)) <= 2 {
		v.Format() // a new file, or the dashboard's preview: nobody's layout to keep
	}
	out := v.Pack()
	if _, err := ParseNative(n.Target, out); err != nil {
		return nil, err
	}
	return out, nil
}

// cramped reports an entry that sits on one line: what Skillshare wrote before it laid
// entries out, or a minifier's work. An entry someone formatted by hand has line breaks
// and is left alone.
func (n *Native) cramped(name string) bool {
	if isTOMLTarget(n.Target) || isYAMLTarget(n.Target) || n.json.Value == nil || strings.HasPrefix(n.Target, claudeOffPrefix) {
		return false
	}
	path := "/" + n.key() + "/" + pointerKey(name)
	if n.openCodeFlat[name] {
		path = "/mcp/" + pointerKey(name)
	}
	v := n.json.Find(path)
	if v == nil {
		return false
	}
	object, ok := v.Value.(*hujson.Object)
	return ok && len(object.Members) > 0 && !bytes.Contains(v.Pack(), []byte("\n"))
}

// HuJSON attaches a trailing comment to the next member when inserting it.
// Replace only the whitespace after the comment when indenting that member.
func indentExtra(extra hujson.Extra, indent string) hujson.Extra {
	return append(bytes.TrimRight(extra, " \t\r\n"), "\n"+indent...)
}

// layOut gives the entries this edit wrote one line per field, at the indent the file already
// uses. Patch inserts values without any whitespace, which left every server on a single line.
// Only members named in changes are touched, so the rest of the file keeps the owner's layout.
func layOut(v *hujson.Value, key string, changes map[string]map[string]any) {
	root, ok := v.Value.(*hujson.Object)
	if !ok || len(root.Members) == 0 {
		return
	}
	indent := "  "
	if before := string(root.Members[0].Name.BeforeExtra); strings.Contains(before, "\n") {
		if ws := before[strings.LastIndex(before, "\n")+1:]; ws != "" && strings.TrimLeft(ws, " \t") == "" {
			indent = ws
		}
	}
	parts := strings.Split(key, "/")
	parent := root
	for depth, part := range parts {
		pad := strings.Repeat(indent, depth+1)
		var section *hujson.Object
		for i := range parent.Members {
			member := &parent.Members[i]
			object, ok := member.Value.Value.(*hujson.Object)
			if !ok || literalString(member.Name) != part {
				continue
			}
			if len(member.Name.BeforeExtra) == 0 {
				member.Name.BeforeExtra = []byte("\n" + pad)
				if len(member.Value.BeforeExtra) == 0 {
					member.Value.BeforeExtra = []byte(" ")
				}
			}
			section = object
			break
		}
		if section == nil {
			return
		}
		if depth < len(parts)-1 { // a level above the servers, such as OpenClaw's mcp
			if len(section.Members) > 0 && !bytes.Contains(section.AfterExtra, []byte("\n")) {
				section.AfterExtra = indentExtra(section.AfterExtra, pad)
			}
			parent = section
			continue
		}
		for j := range section.Members {
			entry := changes[literalString(section.Members[j].Name)]
			if entry == nil {
				continue
			}
			var text bytes.Buffer
			encoder := json.NewEncoder(&text)
			encoder.SetEscapeHTML(false)
			encoder.SetIndent(pad+indent, indent)
			if encoder.Encode(entry) != nil {
				continue
			}
			parsed, err := hujson.Parse(bytes.TrimSpace(text.Bytes()))
			if err != nil {
				continue
			}
			member := &section.Members[j]
			member.Name.BeforeExtra = indentExtra(member.Name.BeforeExtra, pad+indent)
			if len(bytes.TrimSpace(member.Value.BeforeExtra)) == 0 {
				member.Value.BeforeExtra = []byte(" ")
			}
			member.Value.Value = parsed.Value
		}
		if len(section.Members) > 0 && !bytes.Contains(section.AfterExtra, []byte("\n")) {
			section.AfterExtra = indentExtra(section.AfterExtra, pad)
		}
	}
	if !bytes.Contains(root.AfterExtra, []byte("\n")) { // a file that started empty
		root.AfterExtra = indentExtra(root.AfterExtra, "")
	}
}

func literalString(v hujson.Value) string {
	if lit, ok := v.Value.(hujson.Literal); ok {
		return lit.String()
	}
	return ""
}

func entryHash(entry map[string]any) string {
	if entry == nil {
		return ""
	}
	data, _ := json.Marshal(entry)
	return digest(data)
}

func sameEntry(a, b map[string]any) bool { return entryHash(a) == entryHash(b) }

// managedFields are the native fields Render writes, plus the switches that turn
// a server off. Anything else, such as a timeout or envFile, belongs to the
// Agent and survives synchronization.
var managedFields = map[string][]string{
	"antigravity": {"command", "args", "env", "serverUrl", "headers", "enabled", "disabled"},
	"claude":      {"type", "command", "args", "env", "url", "headers", "enabled", "disabled"},
	"cursor":      {"type", "command", "args", "env", "url", "headers", "enabled", "disabled"},
	"vscode":      {"type", "command", "args", "env", "url", "headers", "enabled", "disabled"},
	"opencode":    {"type", "command", "environment", "url", "headers", "enabled", "disabled"},
	"kilocode":    {"type", "command", "environment", "url", "headers", "enabled", "disabled"},
	"codex":       {"command", "args", "env", "env_vars", "url", "http_headers", "env_http_headers", "bearer_token_env_var", "enabled_tools", "disabled_tools", "enabled", "disabled"},
	"grok":        {"command", "args", "env", "url", "headers", "enabled", "disabled"},
}

// managedEntry is the part of a native entry that ownership hashes cover. It
// drops defaults Render adds or omits (stdio/http type, empty collections,
// enabled: true) and header name case, so hand-written equivalents match.
func managedEntry(target string, entry map[string]any) map[string]any {
	if entry == nil {
		return nil
	}
	subset := map[string]any{}
	for _, key := range additionalManagedFields(target) {
		if value, ok := entry[key]; ok {
			subset[key] = value
		}
	}
	// Rendered entries use typed maps and slices; compare their JSON shape.
	data, _ := json.Marshal(subset)
	out := map[string]any{}
	_ = json.Unmarshal(data, &out)
	for key, value := range out {
		switch v := value.(type) {
		case map[string]any:
			if len(v) == 0 {
				delete(out, key)
			} else if strings.Contains(key, "headers") {
				lower := map[string]any{}
				for name, item := range v {
					lower[strings.ToLower(name)] = item
				}
				out[key] = lower
			}
		case []any:
			if len(v) == 0 {
				delete(out, key)
			}
		}
	}
	if out["enabled"] == true || (target == "pi" || target == "omp") && (out["command"] != nil || out["url"] != nil) {
		delete(out, "enabled")
	}
	if out["disabled"] == false {
		delete(out, "disabled")
	}
	// Gemini CLI also writes Streamable HTTP as url with an explicit type.
	// A bare url is SSE and must never match an HTTP adoption.
	if target == "gemini" && out["type"] == "http" && out["url"] != nil {
		if _, exists := out["httpUrl"]; !exists {
			out["httpUrl"] = out["url"]
			delete(out, "url")
			delete(out, "type")
		}
	}
	if kind := out["type"]; out["command"] != nil && kind == "stdio" || out["url"] != nil && (kind == "http" || kind == "streamable-http") {
		delete(out, "type")
	}
	return out
}

// sectionDigest identifies only the MCP entries, so an Agent may rewrite its
// other settings between preview and apply.
func sectionDigest(n *Native) string {
	data, _ := json.Marshal(n.Entries)
	if n.Target == "muse" {
		// Which key holds the servers decides how they are written.
		keys, _ := json.Marshal([]any{n.museLegacy, n.museStale})
		data = append(data, keys...)
	}
	if n.Target == "opencode" {
		keys, _ := json.Marshal([]any{n.openCodeV2, n.openCodeFlat})
		data = append(data, keys...)
	}
	return digest(data)
}

// withAgentFields keeps the Agent-only fields of the current entry in a rewrite.
func withAgentFields(target string, current, want map[string]any) map[string]any {
	out := maps.Clone(want)
	// A Pi override of a global server's exposure keeps no switch: enabled counts in its
	// ownership hash, as in a switch, so writing the entry ends one turned off in Pi.
	exposure := target == "pi" && piOverride(want) && !switchOnly(target, want)
	for key, value := range current {
		// A field the config sets wins over the one in the file, e.g. Pi's directTools.
		if _, set := want[key]; !set && (!slices.Contains(additionalManagedFields(target), key) || (target == "pi" && !exposure || target == "omp") && key == "enabled") {
			out[key] = value
		}
	}
	return out
}

func trimTrailingComments(data []byte, start, end int) int {
	for end > start {
		lineEnd := end
		if data[lineEnd-1] == '\n' {
			lineEnd--
		}
		lineStart := bytes.LastIndexByte(data[start:lineEnd], '\n') + start + 1
		line := bytes.TrimSpace(data[lineStart:lineEnd])
		if len(line) != 0 && line[0] != '#' {
			break
		}
		end = lineStart
	}
	return end
}
