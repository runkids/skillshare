// Package bundle unpacks Agent Plugins (https://agent-plugins.org/specification)
// into selected standalone skills and portable MCP servers so Skillshare can
// check, audit, update, and sync them across every configured agent.
package bundle

import (
	"slices"

	"skillshare/internal/mcp"
)

// StringList distinguishes an omitted YAML list (nil) from an explicit empty
// list ([]). For exclude, an explicit empty list selects every item (including
// future upstream additions), while nil means that mode is not set.
type StringList []string

// IsZero lets yaml.v3 omitempty and encoding/json omitzero drop nil lists while keeping [].
func (l StringList) IsZero() bool { return l == nil }

// SkillSelection holds the user's include or exclude filter for a plugin's skills.
type SkillSelection struct {
	Include StringList `yaml:"include,omitempty" json:"include,omitzero"`
	Exclude StringList `yaml:"exclude,omitempty" json:"exclude,omitzero"`
}

// Mode returns "include", "exclude", or "none".
func (s *SkillSelection) Mode() string {
	if s == nil {
		return "none"
	}
	if s.Include != nil {
		return "include"
	}
	if s.Exclude != nil {
		return "exclude"
	}
	return "none"
}

// Selects reports whether name passes the selection filter.
func (s *SkillSelection) Selects(name string) bool {
	if s == nil {
		return false
	}
	if s.Include != nil {
		return slices.Contains(s.Include, name)
	}
	if s.Exclude != nil {
		return !slices.Contains(s.Exclude, name)
	}
	return false
}

// MCPSelection holds the user's include or exclude filter and optional target
// list for a plugin's portable MCP servers.
type MCPSelection struct {
	Include StringList     `yaml:"include,omitempty" json:"include,omitzero"`
	Exclude StringList     `yaml:"exclude,omitempty" json:"exclude,omitzero"`
	Targets mcp.TargetList `yaml:"targets,omitempty" json:"targets,omitzero"`
}

// Mode returns "include", "exclude", or "none".
func (m *MCPSelection) Mode() string {
	if m == nil {
		return "none"
	}
	if m.Include != nil {
		return "include"
	}
	if m.Exclude != nil {
		return "exclude"
	}
	return "none"
}

// Selects reports whether name passes the selection filter.
func (m *MCPSelection) Selects(name string) bool {
	if m == nil {
		return false
	}
	if m.Include != nil {
		return slices.Contains(m.Include, name)
	}
	if m.Exclude != nil {
		return !slices.Contains(m.Exclude, name)
	}
	return false
}

// Bundle is a persisted unpacked-plugin declaration under bundles: in config.yaml.
type Bundle struct {
	Name      string          `yaml:"name,omitempty" json:"name"`
	Source    string          `yaml:"source" json:"source"`
	SourceRef string          `yaml:"source_ref,omitempty" json:"sourceRef,omitempty"`
	Plugin    string          `yaml:"plugin,omitempty" json:"plugin,omitempty"`
	Into      string          `yaml:"into,omitempty" json:"into,omitempty"`
	Skills    *SkillSelection `yaml:"skills,omitempty" json:"skills,omitempty"`
	MCP       *MCPSelection   `yaml:"mcp,omitempty" json:"mcp,omitempty"`
}

// EffectiveName returns the logical name of the bundle.
func (b Bundle) EffectiveName() string {
	if b.Name != "" {
		return b.Name
	}
	return b.Plugin
}

// SkillItem describes one skill found inside an Agent Plugin's skills/ directory.
type SkillItem struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	// RelPath is relative to the plugin root (e.g. "skills/aws-cdk").
	RelPath string `json:"relPath"`
	// Dir is the absolute path inside the acquired checkout (not serialized).
	Dir string `json:"-"`
	// Mentions names the plugin's portable MCP servers that SKILL.md mentions.
	// The Agent Plugins spec has no field for the servers a skill needs, so this
	// is a guess from the text, for a warning when a skill is kept without them.
	Mentions []string `json:"mentions,omitempty"`
}

