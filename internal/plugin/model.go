// Package plugin manages complete plugins through their native host CLIs.
// Plugin components are never published as standalone skills or MCP entries.
package plugin

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
)

var Targets = func() []string {
	var targets []string
	for _, d := range TargetDefinitions() {
		targets = append(targets, d.Target)
	}
	return targets
}()

type Binding struct {
	ImportRetained bool `json:"importRetained,omitempty" yaml:"-"`
	RefChanged     bool `json:"refChanged,omitempty" yaml:"-"`
	Imported       bool `json:"imported,omitempty" yaml:"-"`
	// Native is the native ID the shared declaration asks this target to install
	// from the Agent's own marketplace.
	Native         string `json:"native,omitempty" yaml:"-"`
	Cleanup        bool   `json:"cleanup,omitempty" yaml:"-"`
	ContextChanged bool   `json:"contextChanged,omitempty" yaml:"-"`
	// HerdrPanelMissing marks an installed Herdr mod whose panel Skillshare can add
	// to the layout in use but has not, such as one added while Herdr was closed.
	HerdrPanelMissing bool `json:"herdrPanelMissing,omitempty" yaml:"-"`
	// MachineLocal marks a Sync value this machine's plugin state sets, in place of
	// the shared declaration's.
	MachineLocal bool `json:"machineLocal,omitempty" yaml:"-"`
	// SharedSync is what the shared declaration selects, given only with MachineLocal.
	SharedSync *bool `json:"sharedSync,omitempty" yaml:"-"`
	// PiRegistration references a private, content-addressed native entry. Its
	// digest belongs to the local receipt; native values never enter config or API responses.
	PiRegistration string   `json:"piRegistration,omitempty" yaml:"pi_registration,omitempty"`
	Entry          string   `json:"entry,omitempty" yaml:"entry,omitempty"`
	SourceRef      string   `json:"sourceRef,omitempty" yaml:"source_ref,omitempty"`
	Commit         string   `json:"commit,omitempty" yaml:"commit,omitempty"`
	Components     []string `json:"components,omitempty" yaml:"components,omitempty"`
	Sync           *bool    `json:"sync,omitempty" yaml:"sync,omitempty"`
	ID             string   `json:"id" yaml:"id"`
	Source         string   `json:"source,omitempty" yaml:"source,omitempty"`
	Plugin         string   `json:"plugin,omitempty" yaml:"plugin,omitempty"`
	Digest         string   `json:"digest,omitempty" yaml:"digest,omitempty"`
	Version        string   `json:"version,omitempty" yaml:"version,omitempty"`
	Pending        string   `json:"pending,omitempty" yaml:"pending,omitempty"`
}

// Source, SourceRef, Plugin and Entry keep a package managed while no Agent is bound,
// so Agents can be bound later from the same source and the dashboard can still show its version.
type Package struct {
	Version   string             `json:"version,omitempty" yaml:"version,omitempty"`
	Source    string             `json:"source,omitempty" yaml:"source,omitempty"`
	SourceRef string             `json:"sourceRef,omitempty" yaml:"source_ref,omitempty"`
	Plugin    string             `json:"plugin,omitempty" yaml:"plugin,omitempty"`
	Entry     string             `json:"entry,omitempty" yaml:"entry,omitempty"`
	Bindings  map[string]Binding `json:"bindings" yaml:"bindings"`
}

type Request struct {
	HerdrPanel bool `json:"herdrPanel,omitempty"`
	// HerdrAuto places the mod's panel when HerdrPanel could and Herdr is open, and
	// otherwise installs the files only, saying why in Plan.HerdrNote. The CLI sets it
	// by default and the Dashboard from its checkbox; HerdrPanel (--place) fails instead.
	HerdrAuto bool     `json:"herdrAuto,omitempty"`
	Entry     string   `json:"entry,omitempty"`
	SourceRef string   `json:"sourceRef,omitempty"`
	Action    string   `json:"action"`
	Name      string   `json:"name,omitempty"`
	Source    string   `json:"source,omitempty"`
	Plugin    string   `json:"plugin,omitempty"`
	Plugins   []string `json:"plugins,omitempty"` // Batch add of Herdr mods, named by their source IDs.
	Names     []string `json:"names,omitempty"`   // Several packages at once for remove, enable or disable.
	Targets   []string `json:"targets,omitempty"`
	From      string   `json:"from,omitempty"`
	All       bool     `json:"all,omitempty"`
	// Share records an import's native ID in shared config, so a machine without
	// it installs it from the Agent's own marketplace.
	Share bool `json:"share,omitempty"`
	// MachineLocal saves enable or disable in this machine's plugin state instead of
	// shared config, overriding the shared selection here only.
	MachineLocal bool `json:"machineLocal,omitempty"`
	// AcceptNative lets sync and update install a declared native ID. Its content
	// comes from the Agent's marketplace, unreviewed, so a run that shows no plan
	// first must ask for it.
	AcceptNative bool `json:"acceptNative,omitempty"`
	// replacing names the target whose existing binding a source replacement is about to
	// remove. Only manageChanges sets it, so a request body cannot.
	replacing string
	// Replaying shared intent must not silently switch to a different source.
	reconciling bool
}

