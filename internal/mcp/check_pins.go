package mcp

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"skillshare/internal/audit"
)

// A live check compares tool definitions with the last approved list to expose changes
// after review (a "rug pull"). Pins live beside state.json because rewriting the
// ownership ledger would drop them.

// toolPinFile is the mcp/tool-pins.json content.
type toolPinFile struct {
	Version int `json:"version"`

	// Servers keeps version 1 hashes by project root ("" for global), server and tool.
	// Records holds approved connections and field hashes in the same scopes.
	Servers map[string]map[string]map[string]string `json:"servers"`
	Records map[string]map[string]toolRecord        `json:"records"`
}
type toolRecord struct {
	Connection string                       `json:"connection"`
	Tools      map[string]map[string]string `json:"tools"`
}

type ToolReview struct {
	Status   string       `json:"status"`
	Revision string       `json:"revision"`
	Changes  []ToolChange `json:"changes"`
}
type ToolChange struct {
	Tool          string             `json:"tool"`
	Change        string             `json:"change"`
	Fields        []string           `json:"fields,omitempty"`
	Definition    string             `json:"definition,omitempty"`
	AuditFindings []ToolAuditFinding `json:"auditFindings,omitempty"`
}
type ToolAuditFinding struct {
	Severity string `json:"severity"`
	Pattern  string `json:"pattern"`
	RuleID   string `json:"ruleId,omitempty"`
	Message  string `json:"message"`
}

func (s *Service) toolPinsPath() string { return filepath.Join(s.StateDir, "mcp", "tool-pins.json") }

// readToolPins reads the pin file. An unreadable one is an error even for --accept-tools: it may
// hold other servers' pins, or a newer version's, and rewriting it would drop them unseen.
func (s *Service) readToolPins() (toolPinFile, error) {
	empty := toolPinFile{Version: 2, Servers: map[string]map[string]map[string]string{}, Records: map[string]map[string]toolRecord{}}
	if s.StateDir == "" {
		return empty, fmt.Errorf("MCP state directory is required")
	}
	data, exists, _, err := safeRead(s.toolPinsPath())
	if err != nil || !exists {
		return empty, err
	}
	var p toolPinFile
	if json.Unmarshal(data, &p) != nil || (p.Version != 1 && p.Version != 2) || p.Servers == nil {
		return toolPinFile{}, fmt.Errorf("%s is invalid", s.toolPinsPath())
	}
	if p.Records == nil {
		p.Records = map[string]map[string]toolRecord{}
	}
	return p, nil
}

// liveTool contains the fields used for version 1 pins and token estimates.
type liveTool struct {
	Name        string          `json:"name"`
	Description json.RawMessage `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
}

// canonicalJSON preserves number literals so bounds past 2^53 stay distinct.
func canonicalJSON(raw json.RawMessage) any {
	var v any
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	_ = d.Decode(&v) // a missing field stays nil
	return v
}

// hash reproduces the version 1 SHA-256. Encoding sorts object keys so whitespace
// and key order do not affect the digest.
func (t liveTool) hash() string {
	data, _ := json.Marshal(map[string]any{"name": t.Name, "description": canonicalJSON(t.Description), "inputSchema": canonicalJSON(t.InputSchema)})
	return digest(data)
}
func (s Server) connection() Server {
	return Server{Transport: s.Transport, Command: s.Command, Args: s.Args, URL: s.URL, Env: s.Env, Headers: s.Headers, BearerToken: s.BearerToken}
}
func connectionID(s Server) string {
	data, _ := json.Marshal(s.connection())
	return digest(data)
}
func toolRevision(scope, name string, current toolRecord) string {
	data, _ := json.Marshal(struct {
		Scope, Name string
		Current     toolRecord
	}{scope, name, current})
	return digest(data)
}
func recordFor(p *liveProbe) toolRecord {
	tools := map[string]map[string]string{}
	for name, t := range p.tools {
		tools[name] = t.fields
	}
	return toolRecord{Connection: connectionID(p.server), Tools: tools}
}

// toolBaseline is read once for concurrent comparisons during a live check.
type toolBaseline struct {
	pins toolPinFile
	err  error

	// configRoot is the project a project-mode config belongs to, "" otherwise: its own servers
	// carry no root of their own, and the state directory is shared with the global scope.
	configRoot string
}

func (s *Service) loadToolBaseline() *toolBaseline {
	pins, err := s.readToolPins()
	return &toolBaseline{pins: pins, err: err, configRoot: s.configProjectRoot()}
}

// scope is the pin file key for a server whose report entry names project as its root.
func (b *toolBaseline) scope(project string) string {
	if project == "" {
		return b.configRoot
	}
	return project
}

// jsonScalar matches one string or number token of valid JSON.
var jsonScalar = regexp.MustCompile(`"(?:\\.|[^"\\])*"|-?\d[\d.eE+-]*`)

func encodeJSON(v any, indent string) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", indent)
	_ = enc.Encode(v)
	return strings.TrimSuffix(buf.String(), "\n")
}

// definition is the tool as shown for review. Only strings and numbers are masked, so
// booleans, null and the JSON structure stay readable.
func (p *liveProbe) definition(raw json.RawMessage) string {
	return jsonScalar.ReplaceAllStringFunc(encodeJSON(canonicalJSON(raw), "  "), p.maskToken)
}

