package mcp

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/audit"
)

type toolPinFile struct {
	Version int                                     `json:"version"`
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

var ErrStaleReview = errors.New("run the live check again and review what it reports")

func (s *Service) toolPinsPath() string { return filepath.Join(s.StateDir, "mcp", "tool-pins.json") }
func (s *Service) readToolPins() (toolPinFile, error) {
	empty := toolPinFile{Version: 1, Servers: map[string]map[string]map[string]string{}, Records: map[string]map[string]toolRecord{}}
	if s.StateDir == "" {
		return empty, fmt.Errorf("MCP state directory is required")
	}
	data, exists, _, err := safeRead(s.toolPinsPath())
	if err != nil || !exists {
		return empty, err
	}
	var p toolPinFile
	invalid := func() (toolPinFile, error) { return toolPinFile{}, fmt.Errorf("%s is invalid", s.toolPinsPath()) }
	if json.Unmarshal(data, &p) != nil || (p.Version != 1 && p.Version != 2) || p.Servers == nil || (p.Version == 2 && p.Records == nil) {
		return invalid()
	}
	for _, byName := range p.Servers {
		if byName == nil {
			return invalid()
		}
		for _, tools := range byName {
			if tools == nil {
				return invalid()
			}
		}
	}
	for _, byName := range p.Records {
		if byName == nil {
			return invalid()
		}
		for _, rec := range byName {
			if rec.Connection == "" || rec.Tools == nil {
				return invalid()
			}
			for _, fields := range rec.Tools {
				if fields == nil {
					return invalid()
				}
			}
		}
	}
	if p.Version == 1 || p.Records == nil {
		p.Records = map[string]map[string]toolRecord{}
	}
	return p, nil
}

type liveTool struct {
	Name        string          `json:"name"`
	Description json.RawMessage `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
}

func canonicalJSON(raw json.RawMessage) any {
	var v any
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	_ = d.Decode(&v)
	return v
}
func (t liveTool) hash() string {
	data, _ := json.Marshal(map[string]any{"name": t.Name, "description": canonicalJSON(t.Description), "inputSchema": canonicalJSON(t.InputSchema)})
	return digest(data)
}
func (s Server) connection() Server {
	return Server{Transport: s.Transport, Command: s.Command, Args: s.Args, URL: s.URL, Env: s.Env, Headers: s.Headers, BearerToken: s.BearerToken}
}
func connectionID(s Server, dir string) string {
	if s.Command == "" {
		dir = ""
	}
	data, _ := json.Marshal(struct {
		Server Server `json:"server"`
		Dir    string `json:"dir"`
	}{s.connection(), dir})
	return digest(data)
}
func toolRevision(scope, name string, current toolRecord, pins toolPinFile) string {
	var baseline any
	if rec, ok := pins.Records[scope][name]; ok {
		baseline = rec
	} else {
		baseline = pins.Servers[scope][name]
	}
	data, _ := json.Marshal(struct {
		Scope    string
		Name     string
		Current  toolRecord
		Baseline any
	}{scope, name, current, baseline})
	return digest(data)
}
func recordFor(p *liveProbe) toolRecord {
	tools := map[string]map[string]string{}
	for name, t := range p.tools {
		tools[name] = t.fields
	}
	return toolRecord{Connection: connectionID(p.server, p.dir), Tools: tools}
}

type toolBaseline struct {
	pins       toolPinFile
	err        error
	configRoot string
}

func (s *Service) loadToolBaseline() *toolBaseline {
	pins, err := s.readToolPins()
	return &toolBaseline{pins: pins, err: err, configRoot: s.configProjectRoot()}
}
func (b *toolBaseline) scope(project string) string {
	if project == "" {
		return b.configRoot
	}
	return project
}
func quoteShell(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
func collectStrings(v any, out *[]string) {
	switch x := v.(type) {
	case string:
		*out = append(*out, x)
	case []any:
		for _, v := range x {
			collectStrings(v, out)
		}
	case map[string]any:
		for _, k := range sortedKeys(x) {
			*out = append(*out, k)
			collectStrings(x[k], out)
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
func (b *toolBaseline) compare(root, name string, p *liveProbe) (*ToolReview, []CheckFinding) {
	if b.err != nil {
		return nil, []CheckFinding{{Level: "warning", Check: "tool-change", Message: fmt.Sprintf("tool definitions were not compared: %v", b.err)}}
	}
	scope := b.scope(root)
	current := recordFor(p)
	old, exists := b.pins.Records[scope][name]
	v1 := b.pins.Servers[scope][name]
	if !exists && len(current.Tools) == 0 && len(v1) == 0 {
		return nil, nil
	}
	status := "changed"
	if !exists {
		status = "unreviewed"
	} else if old.Connection != current.Connection {
		status = "connection"
	}
	review := &ToolReview{Status: status, Revision: toolRevision(scope, name, current, b.pins), Changes: []ToolChange{}}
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
		for i := range fields {
			fields[i] = p.redact(fields[i])
		}
		var pretty bytes.Buffer
		_ = json.Indent(&pretty, []byte(p.redactWhole(string(tool.raw))), "", "  ")
		review.Changes = append(review.Changes, ToolChange{Tool: name, Change: change, Fields: fields, Definition: pretty.String()})
	}
	if status == "changed" {
		for _, name := range sortedKeys(old.Tools) {
			if _, ok := current.Tools[name]; !ok {
				review.Changes = append(review.Changes, ToolChange{Tool: name, Change: "removed"})
			}
		}
	}
	if !exists && len(v1) > 0 {
		for _, name := range sortedKeys(v1) {
			if _, ok := current.Tools[name]; !ok {
				review.Changes = append(review.Changes, ToolChange{Tool: name, Change: "removed"})
			}
		}
	}
	if len(review.Changes) == 0 && status != "connection" {
		return nil, nil
	}
	var auditErr error
	if scope == "" {
		rules, err := audit.Rules()
		auditErr = err
		if err == nil {
			auditToolChanges(review, p, func(content []byte) []audit.Finding { return audit.ScanContentWithRules(content, "tool.md", rules) })
		}
	} else {
		rules, err := audit.RulesWithProject(scope)
		auditErr = err
		if err == nil {
			auditToolChanges(review, p, func(content []byte) []audit.Finding { return audit.ScanContentWithRules(content, "tool.md", rules) })
		}
	}
	var warnings []CheckFinding
	if auditErr != nil {
		warnings = append(warnings, CheckFinding{Level: "warning", Check: "tool-change", Message: "tool definitions were not audited: " + p.redact(auditErr.Error())})
	}

	prefix := map[string]string{"unreviewed": "tools have not been reviewed: ", "changed": "tool definitions changed since they were reviewed: ", "connection": "server connection changed since tools were reviewed: "}[status]
	var names []string
	for _, change := range review.Changes {
		names = append(names, change.Tool)
	}
	if len(names) == 0 {
		prefix += "(no tools)"
	}
	prefix += strings.Join(names, ", ")
	if !exists && len(v1) > 0 {
		var matched, changed, added, gone []string
		for _, n := range sortedKeys(current.Tools) {
			if h, ok := v1[n]; !ok {
				added = append(added, n)
			} else if h == p.tools[n].v1 {
				matched = append(matched, n)
			} else {
				changed = append(changed, n)
			}
		}
		for _, n := range sortedKeys(v1) {
			if _, ok := current.Tools[n]; !ok {
				gone = append(gone, n)
			}
		}
		prefix += fmt.Sprintf("; previous pins: %d match", len(matched))
		for _, part := range []struct {
			label string
			names []string
		}{{", changed: ", changed}, {"; new: ", added}, {"; gone: ", gone}} {
			if len(part.names) > 0 {
				prefix += part.label + strings.Join(part.names, ", ")
			}
		}
	}
	mode := "-g"
	if b.configRoot != "" {
		mode = "-p"
	}
	msg := fmt.Sprintf("%s; review them, then run skillshare mcp check %s --live --accept-tools --revision %s --root %s %s", prefix, quoteShell(name), review.Revision, quoteShell(root), mode)
	warnings = append([]CheckFinding{{Level: "warning", Check: "tool-change", Message: msg}}, warnings...)
	return review, warnings
}
func auditToolChanges(review *ToolReview, p *liveProbe, scan func([]byte) []audit.Finding) {
	for i := range review.Changes {
		change := &review.Changes[i]
		if change.Change == "removed" {
			continue
		}
		var value any
		_ = json.Unmarshal(p.tools[change.Tool].raw, &value)
		var words []string
		collectStrings(value, &words)
		for _, finding := range scan([]byte(strings.Join(words, "\n"))) {
			change.AuditFindings = append(change.AuditFindings, ToolAuditFinding{Severity: finding.Severity, Pattern: p.redact(finding.Pattern), RuleID: p.redact(finding.RuleID), Message: p.redact(finding.Message)})
		}
	}
}

func (b *toolBaseline) accept(s *Service, source *Source, root, name string, p *liveProbe, revision string) error {
	lock, err := s.lock()
	if err != nil {
		return err
	}
	defer lock.Unlock()
	if err := source.CheckUnchanged(); err != nil {
		return fmt.Errorf("revision %s no longer matches: %v; %w", revision, err, ErrStaleReview)
	}
	pins, err := s.readToolPins()
	if err != nil {
		return err
	}
	scope := b.scope(root)
	rec := recordFor(p)
	if toolRevision(scope, name, rec, pins) != revision {
		return fmt.Errorf("revision %s no longer matches; %w", revision, ErrStaleReview)
	}
	if pins.Records[scope] == nil {
		pins.Records[scope] = map[string]toolRecord{}
	}
	pins.Records[scope][name] = rec
	pins.Version = 2
	return writeJSONFile(s.toolPinsPath(), pins)
}