// isolatesTargets reports whether a failed binding is skipped with its reason
// while the others apply: update --all, and an update of one package across
// several Agents, where one blocked Agent must not hold back the rest. An
// update naming a single target stays blocked.
func (r Request) isolatesTargets() bool {
	return r.All || r.Action == "update" && len(r.Targets) != 1
}

// A sync can leave an unavailable source untouched and reconcile the others.
// Native conflicts and approval requirements still block the entire sync.
func (r Request) isolatesSourceErrors() bool {
	return r.Action == "sync" && r.Name == "" || r.isolatesTargets()
}

// ProblemKey names the sentence the dashboard can translate and ProblemArgs fill its
// {placeholders}. Problem stays the English the CLI prints, and is the fallback.
type TargetPackage struct {
	GitSubdir       *GitSubdir `json:"gitSubdir,omitempty"`
	openCodeV1Error string
	openCodeV2Error string
	Manifest        string     `json:"manifest"`
	HerdrDock       *herdrDock `json:"herdrDock,omitempty"`
	// Path is set when this Agent's catalog points at its own folder; empty means Candidate.Path.
	Path        string            `json:"path,omitempty"`
	Marketplace string            `json:"marketplace,omitempty"`
	Version     string            `json:"version,omitempty"`
	Logo        string            `json:"logo,omitempty"`
	Entry       string            `json:"entry,omitempty"`
	Components  []string          `json:"components"`
	Problem     string            `json:"problem,omitempty"`
	ProblemKey  string            `json:"problemKey,omitempty"`
	ProblemArgs map[string]string `json:"problemArgs,omitempty"`
}

// block records why this Agent cannot take the package.
func (p *TargetPackage) block(key, message string, args map[string]string) {
	p.Problem, p.ProblemKey, p.ProblemArgs = message, key, args
}

type Candidate struct {
	HerdrPanel  bool                     `json:"herdrPanel,omitempty"`
	TargetInfo  map[string]TargetPackage `json:"targetInfo,omitempty"`
	Name        string                   `json:"name"`
	Description string                   `json:"description"`
	Version     string                   `json:"version"`
	Marketplace string                   `json:"marketplace,omitempty"`
	Path        string                   `json:"path"`
	Entry       string                   `json:"entry,omitempty"`
	Targets     []string                 `json:"targets"`
	Components  []string                 `json:"components"`
	Problem     string                   `json:"problem,omitempty"`
	ProblemKey  string                   `json:"problemKey,omitempty"`
	ProblemArgs map[string]string        `json:"problemArgs,omitempty"`
	// catalogEntry keeps the component fields a Claude catalog entry defines itself, for the
	// catalog Skillshare writes at install time (strict: false plugins have nothing else).
	catalogEntry map[string]json.RawMessage
	// digest, files and ignore describe this package's own payload, set only when the whole
	// source is over the limits.
	digest string
	files  map[string]int64
	ignore func(string) bool
}

// pathFor is the folder, relative to the source, that target installs from.
func (c Candidate) pathFor(target string) string {
	if p := c.TargetInfo[target].Path; p != "" {
		return p
	}
	return c.Path
}

// collectTargets derives shared metadata from TargetInfo; only matching versions are shared.
func (c *Candidate) collectTargets() {
	c.Targets, c.Components, c.Version = []string{}, []string{}, ""
	for target, info := range c.TargetInfo {
		if info.Problem != "" {
			continue
		}
		if len(c.Targets) == 0 {
			c.Version = info.Version
		} else if c.Version != info.Version {
			c.Version = ""
		}
		c.Targets = append(c.Targets, target)
		for _, component := range info.Components {
			if !slices.Contains(c.Components, component) {
				c.Components = append(c.Components, component)
			}
		}
		if target == "opencode" {
			c.Entry = info.Entry
		}
	}
	slices.Sort(c.Targets)
	slices.Sort(c.Components)
}

