package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"skillshare/internal/mcp"
)

type SharedFileConfig struct {
	Path string `yaml:"path" json:"path"`
	Skip struct {
		Extras []string `yaml:"extras,omitempty" json:"extras,omitempty"`
	} `yaml:"skip,omitempty" json:"skip,omitempty"`
}

type SharedFileStatus struct {
	Path        string                 `json:"path"`
	Applied     int                    `json:"applied"`
	Skipped     int                    `json:"skipped"`
	Overridden  int                    `json:"overridden"`
	Warnings    []string               `json:"warnings,omitempty"`
	Unavailable *SharedFileUnavailable `json:"unavailable,omitempty"`
}

// SharedEntry describes the origin of an extra declaration.
type SharedEntry struct {
	Name   string `json:"name"`
	Origin string `json:"origin"`
}

func skippedBy(patterns []string, name string) bool {
	for _, pattern := range patterns {
		if matched, _ := path.Match(strings.ToLower(pattern), strings.ToLower(name)); matched {
			return true
		}
	}
	return false
}

// SharedEntries returns one row per declaration, including skipped entries.
func (c *Config) SharedEntries() []SharedEntry {
	entries := make([]SharedEntry, 0, len(c.Extras)+len(c.sharedDeclarations))
	for _, local := range c.Extras {
		origin := "local"
		if slices.ContainsFunc(c.sharedDeclarations, func(e ExtraConfig) bool { return strings.EqualFold(e.Name, local.Name) }) {
			origin = "overrides-shared"
		}
		entries = append(entries, SharedEntry{local.Name, origin})
	}
	for _, shared := range c.sharedDeclarations {
		if slices.ContainsFunc(c.Extras, func(e ExtraConfig) bool { return strings.EqualFold(e.Name, shared.Name) }) {
			continue
		}
		origin := "shared"
		if c.Shared != nil && skippedBy(c.Shared.Skip.Extras, shared.Name) {
			origin = "skipped"
		}
		entries = append(entries, SharedEntry{shared.Name, origin})
	}
	slices.SortFunc(entries, func(a, b SharedEntry) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return entries
}

// SharedDeclarations returns raw validated declarations, including skipped entries.
func (c *Config) SharedDeclarations() []ExtraConfig { return slices.Clone(c.sharedDeclarations) }

func (u *SharedFileUnavailable) problem() string {
	detail := ""
	if len(u.Findings) != 0 {
		f := u.Findings[0]
		if f.Entry != "" {
			detail += " (extra " + f.Entry + ")"
		}
		if f.Key != "" {
			detail += " (key " + f.Key + ")"
		}
		if f.Rule != "" {
			detail += " (rule " + f.Rule + ")"
		}
		if f.Line > 0 {
			detail += fmt.Sprintf(" at line %d", f.Line)
		}
	}
	if u.Reason == NewerSection {
		detail += "; this section is read by a newer skillshare"
	}
	return string(u.Reason) + detail
}

func (u *SharedFileUnavailable) Error() string {
	repair := "repair the shared file"
	if len(u.Findings) > 0 && strings.HasPrefix(u.Findings[0].Key, "shared.") {
		repair = "repair " + u.Findings[0].Key + " in config.yaml"
	}
	return fmt.Sprintf("shared settings at %s unavailable: %s; %s", u.Path, u.problem(), repair)
}

type SharedOwnedError struct{ Name string }

func (e *SharedOwnedError) Error() string {
	return fmt.Sprintf("shared_owned: extra %q comes from the shared file; edit the shared file, or run skillshare shared localize extras %s to override it on this machine", e.Name, e.Name)
}
func (c *Config) RefuseSharedOwned(name string) error {
	for _, e := range c.sharedFileExtras {
		if strings.EqualFold(e.Name, name) {
			return &SharedOwnedError{Name: name}
		}
	}
	return nil
}
func (c *Config) TopLevelExtras() []ExtraConfig {
	return append(slices.Clone(c.Extras), c.sharedFileExtras...)
}

// SharedExtras returns the effective shared declarations.
func (c *Config) SharedExtras() []ExtraConfig { return slices.Clone(c.sharedFileExtras) }

func (c *Config) SharedFileStatus() *SharedFileStatus {
	if c.Shared == nil {
		return nil
	}
	s := c.sharedFileStatus
	return &s
}
func (c *Config) SharedFileErr() *SharedFileUnavailable { return c.sharedFileErr }

func (c *Config) loadSharedFile(configPath string) {
	if c.Shared == nil {
		return
	}
	status := SharedFileStatus{Path: c.Shared.Path}
	fail := func(u *SharedFileUnavailable) {
		c.sharedFileExtras = nil
		c.sharedDeclarations = nil
		c.sharedFileErr = u
		c.sharedFileStatus = SharedFileStatus{Path: status.Path, Unavailable: u}
	}
	resolved, err := mcp.ExternalPath(configPath, c.Shared.Path)
	if err != nil || c.Shared.Path == "" {
		fail(&SharedFileUnavailable{Path: c.Shared.Path, Reason: Unreadable})
		return
	}
	status.Path = resolved
	info, err := os.Stat(resolved)
	if err == nil && !info.Mode().IsRegular() {
		err = fs.ErrInvalid
	}
	var data []byte
	if err == nil {
		data, err = os.ReadFile(resolved)
	}
	if err != nil {
		reason := Unreadable
		if errors.Is(err, fs.ErrNotExist) {
			reason = Missing
		}
		fail(&SharedFileUnavailable{Path: resolved, Reason: reason})
		return
	}
	doc, unavailable := CheckSharedFile(resolved, data)
	if unavailable != nil {
		fail(unavailable)
		return
	}
	for _, pattern := range c.Shared.Skip.Extras {
		if _, err := path.Match(pattern, ""); err != nil {
			fail(&SharedFileUnavailable{Path: resolved, Reason: Entry, Findings: []Finding{{Key: "shared.skip.extras", Rule: "invalid-glob"}}})
			return
		}
	}
	c.sharedDeclarations = slices.Clone(doc.extras)
	for _, e := range doc.extras {
		resolvedExtra, warnings, err := resolveSharedExtra(resolved, e)
		status.Warnings = append(status.Warnings, warnings...)
		if skippedBy(c.Shared.Skip.Extras, e.Name) {
			status.Skipped++
			continue
		}
		local := false
		for _, l := range c.Extras {
			if strings.EqualFold(l.Name, e.Name) {
				local = true
				break
			}
		}
		if local {
			status.Overridden++
			continue
		}
		if err != nil {
			fail(&SharedFileUnavailable{Path: resolved, Reason: Entry, Findings: []Finding{{Entry: e.Name, Rule: "path"}}})
			return
		}
		e = resolvedExtra
		c.sharedFileExtras = append(c.sharedFileExtras, e)
		status.Applied++
	}
	c.sharedFileStatus = status
}

// IsExtensionPath reports whether an extension is a path rather than a name.
func IsExtensionPath(ext string) bool {
	return strings.ContainsAny(ext, `/\`) || strings.HasPrefix(ext, ".")
}

// sharedExtraOptionError is the validator's reason with the input values it
// quotes removed.
func sharedExtraOptionError(extra ExtraConfig) string {
	var err error
	if extra.File != "" {
		err = validateExtraFilename("file", extra.File)
	}
	for _, target := range extra.Targets {
		if err == nil {
			err = validateExtraTarget(extra.File, target)
		}
	}
	if err == nil {
		return ""
	}
	return quotedValue.ReplaceAllString(err.Error(), "")
}

var quotedValue = regexp.MustCompile(` ?"(?:[^"\\]|\\.)*"`)

func resolveSharedExtra(file string, e ExtraConfig) (ExtraConfig, []string, error) {
	var warnings []string
	resolve := func(value string) (string, error) {
		if value == "" {
			return "", nil
		}
		home, _ := os.UserHomeDir()
		if filepath.IsAbs(value) && (home == "" || !withinDir(home, value)) {
			warnings = append(warnings, "not portable: "+value)
		}
		return mcp.ExternalPath(file, value)
	}
	e.Targets = slices.Clone(e.Targets)
	var err error
	e.Source, err = resolve(e.Source)
	if err != nil {
		return e, nil, err
	}
	for i := range e.Targets {
		t := &e.Targets[i]
		t.Path, err = resolve(t.Path)
		if err != nil {
			return e, nil, err
		}
		if IsExtensionPath(t.Extension) {
			t.Extension, err = resolve(t.Extension)
			if err != nil {
				return e, nil, err
			}
		}
	}
	return e, warnings, nil
}
