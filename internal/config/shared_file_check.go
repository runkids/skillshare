package config

import (
	"bytes"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
	"skillshare/internal/audit"
)

const sharedFileVersion = 1

const sharedExtraFields = " name source file targets "
const sharedTargetFields = " path mode flatten extension as include exclude "

var credentialsURL = regexp.MustCompile(`(?i)[a-z][a-z0-9+.-]*://[^\s/@:]+:[^\s/@]+@`)
var safeFindingKey = regexp.MustCompile(`^[a-z][a-z0-9_]{0,31}$`)
var parserLine = regexp.MustCompile(`line ([0-9]+)`)

// Check validates the exact publication bytes. Privacy takes precedence over
// structural diagnostics. Parser messages are reduced to locations only.
func CheckSharedFile(path string, data []byte) (*sharedFileDocument, *SharedFileUnavailable) {
	fail := func(reason Reason, findings ...Finding) (*sharedFileDocument, *SharedFileUnavailable) {
		for i := range findings {
			if !safeFindingKey.MatchString(findings[i].Key) {
				findings[i].Key = ""
			}
		}
		return nil, &SharedFileUnavailable{Path: path, Reason: reason, Findings: findings}
	}
	findings, err := secretFindings(data)
	if err != nil {
		return fail(Privacy, Finding{Rule: "secret-rules-unavailable"})
	}
	for _, loc := range credentialsURL.FindAllIndex(data, -1) {
		findings = append(findings, Finding{Line: bytes.Count(data[:loc[0]], []byte("\n")) + 1, Rule: "url-credentials"})
	}
	if len(findings) > 0 {
		return fail(Privacy, findings...)
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	var doc yaml.Node
	if err := dec.Decode(&doc); err != nil {
		f := Finding{}
		if match := parserLine.FindStringSubmatch(err.Error()); len(match) > 1 {
			f.Line, _ = strconv.Atoi(match[1])
		}
		return fail(Parse, f)
	}
	if dec.Decode(new(yaml.Node)) != io.EOF || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return fail(Parse)
	}
	root := doc.Content[0]
	// Check assignments before rejecting structure, including future/unknown keys.
	var structure []Finding
	var visit func(*yaml.Node)
	visit = func(n *yaml.Node) {
		if n.Kind == yaml.AliasNode || n.Anchor != "" {
			structure = append(structure, Finding{Line: n.Line, Column: n.Column})
		}
		if n.Kind == yaml.MappingNode {
			for i := 0; i+1 < len(n.Content); i += 2 {
				k, v := n.Content[i], n.Content[i+1]
				if v.Kind == yaml.ScalarNode {
					if credentialsURL.MatchString(v.Value) {
						findings = append(findings, Finding{Line: k.Line, Column: k.Column, Rule: "url-credentials"})
					}
					matches, _ := secretFindings([]byte(k.Value + ": " + strconv.Quote(v.Value)))
					for _, m := range matches {
						m.Line = k.Line
						m.Column = k.Column
						findings = append(findings, m)
					}
				}
			}
		}
		for _, child := range n.Content {
			visit(child)
		}
	}
	visit(root)
	if len(findings) > 0 {
		return fail(Privacy, findings...)
	}
	if len(structure) > 0 {
		return fail(Parse, structure...)
	}
	d := &sharedFileDocument{root: root}
	version := d.section("version")
	if version == nil || version.Kind != yaml.ScalarNode || version.Tag != "!!int" || version.Value != strconv.Itoa(sharedFileVersion) {
		return fail(UnsupportedVersion)
	}
	later := " hooks mcp plugins mode target_naming ignore audit hub gitlab_hosts azure_hosts cnb_hosts gitea_hosts context_budget "
	machine := " targets sources projects shared git_root source agents_source extras_source config_dir cli "
	for i := 0; i < len(root.Content); i += 2 {
		k := root.Content[i]
		if k.Value == "version" || k.Value == "extras" {
			continue
		}
		reason := UnknownKey
		if slices.Contains(strings.Fields(later), k.Value) {
			reason = NewerSection
		}
		if slices.Contains(strings.Fields(machine), k.Value) {
			reason = MachineKey
		}
		return fail(reason, Finding{Line: k.Line, Column: k.Column, Key: k.Value})
	}
	if extras := d.section("extras"); extras != nil {
		if extras.Kind != yaml.SequenceNode && extras.Tag != "!!null" {
			return fail(Entry, Finding{Line: extras.Line})
		}
		for _, extra := range extras.Content {
			if f := unknownField(extra, sharedExtraFields); f != nil {
				return fail(f.reason, f.finding)
			}
			for i := 0; i < len(extra.Content); i += 2 {
				if extra.Content[i].Value == "targets" {
					targets := extra.Content[i+1]
					for _, target := range targets.Content {
						if f := unknownField(target, sharedTargetFields); f != nil {
							return fail(f.reason, f.finding)
						}
					}
				}
			}
		}
	}
	// Decoding rejects a key given twice in any mapping.
	var parsed struct {
		Extras []ExtraConfig `yaml:"extras"`
	}
	if err := d.root.Decode(&parsed); err != nil {
		return fail(Parse)
	}
	for i, e := range parsed.Extras {
		finding := Finding{}
		if section := d.section("extras"); section != nil && i < len(section.Content) {
			finding.Line = section.Content[i].Line
		}
		if ValidateExtraName(e.Name) != nil {
			finding.Rule = "name"
			return fail(Entry, finding)
		}
		finding.Entry = e.Name
		if ValidateExtraNameUnique(e.Name, parsed.Extras[:i]) != nil {
			finding.Rule = "duplicate-name"
			return fail(Entry, finding)
		}
		if err := sharedExtraOptionError(e); err != "" {
			finding.Rule = err
			return fail(Entry, finding)
		}
		for _, target := range e.Targets {
			if target.Path == "" {
				finding.Rule = "target-path"
				return fail(Entry, finding)
			}
		}
	}
	d.extras = parsed.Extras
	return d, nil
}