// block records why this package cannot be installed from the source.
func (c *Candidate) block(key, message string, args map[string]string) {
	c.Problem, c.ProblemKey, c.ProblemArgs = message, key, args
}

type Discovery struct {
	RoamSource        string             `json:"roamSource,omitempty"`
	Warnings          []string           `json:"warnings,omitempty"`
	TargetDefinitions []TargetDefinition `json:"targetDefinitions"`
	SourceRef         string             `json:"sourceRef,omitempty"`
	Commit            string             `json:"commit,omitempty"`
	Source            string             `json:"source"`
	Digest            string             `json:"digest"`
	Candidates        []Candidate        `json:"candidates"`
}

type Installed struct {
	ID           string `json:"id,omitempty"`
	PluginID     string `json:"pluginId,omitempty"`
	Name         string `json:"name,omitempty"`
	Marketplace  string `json:"marketplaceName,omitempty"`
	Version      string `json:"version,omitempty"`
	Scope        string `json:"scope,omitempty"`
	ProjectPath  string `json:"projectPath,omitempty"`
	EnabledKnown bool   `json:"enabledKnown"`
	Enabled      bool   `json:"enabled"`
	Installed    bool   `json:"installed"`
	Filtered     bool   `json:"filtered,omitempty"`
	Importable   bool   `json:"importable,omitempty"`
	// path is the folder Muse installed the plugin from.
	path string
}

// What a caller would do about a host, so the dashboard can group Agents by the
// remedy instead of reading the English message back out of Error.
const (
	HostReady   = "ready"   // usable
	HostMissing = "missing" // its CLI is not installed or not on PATH here
	HostBlocked = "blocked" // reachable, but the Agent itself has to be dealt with
)

// NoteKey and ErrorKey name the fixed sentences the dashboard can translate. Note and
// Error stay the English the CLI prints, and are the fallback when a locale lacks the key.
// A key is absent whenever the message is assembled at runtime.
type Host struct {
	Target      string      `json:"target"`
	Fingerprint string      `json:"fingerprint,omitempty"`
	Note        string      `json:"note,omitempty"`
	NoteKey     string      `json:"noteKey,omitempty"`
	Version     string      `json:"version"`
	Status      string      `json:"status"`
	Error       string      `json:"error,omitempty"`
	ErrorKey    string      `json:"errorKey,omitempty"`
	Installed   []Installed `json:"installed"`
	// NoteArgs fill the {placeholders} of NoteKey's sentence.
	NoteArgs map[string]string `json:"noteArgs,omitempty"`
	// ErrorArgs fill the {placeholders} of ErrorKey's sentence.
	ErrorArgs map[string]string `json:"errorArgs,omitempty"`
	// Marketplaces maps each Claude/Codex marketplace name to its root; nil when unknown.
	Marketplaces map[string]string `json:"marketplaces,omitempty"`
	// ManagedMarketplaces names the ones Skillshare registered from its own state directory.
	ManagedMarketplaces []string `json:"managedMarketplaces,omitempty"`
	// ompCacheRoot is the folder OMP caches marketplace plugins in, shared by its user scope and
	// every project; a cache folder that exists there may be in use by a project not visible here.
	ompCacheRoot string
}

// fail records a failure and buckets it by its cause. A failed inventory call leaves
// Installed nil, which encodes as null and breaks the dashboard's list.
func (h *Host) fail(err error) {
	if h.Installed == nil {
		h.Installed = []Installed{}
	}
	h.Error = err.Error()
	h.ErrorKey, h.ErrorArgs = "", nil
	h.Status = HostBlocked
	var keyed agentError
	if errors.As(err, &keyed) {
		h.ErrorKey, h.ErrorArgs = keyed.key, keyed.args
	}
	if errors.Is(err, ErrCLIMissing) {
		h.Status = HostMissing
	}
}

// block records a failure the caller resolves in the Agent, not by installing anything.
// key names the sentence for the dashboard; message is the English the CLI prints.
func (h *Host) block(key, message string) {
	h.Error = message
	h.ErrorKey = key
	h.Status = HostBlocked
}

type Inventory struct {
	TargetDefinitions []TargetDefinition `json:"targetDefinitions"`
	Packages          map[string]Package `json:"packages"`
	Hosts             []Host             `json:"hosts"`
}

