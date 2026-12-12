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

func (u *SharedFileUnavailable) Error() string {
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
	repair := "repair the shared file"
	if len(u.Findings) > 0 && strings.HasPrefix(u.Findings[0].Key, "shared.") {
		repair = "repair " + u.Findings[0].Key + " in config.yaml"
	}
	return fmt.Sprintf("shared settings at %s unavailable: %s%s; %s", u.Path, u.Reason, detail, repair)
}

type SharedOwnedError struct{ Name string }

func (e *SharedOwnedError) Error() string {
	return fmt.Sprintf("shared_owned: extra %q comes from the shared file; to change it on this machine only, copy its entry into the extras list in config.yaml", e.Name)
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
	// Decoding rejects a key given twice in any mapping.
	var parsed struct {
		Extras []ExtraConfig `yaml:"extras"`
	}
	if err := doc.root.Decode(&parsed); err != nil {
		fail(&SharedFileUnavailable{Path: resolved, Reason: Parse})
		return
	}
	for i, e := range parsed.Extras {
		finding := Finding{}
		if section := doc.section("extras"); section != nil && i < len(section.Content) {
			finding.Line = section.Content[i].Line
		}
		if ValidateExtraName(e.Name) != nil {
			finding.Rule = "name"
			fail(&SharedFileUnavailable{Path: resolved, Reason: Entry, Findings: []Finding{finding}})
			return
		}
		finding.Entry = e.Name
		if ValidateExtraNameUnique(e.Name, parsed.Extras[:i]) != nil {
			finding.Rule = "duplicate-name"
			fail(&SharedFileUnavailable{Path: resolved, Reason: Entry, Findings: []Finding{finding}})
			return
		}
		if err := sharedExtraOptionError(e); err != "" {
			finding.Rule = err
			fail(&SharedFileUnavailable{Path: resolved, Reason: Entry, Findings: []Finding{finding}})
			return
		}
		for _, target := range e.Targets {
			if target.Path == "" {
				finding.Rule = "target-path"
				fail(&SharedFileUnavailable{Path: resolved, Reason: Entry, Findings: []Finding{finding}})
				return
			}
		}
	}
	for _, pattern := range c.Shared.Skip.Extras {
		if _, err := path.Match(pattern, ""); err != nil {
			fail(&SharedFileUnavailable{Path: resolved, Reason: Entry, Findings: []Finding{{Key: "shared.skip.extras", Rule: "invalid-glob"}}})
			return
		}
	}
	home, _ := os.UserHomeDir()
	var pathErr error
	resolve := func(value string) string {
		if value == "" {
			return ""
		}
		if filepath.IsAbs(value) && (home == "" || (value != home && !strings.HasPrefix(value, home+string(filepath.Separator)))) {
			status.Warnings = append(status.Warnings, "not portable: "+value)
		}
		out, err := mcp.ExternalPath(resolved, value)
		if err != nil {
			pathErr = err
			return ""
		}
		return out
	}
	for _, e := range parsed.Extras {
		skip := false
		for _, pattern := range c.Shared.Skip.Extras {
			matched, _ := path.Match(strings.ToLower(pattern), strings.ToLower(e.Name))
			if matched {
				skip = true
				break
			}
		}
		if skip {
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
		e.Source = resolve(e.Source)
		for i := range e.Targets {
			t := &e.Targets[i]
			t.Path = resolve(t.Path)
			if IsExtensionPath(t.Extension) {
				t.Extension = resolve(t.Extension)
			}
		}
		if pathErr != nil {
			fail(&SharedFileUnavailable{Path: resolved, Reason: Entry, Findings: []Finding{{Entry: e.Name, Rule: "path"}}})
			return
		}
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