func (p *liveProbe) maskToken(token string) string {
	var value string
	if json.Unmarshal([]byte(token), &value) != nil { // a number
		if p.redact(token) == token {
			return token
		}
		return `"[redacted]"`
	}
	if masked := p.redact(value); masked != value {
		return encodeJSON(masked, "")
	}
	return token
}

// auditText gives each decoded key and string its own line for anchored rules.
func auditText(raw json.RawMessage) []byte {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var text bytes.Buffer
	for {
		token, err := d.Token()
		if err != nil {
			return text.Bytes()
		}
		if str, ok := token.(string); ok {
			text.WriteString(str)
			text.WriteByte('\n')
		}
	}
}

func fieldDiff(a, b map[string]string) []string {
	var keys []string
	for k, v := range a {
		if other, ok := b[k]; !ok || other != v {
			keys = append(keys, k)
		}
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	return keys
}

// rulesFor loads the project's audit rules, or the global ones outside a project. It is
// generic because audit does not export its rule type.
func rulesFor[T any](scope string, global func() (T, error), project func(string) (T, error)) (T, error) {
	if scope == "" {
		return global()
	}
	return project(scope)
}

// compare reports differences from the approved tools without changing pins.
func (b *toolBaseline) compare(root, name string, p *liveProbe) (*ToolReview, []CheckFinding) {
	if b.err != nil {
		return nil, []CheckFinding{{Level: "warning", Check: "tool-change", Message: fmt.Sprintf("tool definitions were not compared: %v; move that file away to start over", b.err)}}
	}
	scope := b.scope(root)
	current := recordFor(p)
	old, exists := b.pins.Records[scope][name]
	v1 := b.pins.Servers[scope][name]
	status := "changed"
	if !exists {
		status = "unreviewed"
	} else if old.Connection != current.Connection {
		status = "connection"
	}
	review := &ToolReview{Status: status, Revision: toolRevision(scope, name, current), Changes: []ToolChange{}}
	for _, name := range sortedKeys(current.Tools) {
		tool := p.tools[name]
		change := "new"
		var fields []string
		if status == "changed" {
			if oldFields, ok := old.Tools[name]; ok {
				fields = fieldDiff(oldFields, tool.fields)
				if len(fields) == 0 {
					continue
				}
				change = "changed"
			}
		}
		if h, ok := v1[name]; !exists && ok {
			change = "changed"
			if h == tool.v1 {
				change = "unchanged"
			}
		}
		review.Changes = append(review.Changes, ToolChange{Tool: name, Change: change, Fields: fields, Definition: p.definition(tool.raw)})
	}
	// A changed server lists the tools gone since its record; an unreviewed one those gone since its v1 pins.
	var before []string
	if status == "changed" {
		before = sortedKeys(old.Tools)
	} else if !exists {
		before = sortedKeys(v1)
	}
	for _, name := range before {
		if _, ok := current.Tools[name]; !ok {
			review.Changes = append(review.Changes, ToolChange{Tool: name, Change: "removed"})
		}
	}
	if status == "changed" && len(review.Changes) == 0 {
		return nil, nil
	}
	rules, auditErr := rulesFor(scope, audit.Rules, audit.RulesWithProject)
	var warnings []CheckFinding
	if auditErr != nil {
		warnings = append(warnings, CheckFinding{Level: "warning", Check: "tool-audit", Message: "tool definitions were not audited: " + auditErr.Error()})
	} else {
		for i := range review.Changes {
			change := &review.Changes[i]
			if change.Change == "removed" {
				continue
			}
			for _, finding := range audit.ScanContentWithRules(auditText(p.tools[change.Tool].raw), "tool.md", rules) {
				change.AuditFindings = append(change.AuditFindings, ToolAuditFinding{Severity: finding.Severity, Pattern: finding.Pattern, RuleID: finding.RuleID, Message: finding.Message})
			}
		}
	}

	prefix := map[string]string{"unreviewed": "tools have not been reviewed: ", "changed": "tool definitions changed since they were reviewed: ", "connection": "server connection changed since tools were reviewed: "}[status]
	var names []string
	for _, change := range review.Changes {
		if exists || change.Change != "removed" {
			names = append(names, change.Tool)
		}
	}
	prefix += cmp.Or(strings.Join(names, ", "), "(no tools)")

	// Name the scope so the command selects the reviewed configuration.
	mode := "-g"
	if b.configRoot != "" {
		mode = "-p"
	}
	msg := fmt.Sprintf("%s; review them, then run skillshare mcp check %s --live --accept-tools --revision %s --timeout %s %s", prefix, name, review.Revision, p.timeout, mode)
	warnings = append([]CheckFinding{{Level: "warning", Check: "tool-change", Message: msg}}, warnings...)
	return review, warnings
}

// accept records one approved list, retaining other servers and legacy pins.
func (b *toolBaseline) accept(s *Service, root, name string, p *liveProbe) error {
	lock, err := s.lock()
	if err != nil {
		return err
	}
	defer lock.Unlock()

	// Read again under the lock, so a concurrent check's pins are kept.
	pins, err := s.readToolPins()
	if err != nil {
		return err
	}
	scope := b.scope(root)
	rec := recordFor(p)
	if pins.Records[scope] == nil {
		pins.Records[scope] = map[string]toolRecord{}
	}
	pins.Records[scope][name] = rec
	pins.Version = 2
	return writeJSONFile(s.toolPinsPath(), pins)
}