type Change struct {
	herdrLayoutCleanup []herdrLayoutCleanup
	herdrLayoutView    *herdrLayoutView
	herdrPlacement     *herdrPlacementChange

	Guidance       bool `json:"guidance,omitempty"`
	sourceVersion  *string
	PreservedKeys  []string `json:"preservedKeys,omitempty"`
	recipe         *declaration
	catalog        *declaration // Other Agents may use a different distribution in this catalog.
	piRecord       []byte
	piSettingsHash string
	piRestores     map[string]piRestoreReceipt
	ompRemoval     *ompRemoval
	// keepDisabled installs a Muse plugin that replaces one the user disabled, and
	// disables it again.
	keepDisabled   bool
	ompRuntimePath string
	// nativeMarket is where a declared native ID's marketplace is added from.
	nativeMarket string
	// nativeShare records an import's native ID in shared config.
	nativeShare string
	// piRecordAfter records the entry Pi writes on install, which keeps another version's filters.
	piRecordAfter bool
	// Compare imported updates with the live version, since Claude can update independently.
	nativeBefore    string
	Failed          bool   `json:"failed,omitempty"`
	ompRefresh      bool   // the install of an OMP update's refresh, under a fresh cache identity
	ompDependencies string // OMP cache folder whose missing npm dependencies a noop installs
	// claudeReinstall uninstalls and reinstalls a Claude plugin whose source
	// content changed without a version bump, since Claude's native update
	// skips installations at the same version.
	claudeReinstall bool
	Name            string `json:"name"`
	Target          string `json:"target"`
	ID              string `json:"id"`
	Action          string `json:"action"`
	Message         string `json:"message,omitempty"`
	// MessageKey names Message for the dashboard to translate, with MessageArgs.
	MessageKey  string            `json:"messageKey,omitempty"`
	MessageArgs map[string]string `json:"messageArgs,omitempty"`
	Binding     Binding           `json:"binding"`
	Components  []string          `json:"components,omitempty"`
	// AddedComponents are those of Components the installed version did not have.
	AddedComponents []string `json:"addedComponents,omitempty"`
	// Logo is the package logo for a change with no Agent, as a data: URI.
	Logo string `json:"logo,omitempty"`
}

type Plan struct {
	hosts         map[string]Host
	HerdrPanel    *HerdrPanelPlan   `json:"herdrPanel,omitempty"`
	HerdrNote     string            `json:"herdrNote,omitempty"`
	HerdrNoteKey  string            `json:"herdrNoteKey,omitempty"`
	HerdrNoteArgs map[string]string `json:"herdrNoteArgs,omitempty"`
	Revision      string            `json:"revision"`
	Blocked       bool              `json:"blocked"`
	Changes       []Change          `json:"changes"`
	// SkippedTargets lists the Agents a sync left alone because their CLI is not installed here.
	SkippedTargets []string `json:"skippedTargets,omitempty"`
}

type Outcome struct {
	Guidance bool   `json:"guidance,omitempty"`
	Name     string `json:"name"`
	Target   string `json:"target"`
	Status   string `json:"status"`
	Message  string `json:"message,omitempty"`
	// MessageKey names Message for the dashboard to translate, with MessageArgs.
	MessageKey  string            `json:"messageKey,omitempty"`
	MessageArgs map[string]string `json:"messageArgs,omitempty"`
}

type Result struct {
	Results        []Outcome `json:"results"`
	SkippedTargets []string  `json:"skippedTargets,omitempty"`
}

// Runner runs one native CLI: a working directory, environment entries on top of the
// process environment, the binary and its arguments.
type Runner func(context.Context, string, []string, string, ...string) ([]byte, error)

type Service struct {
	ConfigPath  string
	StateDir    string
	ProjectRoot string
	// GlobalConfigPath is the global config when ConfigPath is a project's: the plugins
	// it binds own the global Pi packages a project inherits.
	GlobalConfigPath string
	// Accounts are the targets that are another config directory of a built-in Agent,
	// keyed by the name the config gives them.
	Accounts map[string]Account
	// ProjectRoots are the projects a global configuration lists. Their own settings can
	// name a plugin copy of the global scope.
	ProjectRoots []string
	// ExtrasSources maps each extra to its source folder, so a Pi extension that an
	// extra links into Pi's folder is shown as that extra's file.
	ExtrasSources map[string]string
	Run           Runner
	// HostReads shares an Agent's read between requests that ask for it at the same time.
	HostReads *HostReads
	// findCodex stands in for the Codex CLI search in tests; nil searches this machine.
	findCodex func() (string, []string)
	// reads keeps what one operation read, so its plugins share one copy (see reads).
	reads        *reads
	applyConfig  *[]byte
	batchSources map[[2]string]pluginCheckout
}

func (b Binding) Selected() bool { return b.Sync == nil || *b.Sync }