// MCPItem describes one portable MCP server parsed from an Agent Plugin's root mcp.json.
type MCPItem struct {
	Name     string     `json:"name"`
	Server   mcp.Server `json:"server"`
	Warnings []string   `json:"warnings,omitempty"`
}

// SkippedItem describes a plugin component that cannot be unpacked (hooks,
// vendor extensions, commands, agents, or non-portable MCP servers).
type SkippedItem struct {
	Kind   string `json:"kind"` // "extension", "hooks", "commands", "agents", "mcp", "rules", ...
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

// PluginInfo is the parsed Agent Plugins spec inventory of one plugin.
type PluginInfo struct {
	Name        string        `json:"name"`
	Version     string        `json:"version,omitempty"`
	Description string        `json:"description,omitempty"`
	Path        string        `json:"path"` // relative path inside the repository ("." for root)
	Skills      []SkillItem   `json:"skills"`
	MCPServers  []MCPItem     `json:"mcpServers"`
	Skipped     []SkippedItem `json:"skipped,omitempty"`
	// Problem is non-empty if the candidate exists in a marketplace catalog
	// but cannot be unpacked (for example, it has no Agent Plugins root plugin.json).
	Problem string `json:"problem,omitempty"`
	// ProblemKey names the sentence the dashboard translates; Problem stays the
	// English the CLI prints, and is the fallback.
	ProblemKey string `json:"problemKey,omitempty"`
}

// Discovery is the result of inspecting a source for unpackable Agent Plugins.
type Discovery struct {
	Source    string       `json:"source"`
	SourceRef string       `json:"sourceRef,omitempty"`
	Commit    string       `json:"commit,omitempty"`
	Plugins   []PluginInfo `json:"plugins"`
	Warnings  []string     `json:"warnings,omitempty"`
}

// UnpackRequest configures a plugin unpack operation.
type UnpackRequest struct {
	Source    string
	SourceRef string
	Plugin    string
	Name      string
	Into      string
	Skills    *SkillSelection
	MCP       *MCPSelection
	DryRun    bool
	Force     bool
	SkipAudit bool
	// AcceptAudit unpacks skills whose audit findings would block, and records
	// those findings as accepted so a later update does not stop on them.
	AcceptAudit bool
	// ConfirmMCP applies a change to what a server runs or receives (its command,
	// args, URL, env, headers or bearer token); without it the unpack fails with
	// ErrMCPChangeUnconfirmed.
	ConfirmMCP     bool
	AuditThreshold string
	// Commit, when set, is the commit the caller reviewed: the unpack fails with
	// ErrSourceMoved if the source now resolves to another one.
	Commit string
	// Reviewed holds the unpack to Commit even when it is empty, which matches
	// only a source without a commit (a local folder that is not a git repo).
	Reviewed bool
}

// ItemAction describes one planned or completed skill/MCP operation.
type ItemAction struct {
	Kind    string   `json:"kind"`   // "skill" or "mcp"
	Name    string   `json:"name"`   // destination relPath for skills, server name for MCP
	Action  string   `json:"action"` // "install", "update", "remove", "up_to_date", "skipped", "blocked", "modified", "conflict"
	Reason  string   `json:"reason,omitempty"`
	Details []string `json:"details,omitempty"`
	// Confirm marks a server that changes, or that an update adds, which applies
	// only once confirmed.
	Confirm bool `json:"confirm,omitempty"`
}

// UnpackResult summarizes an unpack (or dry-run unpack) operation.
type UnpackResult struct {
	Bundle   Bundle        `json:"bundle"`
	Version  string        `json:"version,omitempty"`
	Commit   string        `json:"commit,omitempty"`
	DryRun   bool          `json:"dryRun,omitempty"`
	Items    []ItemAction  `json:"items"`
	Skipped  []SkippedItem `json:"skipped,omitempty"`
	Warnings []string      `json:"warnings,omitempty"`
}

// ListItem combines a bundle declaration with its local state for list/inspect output.
type ListItem struct {
	Bundle          Bundle      `json:"bundle"`
	State           BundleState `json:"state"`
	NativeCoexists  bool        `json:"nativeCoexists,omitempty"`
	InstalledSkills []string    `json:"installedSkills"`
	InstalledMCPs   []string    `json:"installedMcps"`
}

// CheckResult reports whether an unpacked bundle has upstream or local changes.
type CheckResult struct {
	Name          string        `json:"name"`
	Source        string        `json:"source"`
	Plugin        string        `json:"plugin,omitempty"`
	Status        string        `json:"status"` // "up_to_date", "update_available", "conflict", "modified", "error"
	CurrentCommit string        `json:"currentCommit,omitempty"`
	LatestCommit  string        `json:"latestCommit,omitempty"`
	CurrentVer    string        `json:"currentVersion,omitempty"`
	LatestVer     string        `json:"latestVersion,omitempty"`
	Items         []ItemAction  `json:"items,omitempty"`
	NewSkills     []string      `json:"newSkills,omitempty"`
	NewMCPs       []string      `json:"newMcps,omitempty"`
	Skipped       []SkippedItem `json:"skipped,omitempty"`
	Warnings      []string      `json:"warnings,omitempty"`
	Error         string        `json:"error,omitempty"`
}

// UpdateOptions configures bundle update runs.
type UpdateOptions struct {
	Names       []string
	All         bool
	SourceRef   string
	DryRun      bool
	Force       bool
	SkipAudit   bool
	AcceptAudit bool
	// ConfirmMCP applies a change to what a server runs or receives, and adds
	// servers new in the plugin; without it such a bundle ends "needs_confirm"
	// with nothing written.
	ConfirmMCP     bool
	AuditThreshold string
	// Commit, when set, is the commit the caller reviewed: a bundle whose source
	// now resolves to another one fails with ErrSourceMoved.
	Commit string
	// Reviewed holds the update to Commit even when it is empty, as in UnpackRequest.
	Reviewed bool
}

// UpdateResult reports the outcome of updating one bundle.
type UpdateResult struct {
	Name          string        `json:"name"`
	Status        string        `json:"status"` // "updated", "up_to_date", "skipped", "needs_confirm", "security_blocked", "failed"
	CurrentCommit string        `json:"currentCommit,omitempty"`
	LatestCommit  string        `json:"latestCommit,omitempty"`
	Version       string        `json:"version,omitempty"`
	Items         []ItemAction  `json:"items,omitempty"`
	NewSkills     []string      `json:"newSkills,omitempty"`
	NewMCPs       []string      `json:"newMcps,omitempty"`
	Skipped       []SkippedItem `json:"skipped,omitempty"`
	Warnings      []string      `json:"warnings,omitempty"`
	Error         string        `json:"error,omitempty"`
}

// RemoveResult reports the outcome of removing an unpacked bundle.
type RemoveResult struct {
	Name     string       `json:"name"`
	DryRun   bool         `json:"dryRun,omitempty"`
	Items    []ItemAction `json:"items"`
	Warnings []string     `json:"warnings,omitempty"`
}

// BundleState is machine-local provenance stored under StateDir.
type BundleState struct {
	Commit      string            `json:"commit,omitempty"`
	Version     string            `json:"version,omitempty"`
	PluginPath  string            `json:"pluginPath,omitempty"`
	KnownSkills []string          `json:"knownSkills,omitempty"`
	KnownMCPs   []string          `json:"knownMcps,omitempty"`
	Skills      []string          `json:"skills,omitempty"`
	MCPs        map[string]string `json:"mcps,omitempty"`
	// Selection is selectionFingerprint of the declaration last applied, so a
	// changed include/exclude, targets, or into bypasses the up-to-date fast
	// path even when upstream has not moved. Empty in older state files.
	Selection string `json:"selection,omitempty"`
}

// Service manages unpacked Agent Plugins for a global or project configuration.
type Service struct {
	ConfigPath   string
	StateDir     string
	SkillsSource string
	ProjectRoot  string
	// TrashDir receives the skills that remove, a deselection or a forced
	// unpack moves out of SkillsSource.
	TrashDir   string
	MCPService *mcp.Service
	// AuditThreshold is the default block threshold from config.yaml when a request omits one.
	AuditThreshold string
}
