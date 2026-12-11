package mcp

import (
	"bytes"
	"cmp"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/audit"
)

type toolPinFile struct {
	Version   int                                     `json:"version"`
	Servers   map[string]map[string]map[string]string `json:"servers"`
	Records   map[string]map[string]toolRecord        `json:"records"`
	Legacy    map[string]map[string]toolRecord        `json:"legacy,omitempty"`
	Signature string                                  `json:"signature,omitempty"`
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

var errToolPins = errors.New("the tool baseline signature does not match: the file changed after it was signed, or another key signed it")

// ErrToolPinsSigned is a signed tool baseline read without a key: it is neither compared nor accepted.
var ErrToolPinsSigned = errors.New("the tool baseline is signed; verify it with skillshare mcp check --live --verify-key FILE")

func pinBytes(p toolPinFile) []byte {
	p.Signature = ""
	data, _ := json.Marshal(p)
	return append([]byte("skillshare-mcp-tool-pins-v3\n"), data...)
}

var ErrStaleReview = errors.New("run the live check again and review what it reports")

func (s *Service) toolPinsPath() string { return filepath.Join(s.StateDir, "mcp", "tool-pins.json") }
func (s *Service) readToolPins(keys toolKeys, migrate bool) (toolPinFile, error) {
	empty := toolPinFile{Version: 1, Servers: map[string]map[string]map[string]string{}, Records: map[string]map[string]toolRecord{}}
	if s.StateDir == "" {
		return empty, fmt.Errorf("MCP state directory is required")
	}
	data, exists, _, err := safeRead(s.toolPinsPath())
	if err != nil || !exists {
		return empty, err
	}
	var p toolPinFile
	if json.Unmarshal(data, &p) != nil || p.Version < 1 || p.Version > 3 || p.Servers == nil || (p.Version >= 2 && p.Records == nil) {
		return toolPinFile{}, fmt.Errorf("%s is invalid", s.toolPinsPath())
	}
	if p.Version == 3 {
		if p.Signature == "" {
			return toolPinFile{}, errToolPins
		}
		if migrate {
			return toolPinFile{}, fmt.Errorf("the tool baseline is already signed; leave out --sign-unsigned")
		}
		if len(keys.verify) == 0 {
			return toolPinFile{}, ErrToolPinsSigned
		}
		sig, err := base64.StdEncoding.DecodeString(p.Signature)
		if err != nil || !ed25519.Verify(keys.verify, pinBytes(p), sig) {
			return toolPinFile{}, errToolPins
		}
	} else if p.Signature != "" {
		return toolPinFile{}, errToolPins
	} else if len(keys.verify) > 0 && !migrate {
		return toolPinFile{}, fmt.Errorf("the tool baseline is not signed; add --sign-unsigned to review and sign it")
	}
	if p.Version == 1 {
		p.Records = map[string]map[string]toolRecord{}
	}
	if migrate {
		if p.Legacy == nil {
			p.Legacy = map[string]map[string]toolRecord{}
		}
		for scope, records := range p.Records {
			if p.Legacy[scope] == nil {
				p.Legacy[scope] = map[string]toolRecord{}
			}
			for name, rec := range records {
				p.Legacy[scope][name] = rec
			}
		}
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
	} else if rec, ok := pins.Legacy[scope][name]; ok {
		baseline = map[string]toolRecord{"legacy": rec}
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
	keys       toolKeys
	migrate    bool
}

func (s *Service) loadToolBaseline(keys toolKeys, migrate bool) *toolBaseline {
	pins, err := s.readToolPins(keys, migrate)
	return &toolBaseline{pins: pins, err: err, configRoot: s.configProjectRoot(), keys: keys, migrate: migrate}
}
func (b *toolBaseline) scope(project string) string {
	if project == "" {
		return b.configRoot
	}
	return project
}
func quoteShell(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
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
		check := "tool-change"
		if errors.Is(b.err, ErrToolPinsSigned) {
			check = "tool-signature"
		}
		return nil, []CheckFinding{{Level: "warning", Check: check, Message: fmt.Sprintf("tool definitions were not compared: %v", b.err)}}
	}
	scope := b.scope(root)
	current := recordFor(p)
	old, exists := b.pins.Records[scope][name]
	v1 := b.pins.Servers[scope][name]
	if _, legacy := b.pins.Legacy[scope][name]; legacy || b.migrate || len(b.keys.verify) > 0 {
		v1 = nil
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
		warnings = append(warnings, CheckFinding{Level: "warning", Check: "tool-change", Message: "tool definitions were not audited: " + p.redact(auditErr.Error())})
	} else {
		auditToolChanges(review, p, func(content []byte) []audit.Finding { return audit.ScanContentWithRules(content, "tool.md", rules) })
	}

	prefix := map[string]string{"unreviewed": "tools have not been reviewed: ", "changed": "tool definitions changed since they were reviewed: ", "connection": "server connection changed since tools were reviewed: "}[status]
	var names []string
	for _, change := range review.Changes {
		names = append(names, change.Tool)
	}
	prefix += cmp.Or(strings.Join(names, ", "), "(no tools)")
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
	if len(b.keys.verify) > 0 {
		msg += " --signing-key KEYFILE"
		if b.migrate {
			msg += " --sign-unsigned"
		}
	}
	warnings = append([]CheckFinding{{Level: "warning", Check: "tool-change", Message: msg}}, warnings...)
	return review, warnings
}
func auditToolChanges(review *ToolReview, p *liveProbe, scan func([]byte) []audit.Finding) {
	for i := range review.Changes {
		change := &review.Changes[i]
		if change.Change == "removed" {
			continue
		}
		// Every key and string value, the name included, in the server's order.
		var words []string
		decoder := json.NewDecoder(bytes.NewReader(p.tools[change.Tool].raw))
		for token, err := decoder.Token(); err == nil; token, err = decoder.Token() {
			if word, ok := token.(string); ok {
				words = append(words, word)
			}
		}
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
	pins, err := s.readToolPins(b.keys, b.migrate)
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
	delete(pins.Legacy[scope], name)
	if len(pins.Legacy[scope]) == 0 {
		delete(pins.Legacy, scope)
	}
	pins.Version = 2
	if len(b.keys.sign) > 0 {
		// Older readers reject version 3 before they can use an unverified record.
		pins.Version = 3
		pins.Signature = base64.StdEncoding.EncodeToString(ed25519.Sign(b.keys.sign, pinBytes(pins)))
	}
	return writeJSONFile(s.toolPinsPath(), pins)
}