type fieldFailure struct {
	reason  Reason
	finding Finding
}

func unknownField(n *yaml.Node, allowed string) *fieldFailure {
	if n.Kind != yaml.MappingNode {
		return &fieldFailure{Entry, Finding{Line: n.Line}}
	}
	for i := 0; i < len(n.Content); i += 2 {
		k, v := n.Content[i], n.Content[i+1]
		if !slices.Contains(strings.Fields(allowed), k.Value) {
			return &fieldFailure{UnknownKey, Finding{Line: k.Line, Column: k.Column, Key: k.Value}}
		}
		valid := v.Kind == yaml.ScalarNode && v.Tag == "!!str"
		switch k.Value {
		case "targets":
			valid = v.Kind == yaml.SequenceNode || v.Tag == "!!null"
		case "flatten":
			valid = v.Kind == yaml.ScalarNode && v.Tag == "!!bool"
		case "include", "exclude":
			valid = v.Kind == yaml.SequenceNode
			for _, item := range v.Content {
				valid = valid && item.Kind == yaml.ScalarNode && item.Tag == "!!str"
			}
		}
		if !valid {
			return &fieldFailure{Entry, Finding{Line: v.Line, Column: v.Column, Key: k.Value}}
		}
	}
	return nil
}

func secretFindings(data []byte) ([]Finding, error) {
	matches, err := audit.SecretMatches(data)
	if err != nil {
		return nil, err
	}
	var findings []Finding
	for _, m := range matches {
		findings = append(findings, Finding{Line: m.Line, Rule: m.RuleID})
	}
	return findings, nil
}

type Reason string

const (
	Missing            Reason = "missing"
	Unreadable         Reason = "unreadable"
	Parse              Reason = "parse"
	UnsupportedVersion Reason = "version"
	NewerSection       Reason = "newer-section"
	MachineKey         Reason = "machine-key"
	UnknownKey         Reason = "unknown-key"
	Privacy            Reason = "privacy"
	Entry              Reason = "entry"
)

type Finding struct {
	Line   int    `json:"line,omitempty"`
	Column int    `json:"column,omitempty"`
	Entry  string `json:"entry,omitempty"`
	Key    string `json:"key,omitempty"`
	Rule   string `json:"rule,omitempty"`
}

type SharedFileUnavailable struct {
	Path     string    `json:"path"`
	Reason   Reason    `json:"reason"`
	Findings []Finding `json:"findings,omitempty"`
}

type sharedFileDocument struct {
	root   *yaml.Node
	extras []ExtraConfig
}

func (d *sharedFileDocument) section(key string) *yaml.Node {
	for i := 0; i+1 < len(d.root.Content); i += 2 {
		if d.root.Content[i].Value == key {
			return d.root.Content[i+1]
		}
	}
	return nil
}

// CheckSharedFilePrivacy checks history without imposing today's schema.
func CheckSharedFilePrivacy(path string, data []byte) *SharedFileUnavailable {
	_, err := CheckSharedFile(path, data)
	if err != nil && (err.Reason == Privacy || err.Reason == Unreadable) {
		return err
	}
	return nil
}
