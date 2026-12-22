package mcp

import (
	"bytes"
	"cmp"
	"encoding/json"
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

func (s *Service) toolPinsPath() string { return filepath.Join(s.StateDir, "mcp", "tool-pins.json") }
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
func (p *liveProbe) definition(raw json.RawMessage) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	_ = enc.Encode(canonicalJSON(raw))
	text := strings.TrimSuffix(buf.String(), "\n")
	enc.SetIndent("", "")
	for _, secret := range p.secrets {
		buf.Reset()
		_ = enc.Encode(secret)
		quoted := buf.String()
		text = strings.ReplaceAll(text, quoted[1:len(quoted)-2], "[redacted]")
		text = strings.ReplaceAll(text, secret, "[redacted]")
	}
	return text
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
	rules, auditErr := audit.Rules()
	if scope != "" {
		rules, auditErr = audit.RulesWithProject(scope)
	}
	var warnings []CheckFinding
	if auditErr != nil {
		warnings = append(warnings, CheckFinding{Level: "warning", Check: "tool-change", Message: "tool definitions were not audited: " + auditErr.Error()})
	} else {
		for i := range review.Changes {
			change := &review.Changes[i]
			if change.Change == "removed" {
				continue
			}
			for _, finding := range audit.ScanContentWithRules([]byte(change.Definition), "tool.md", rules) {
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
	mode := "-g"
	if b.configRoot != "" {
		mode = "-p"
	}
	msg := fmt.Sprintf("%s; review them, then run skillshare mcp check %s --live --accept-tools --revision %s %s", prefix, name, review.Revision, mode)
	warnings = append([]CheckFinding{{Level: "warning", Check: "tool-change", Message: msg}}, warnings...)
	return review, warnings
}

func (b *toolBaseline) accept(s *Service, root, name string, p *liveProbe) error {
	lock, err := s.lock()
	if err != nil {
		return err
	}
	defer lock.Unlock()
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
