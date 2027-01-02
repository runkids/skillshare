package bundle

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"skillshare/internal/audit"
	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/mcp"
	"skillshare/internal/sourcefs"
	"skillshare/internal/uninstall"
	"skillshare/internal/utils"
)

func (s *Service) mcpService() *mcp.Service {
	if s.MCPService != nil {
		// The bundle's own changes are allowed to remove the servers it owns.
		cleared := *s.MCPService
		cleared.BundleOwner = nil
		return &cleared
	}
	return &mcp.Service{
		ConfigPath:  s.ConfigPath,
		StateDir:    s.StateDir,
		ProjectRoot: s.ProjectRoot,
	}
}

// MCPServerOwner names the declared bundle whose recorded state lists server
// name among the servers it wrote, or "" when none does. It is what
// mcp.Service.BundleOwner consults, so `mcp remove` leaves those servers to
// the bundle.
func (s *Service) MCPServerOwner(name string) string {
	doc, err := s.loadConfig()
	if err != nil {
		return ""
	}
	st, err := s.loadState()
	if err != nil {
		return ""
	}
	for _, b := range doc.bundles {
		bundleName := b.EffectiveName()
		if _, owned := st.Bundles[bundleName].MCPs[name]; owned {
			return bundleName
		}
	}
	return ""
}

func (s *Service) effectiveThreshold(override string) string {
	if override != "" {
		if t, err := audit.NormalizeThreshold(override); err == nil {
			return t
		}
	}
	if s.AuditThreshold != "" {
		if t, err := audit.NormalizeThreshold(s.AuditThreshold); err == nil {
			return t
		}
	}
	return audit.DefaultThreshold()
}

// Discover acquires source and returns all Agent Plugins found in it.
func (s *Service) Discover(ctx context.Context, source, ref string) (*Discovery, error) {
	acq, err := acquireSource(ctx, source, ref)
	if err != nil {
		return nil, err
	}
	defer acq.Cleanup()

	plugins, warnings, err := discoverPlugins(acq.Root)
	if err != nil {
		return nil, err
	}
	return &Discovery{
		Source:    acq.Normalized,
		SourceRef: ref,
		Commit:    acq.Commit,
		Plugins:   plugins,
		Warnings:  warnings,
	}, nil
}

// List returns all configured bundles with their local state and overlap info.
func (s *Service) List() ([]ListItem, error) {
	doc, err := s.loadConfig()
	if err != nil {
		return nil, err
	}
	st, err := s.loadState()
	if err != nil {
		return nil, err
	}
	items := make([]ListItem, 0, len(doc.bundles))
	for _, b := range doc.bundles {
		name := b.EffectiveName()
		bs := st.Bundles[name]
		_, overlap := doc.hasNativeOverlap(b, b.Plugin)
		skills := slices.Clone(bs.Skills)
		if skills == nil {
			skills = []string{}
		}
		mcps := sortedMapKeys(bs.MCPs)
		items = append(items, ListItem{
			Bundle:          b,
			State:           bs,
			NativeCoexists:  overlap,
			InstalledSkills: skills,
			InstalledMCPs:   mcps,
		})
	}
	return items, nil
}

// OwnedServers names the servers of plugin pi that bundle name already owns:
// those its state records and, as unpack and update adopt them on a machine
// without that state (a fresh clone of a project config), those identical in
// mcp.servers to what the plugin writes.
func (s *Service) OwnedServers(name string, pi PluginInfo) ([]string, error) {
	doc, err := s.loadConfig()
	if err != nil {
		return nil, err
	}
	idx, b := FindBundle(doc.bundles, name)
	if idx < 0 {
		return []string{}, nil
	}
	st, err := s.loadState()
	if err != nil {
		return nil, err
	}
	recorded := st.Bundles[name].MCPs
	mcpSrc, err := mcp.LoadSource(s.ConfigPath)
	if err != nil {
		return nil, err
	}
	owned := []string{}
	for _, mi := range pi.MCPServers {
		if _, ok := recorded[mi.Name]; ok {
			owned = append(owned, mi.Name)
			continue
		}
		existing, ok := mcpSrc.Servers[mi.Name]
		if !ok {
			continue
		}
		srv := mi.Server
		if b.MCP != nil && b.MCP.Targets != nil {
			srv.Targets = slices.Clone(b.MCP.Targets)
		}
		if hashMCPServer(existing) == hashMCPServer(srv) {
			owned = append(owned, mi.Name)
		}
	}
	return owned, nil
}

// HasBundle reports whether a bundle with the given name is configured.
func (s *Service) HasBundle(name string) (bool, error) {
	doc, err := s.loadConfig()
	if err != nil {
		return false, err
	}
	idx, _ := FindBundle(doc.bundles, name)
	return idx >= 0, nil
}

// Inspect returns one configured bundle by name.
func (s *Service) Inspect(name string) (*ListItem, error) {
	items, err := s.List()
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		if item.Bundle.EffectiveName() == name {
			cp := item
			return &cp, nil
		}
	}
	return nil, fmt.Errorf("unpacked plugin bundle %q not found", name)
}

// SelectPlugin finds the requested plugin, or the only one that can be unpacked when none is requested.
func SelectPlugin(plugins []PluginInfo, requested string) (*PluginInfo, error) {
	if requested != "" {
		for i := range plugins {
			if plugins[i].Name == requested {
				if plugins[i].Problem != "" {
					return nil, fmt.Errorf("plugin %q cannot be unpacked: %s", requested, plugins[i].Problem)
				}
				return &plugins[i], nil
			}
		}
		var names []string
		for _, p := range plugins {
			if p.Problem == "" {
				names = append(names, p.Name)
			}
		}
		if len(names) > 0 {
			return nil, fmt.Errorf("plugin %q not found in source (available: %s)", requested, strings.Join(names, ", "))
		}
		return nil, fmt.Errorf("plugin %q not found in source", requested)
	}
	var unpackable []*PluginInfo
	for i := range plugins {
		if plugins[i].Problem == "" {
			unpackable = append(unpackable, &plugins[i])
		}
	}
	if len(unpackable) == 1 {
		return unpackable[0], nil
	}
	if len(unpackable) == 0 {
		if len(plugins) == 1 && plugins[0].Problem != "" {
			return nil, fmt.Errorf("plugin %q cannot be unpacked: %s", plugins[0].Name, plugins[0].Problem)
		}
		return nil, fmt.Errorf("no unpackable Agent Plugins found in source")
	}
	names := make([]string, len(unpackable))
	for i, p := range unpackable {
		names[i] = p.Name
	}
	return nil, fmt.Errorf("source contains multiple plugins (%s); select one with --plugin <name>", strings.Join(names, ", "))
}

func skillDestRelPath(into, skillName string) string {
	if into == "" {
		return skillName
	}
	return path.Join(filepath.ToSlash(into), skillName)
}

// Unpack installs or updates an unpacked plugin bundle according to req.
func (s *Service) Unpack(ctx context.Context, req UnpackRequest) (*UnpackResult, error) {
	if strings.TrimSpace(req.Source) == "" {
		return nil, fmt.Errorf("source is required")
	}
	if req.Skills == nil && req.MCP == nil {
		return nil, fmt.Errorf("select skills and/or MCP servers to unpack (use --skills, --exclude-skills, --all-skills, --mcp, --exclude-mcp, or --all-mcp)")
	}
	if !req.DryRun {
		unlock, err := s.lock()
		if err != nil {
			return nil, err
		}
		defer unlock()
	}

	doc, err := s.loadConfig()
	if err != nil {
		return nil, err
	}
	st, err := s.loadState()
	if err != nil {
		return nil, err
	}

	acq, err := acquireSource(ctx, req.Source, req.SourceRef)
	if err != nil {
		return nil, err
	}
	defer acq.Cleanup()
	if err := checkReviewedCommit(req.Commit, acq.Commit, req.Reviewed); err != nil {
		return nil, err
	}

	plugins, discWarnings, err := discoverPlugins(acq.Root)
	if err != nil {
		return nil, err
	}
	pi, err := SelectPlugin(plugins, req.Plugin)
	if err != nil {
		return nil, err
	}

	b := Bundle{
		Name:      req.Name,
		Source:    acq.Normalized,
		SourceRef: req.SourceRef,
		Plugin:    pi.Name,
		Into:      strings.Trim(filepath.ToSlash(strings.TrimSpace(req.Into)), "/"),
		Skills:    req.Skills,
		MCP:       req.MCP,
	}
	if b.Name == "" {
		b.Name = pi.Name
	}
	if b.MCP != nil && b.MCP.Targets != nil {
		canonical := make(mcp.TargetList, len(b.MCP.Targets))
		for i, t := range b.MCP.Targets {
			canonical[i] = mcp.CanonicalTarget(t)
		}
		b.MCP.Targets = canonical
	}
	if err := validateBundle(b); err != nil {
		return nil, err
	}

	if b.Skills != nil && b.Into != "" {
		// Plugin namespaces also allow names such as my.plugin.
		if err := install.CheckGroup(s.SkillsSource, b.Into, nil); err != nil {
			return nil, err
		}
	}

	// Validate explicit include lists name real items in this plugin.
	if err := validateSelectionAgainstPlugin(b, *pi); err != nil {
		return nil, err
	}

	bundleName := b.EffectiveName()
	existingIdx, existing := FindBundle(doc.bundles, bundleName)
	// Unpacking the same plugin again changes its selection; another plugin
	// under the same name would take over the bundle and remove its items.
	if existingIdx >= 0 && (existing.Source != b.Source || existing.Plugin != b.Plugin) {
		return nil, fmt.Errorf("bundle %q already unpacks plugin %q from %s; use --name to unpack this one under another name", bundleName, existing.Plugin, existing.Source)
	}
	prevState := st.Bundles[bundleName]

	result := &UnpackResult{
		Bundle:   b,
		Version:  pi.Version,
		Commit:   acq.Commit,
		DryRun:   req.DryRun,
		Items:    []ItemAction{},
		Skipped:  slices.Clone(pi.Skipped),
		Warnings: append([]string{}, discWarnings...),
	}

	if nativeName, overlap := doc.hasNativeOverlap(b, pi.Name); overlap {
		result.Warnings = append(result.Warnings, fmt.Sprintf("plugin %q is also installed natively under plugins.%s; agents with the native plugin may load duplicate skills or MCP servers", pi.Name, nativeName))
	}

	// Reconcile skills & MCPs (validating collisions, running audit gate, persisting).
	applyOpts := applyBundleOptions{
		dryRun:         req.DryRun,
		force:          req.Force,
		skipAudit:      req.SkipAudit,
		acceptAudit:    req.AcceptAudit,
		confirmMCP:     req.ConfirmMCP,
		auditThreshold: req.AuditThreshold,
		checkCollision: true,
	}
	newState, items, warnings, err := s.applyPluginToWorkspace(b, *pi, acq, prevState, applyOpts)
	result.Items = items
	result.Warnings = append(result.Warnings, warnings...)
	if err != nil {
		return result, err
	}
	if req.DryRun {
		return result, nil
	}

	// Persist bundle declaration in config.yaml and local state.
	updatedBundles := slices.Clone(doc.bundles)
	if existingIdx >= 0 {
		updatedBundles[existingIdx] = b
	} else {
		updatedBundles = append(updatedBundles, b)
	}
	if err := s.saveBundles(updatedBundles); err != nil {
		return result, err
	}
	st.Bundles[bundleName] = newState
	if err := s.saveState(st); err != nil {
		return result, err
	}
	return result, nil
}

func validateSelectionAgainstPlugin(b Bundle, pi PluginInfo) error {
	skillSet := make(map[string]bool, len(pi.Skills))
	skillNames := make([]string, 0, len(pi.Skills))
	for _, sk := range pi.Skills {
		skillSet[sk.Name] = true
		skillNames = append(skillNames, sk.Name)
	}
	if b.Skills != nil && b.Skills.Include != nil {
		for _, want := range b.Skills.Include {
			if !skillSet[want] {
				return fmt.Errorf("skill %q not found in plugin %q (available: %s)", want, pi.Name, strings.Join(skillNames, ", "))
			}
		}
	}

	mcpSet := make(map[string]bool, len(pi.MCPServers))
	mcpNames := make([]string, 0, len(pi.MCPServers))
	for _, m := range pi.MCPServers {
		mcpSet[m.Name] = true
		mcpNames = append(mcpNames, m.Name)
	}
	skippedMCP := map[string]string{}
	for _, sk := range pi.Skipped {
		if sk.Kind == "mcp" {
			skippedMCP[sk.Name] = sk.Reason
		}
	}
	if b.MCP != nil && b.MCP.Include != nil {
		for _, want := range b.MCP.Include {
			if reason, isSkipped := skippedMCP[want]; isSkipped {
				return fmt.Errorf("MCP server %q in plugin %q cannot be unpacked: %s", want, pi.Name, reason)
			}
			if !mcpSet[want] {
				if len(mcpNames) == 0 {
					return fmt.Errorf("MCP server %q not found in plugin %q (plugin defines no portable MCP servers)", want, pi.Name)
				}
				return fmt.Errorf("MCP server %q not found in plugin %q (available: %s)", want, pi.Name, strings.Join(mcpNames, ", "))
			}
		}
	}
	return nil
}

type applyBundleOptions struct {
	dryRun         bool
	force          bool
	skipAudit      bool
	acceptAudit    bool
	confirmMCP     bool
	auditThreshold string
	checkCollision bool
}

type plannedSkill struct {
	item    SkillItem
	relPath string
	destDir string
	action  string // "install", "update", "up_to_date"
	// takeover marks a skill whose current copy goes to the trash before it is
	// replaced: one --force takes from outside the bundle, or a local edit
	// --force overwrites.
	takeover bool
}

type plannedMCP struct {
	name   string
	server mcp.Server
	action string // "install", "update", "up_to_date"
	detail string
	// runs lists what the server would newly run or receive ("command: a → b"),
	// which applies only once confirmed. A server the user asked for has none.
	runs []string
}

type stagedSkill struct {
	plan     plannedSkill
	stageDir string
	cleanup  func()
	// accepted holds the audit.AcceptKey values that --accept-audit accepted for
	// this skill, recorded in metadata only once the skill is published.
	accepted []string
}

func (s *Service) applyPluginToWorkspace(
	b Bundle,
	pi PluginInfo,
	acq *acquiredSource,
	prev BundleState,
	opts applyBundleOptions,
) (BundleState, []ItemAction, []string, error) {
	store, err := install.LoadMetadataWithMigration(s.SkillsSource, "")
	if err != nil {
		return prev, nil, nil, err
	}
	mcpSrc, mcpLoadErr := mcp.LoadSource(s.ConfigPath)
	if mcpLoadErr != nil {
		mcpSrc = &mcp.Source{Servers: map[string]mcp.Server{}}
	}

	plannedSkills, skillsToRemove, skillModItems, skillWarnings, err := s.planBundleSkills(b, pi, store, opts)
	if err != nil {
		return prev, skillModItems, skillWarnings, err
	}
	plannedMCPs, mcpsToRemove, mcpModItems, mcpWarnings, err := s.planBundleMCPs(b, pi, prev, mcpSrc, opts)
	if err != nil {
		return prev, append(skillModItems, mcpModItems...), append(skillWarnings, mcpWarnings...), err
	}
	// mcp.servers refuses some servers (no targets and no MCP defaults) only when it
	// saves them, after the skills are published, which would leave those skills owned
	// by a bundle that is never saved. Ask it first, so a dry run reports it too.
	if err := s.checkBundleMCPs(plannedMCPs); err != nil {
		return prev, append(skillModItems, mcpModItems...), append(skillWarnings, mcpWarnings...), err
	}

	items := append(skillModItems, mcpModItems...)
	warnings := append(skillWarnings, mcpWarnings...)

	if opts.dryRun {
		items = s.appendDryRunItems(store, opts.force, items, plannedSkills, skillsToRemove, plannedMCPs, mcpsToRemove)
		return prev, items, warnings, nil
	}
	// A server that is new or would run something else is the user's to review first:
	// stop before anything is written, with the plan listing what changes.
	if unconfirmed := unconfirmedMCPs(plannedMCPs, opts); len(unconfirmed) > 0 {
		items = s.appendDryRunItems(store, opts.force, items, plannedSkills, skillsToRemove, plannedMCPs, mcpsToRemove)
		return prev, items, warnings, fmt.Errorf("%w: %s", ErrMCPChangeUnconfirmed, strings.Join(unconfirmed, ", "))
	}

	staged, auditItems, auditWarnings, auditErr := s.stageAndAuditSkills(plannedSkills, acq.CloneURL, opts)
	defer func() {
		for _, stg := range staged {
			stg.cleanup()
		}
	}()
	items = append(items, auditItems...)
	warnings = append(warnings, auditWarnings...)
	if auditErr != nil {
		return prev, items, warnings, auditErr
	}
	newOwnedSkills, pubItems, pubWarnings, err := s.publishBundleSkills(b, pi, acq, store, plannedSkills, staged, skillsToRemove, items, opts)
	items = append(items, pubItems...)
	warnings = append(warnings, pubWarnings...)
	if err != nil {
		return prev, items, warnings, err
	}

	newOwnedMCPs, mcpItems, mcpApplyWarnings, err := s.applyBundleMCPMutations(prev, mcpSrc, plannedMCPs, mcpsToRemove, items, opts)
	items = append(items, mcpItems...)
	warnings = append(warnings, mcpApplyWarnings...)
	if err != nil {
		return prev, items, warnings, err
	}

	knownSkills := make([]string, len(pi.Skills))
	for i, sk := range pi.Skills {
		knownSkills[i] = sk.Name
	}
	knownMCPs := make([]string, len(pi.MCPServers))
	for i, m := range pi.MCPServers {
		knownMCPs[i] = m.Name
	}
	nextState := BundleState{
		Commit:      acq.Commit,
		Version:     pi.Version,
		PluginPath:  pi.Path,
		KnownSkills: knownSkills,
		KnownMCPs:   knownMCPs,
		Skills:      slices.Sorted(maps.Keys(newOwnedSkills)),
		MCPs:        newOwnedMCPs,
		Selection:   selectionFingerprint(b),
	}
	return nextState, items, warnings, nil
}

// ownedSkillPaths returns the source-relative paths of the skills whose
// metadata names the bundle. The metadata is the only record of ownership: a
// skill another install replaced, or one the bundle never wrote, is not the
// bundle's to update or remove, whatever the machine-local state lists.
func ownedSkillPaths(store *install.MetadataStore, bundleName string) map[string]bool {
	owned := map[string]bool{}
	for _, key := range store.List() {
		if e := store.Get(key); e != nil && e.Bundle == bundleName {
			owned[filepath.ToSlash(install.KeyToRelPath(key, e))] = true
		}
	}
	return owned
}

// conflictItem reports a selected item whose name is already taken by
// something the bundle does not own; check and update leave it alone.
func conflictItem(kind, name, bundleName string) ItemAction {
	what := "a skill"
	if kind == "mcp" {
		what = "an MCP server"
	}
	return ItemAction{
		Kind:   kind,
		Name:   name,
		Action: "conflict",
		Reason: fmt.Sprintf("%s not unpacked by bundle %q already uses this name; skipped", what, bundleName),
	}
}

func (s *Service) skillRemoval(store *install.MetadataStore, rel string, force bool) ItemAction {
	action := ItemAction{Kind: "skill", Name: rel, Action: "remove"}
	entry := store.GetByPath(rel)
	if !force && entry != nil && len(entry.FileHashes) > 0 {
		dir := filepath.Join(s.SkillsSource, filepath.FromSlash(rel))
		if hashes, err := install.ComputeFileHashes(dir); err == nil && !maps.Equal(hashes, entry.FileHashes) {
			action.Action = "modified"
			action.Reason = "edited locally; kept on disk as your own (skillshare uninstall removes it)"
		}
	}
	return action
}

func (s *Service) planBundleSkills(
	b Bundle,
	pi PluginInfo,
	store *install.MetadataStore,
	opts applyBundleOptions,
) ([]plannedSkill, []string, []ItemAction, []string, error) {
	bundleName := b.EffectiveName()
	prevOwned := ownedSkillPaths(store, bundleName)

	var planned []plannedSkill
	var modifiedItems []ItemAction
	var warnings []string
	selectedPaths := map[string]bool{}

	for _, sk := range pi.Skills {
		if !b.Skills.Selects(sk.Name) {
			continue
		}
		rel := skillDestRelPath(b.Into, sk.Name)
		destDir := filepath.Join(s.SkillsSource, filepath.FromSlash(rel))
		selectedPaths[rel] = true

		owned := prevOwned[rel]
		entry := store.GetByPath(rel)

		if _, statErr := os.Lstat(destDir); statErr == nil {
			if !owned {
				if !opts.checkCollision {
					// Only unpack may take a name over; check and update report it.
					modifiedItems = append(modifiedItems, conflictItem("skill", rel, bundleName))
					continue
				}
				if !opts.force {
					return nil, nil, modifiedItems, warnings, fmt.Errorf("skill %q already exists in %s and is not owned by bundle %q; use --into %s to namespace it or --force to replace it", rel, s.SkillsSource, bundleName, pi.Name)
				}
				planned = append(planned, plannedSkill{item: sk, relPath: rel, destDir: destDir, action: "update", takeover: true})
				continue
			}
			srcHashes, hashErr := install.ComputeFileHashes(sk.Dir)
			curHashes, curErr := install.ComputeFileHashes(destDir)
			locallyEdited := entry != nil && len(entry.FileHashes) > 0 && curErr == nil && !maps.Equal(curHashes, entry.FileHashes)
			if locallyEdited && !opts.force {
				modifiedItems = append(modifiedItems, ItemAction{
					Kind:   "skill",
					Name:   rel,
					Action: "modified",
					Reason: "edited locally; skipped (use --force to overwrite)",
				})
				warnings = append(warnings, fmt.Sprintf("skill %q has local edits and was skipped (use --force to overwrite)", rel))
				continue
			}
			if hashErr == nil && curErr == nil && maps.Equal(srcHashes, curHashes) && !locallyEdited {
				planned = append(planned, plannedSkill{item: sk, relPath: rel, destDir: destDir, action: "up_to_date"})
			} else {
				// --force replaces a local edit only after moving it to the trash.
				planned = append(planned, plannedSkill{item: sk, relPath: rel, destDir: destDir, action: "update", takeover: locallyEdited})
			}
		} else {
			planned = append(planned, plannedSkill{item: sk, relPath: rel, destDir: destDir, action: "install"})
		}
	}

	var toRemove []string
	for _, rel := range slices.Sorted(maps.Keys(prevOwned)) {
		if !selectedPaths[rel] {
			toRemove = append(toRemove, rel)
		}
	}
	return planned, toRemove, modifiedItems, warnings, nil
}

func (s *Service) planBundleMCPs(
	b Bundle,
	pi PluginInfo,
	prev BundleState,
	mcpSrc *mcp.Source,
	opts applyBundleOptions,
) ([]plannedMCP, []string, []ItemAction, []string, error) {
	bundleName := b.EffectiveName()
	var planned []plannedMCP
	var modifiedItems []ItemAction
	var warnings []string
	selected := map[string]bool{}

	for _, mi := range pi.MCPServers {
		if !b.MCP.Selects(mi.Name) {
			continue
		}
		warnings = append(warnings, mi.Warnings...)
		srv := mi.Server
		if b.MCP != nil && b.MCP.Targets != nil {
			srv.Targets = slices.Clone(b.MCP.Targets)
		}
		selected[mi.Name] = true

		prevHash, owned := prev.MCPs[mi.Name]
		existing, exists := mcpSrc.Servers[mi.Name]
		if exists {
			if !owned {
				// A server identical to what the plugin writes is the bundle's: on a
				// machine without bundle state (a fresh clone of a project config)
				// the bundle wrote it there.
				if hashMCPServer(existing) == hashMCPServer(srv) {
					planned = append(planned, plannedMCP{name: mi.Name, server: srv, action: "up_to_date"})
					continue
				}
				if !opts.checkCollision {
					modifiedItems = append(modifiedItems, conflictItem("mcp", mi.Name, bundleName))
					continue
				}
				if !opts.force {
					return nil, nil, modifiedItems, warnings, fmt.Errorf("MCP server %q already exists in mcp.servers and is not owned by bundle %q; use --force to replace it", mi.Name, bundleName)
				}
				planned = append(planned, plannedMCP{
					name:   mi.Name,
					server: srv,
					action: "update",
					detail: describeMCPDiff(existing, srv),
					// The user's own server: its values are theirs, not echoed.
					runs: mcpRunChanges(existing, srv, false),
				})
				continue
			}
			curHash := hashMCPServer(existing)
			wantHash := hashMCPServer(srv)
			// An entry that already matches the plugin is up to date even if it
			// differs from the recorded hash: editing the bundle's mcp.targets and
			// the server's targets together is not a local edit to protect, and
			// recording it as up to date refreshes the hash.
			if curHash == wantHash {
				planned = append(planned, plannedMCP{name: mi.Name, server: srv, action: "up_to_date"})
				continue
			}
			if prevHash != "" && curHash != prevHash && !opts.force {
				modifiedItems = append(modifiedItems, ItemAction{
					Kind:   "mcp",
					Name:   mi.Name,
					Action: "modified",
					Reason: "edited locally in mcp.servers; skipped (use --force to overwrite)",
				})
				warnings = append(warnings, fmt.Sprintf("MCP server %q was edited locally and skipped (use --force to overwrite)", mi.Name))
				continue
			}
			planned = append(planned, plannedMCP{
				name:   mi.Name,
				server: srv,
				action: "update",
				detail: describeMCPDiff(existing, srv),
				// Old values are shown only while they are what the bundle wrote;
				// a local edit --force overwrites may hold the user's secrets.
				runs: mcpRunChanges(existing, srv, curHash == prevHash),
			})
		} else {
			pm := plannedMCP{name: mi.Name, server: srv, action: "install"}
			// Only unpack checks collisions; it adds the servers the user chose, by
			// name or from those the plugin had then. The recorded hash is a server
			// confirmed before and removed from mcp.servers since, so not new either.
			chosen := opts.checkCollision && (b.MCP.Include != nil || len(prev.KnownMCPs)+len(prev.KnownSkills) == 0 || slices.Contains(prev.KnownMCPs, mi.Name))
			if chosen || prevHash == hashMCPServer(srv) {
				pm.detail = describeMCPServer(srv)
			} else {
				pm.runs = append([]string{describeMCPServer(srv)}, mcpRunChanges(mcp.Server{Command: srv.Command, Args: srv.Args, URL: srv.URL}, srv, false)...)
			}
			planned = append(planned, pm)
		}
	}

	var toRemove []string
	for _, name := range sortedMapKeys(prev.MCPs) {
		if !selected[name] {
			toRemove = append(toRemove, name)
		}
	}
	return planned, toRemove, modifiedItems, warnings, nil
}

func (s *Service) appendDryRunItems(store *install.MetadataStore, force bool, items []ItemAction, plannedSkills []plannedSkill, skillsToRemove []string, plannedMCPs []plannedMCP, mcpsToRemove []string) []ItemAction {
	for _, ps := range plannedSkills {
		items = append(items, ItemAction{Kind: "skill", Name: ps.relPath, Action: ps.action})
	}
	for _, rel := range skillsToRemove {
		items = append(items, s.skillRemoval(store, rel, force))
	}
	for _, pm := range plannedMCPs {
		items = append(items, plannedMCPItem(pm))
	}
	for _, name := range mcpsToRemove {
		items = append(items, ItemAction{Kind: "mcp", Name: name, Action: "remove"})
	}
	return items
}

// plannedMCPItem reports a planned server: its summary, then each change to what it runs.
func plannedMCPItem(pm plannedMCP) ItemAction {
	act := ItemAction{Kind: "mcp", Name: pm.name, Action: pm.action, Confirm: len(pm.runs) > 0}
	if pm.detail != "" {
		act.Details = []string{pm.detail}
	}
	act.Details = append(act.Details, pm.runs...)
	return act
}

// ErrMCPChangeUnconfirmed reports servers an update adds, or changes in what they
// run or receive, which needs ConfirmMCP; nothing was written.
var ErrMCPChangeUnconfirmed = errors.New("MCP servers would be added or changed; review and confirm them")

func unconfirmedMCPs(planned []plannedMCP, opts applyBundleOptions) []string {
	if opts.confirmMCP {
		return nil
	}
	var names []string
	for _, pm := range planned {
		if len(pm.runs) > 0 {
			names = append(names, pm.name)
		}
	}
	return names
}

// mcpRunChanges lists what a server runs, connects to and receives, for each
// field an update changes: old → new, or only the new value when the old
// one is not the bundle's to show.
func mcpRunChanges(old, cur mcp.Server, showOld bool) []string {
	display := func(s string) string { // unset, not an empty value
		if s == "" {
			return ""
		}
		return displayText(s)
	}
	out := appendMCPChange(nil, "command", display(old.Command), display(cur.Command), showOld)
	out = appendMCPChange(out, "args", displayArgs(old.Args), displayArgs(cur.Args), showOld)
	out = appendMCPChange(out, "url", display(old.URL), display(cur.URL), showOld)
	before, after := mcpReceives(old), mcpReceives(cur)
	fields := maps.Clone(before)
	maps.Copy(fields, after)
	for _, field := range slices.Sorted(maps.Keys(fields)) {
		out = appendMCPChange(out, field, before[field], after[field], showOld)
	}
	return out
}

// mcpReceives is what a server gets from the user's side, for display: its bearer
// token, environment and headers. They can load other code into the same command,
// or send the same URL another of the user's variables.
func mcpReceives(s mcp.Server) map[string]string {
	out := map[string]string{}
	if s.BearerToken != nil {
		out["bearerToken"] = displayValue(*s.BearerToken)
	}
	for name, v := range s.Env {
		out["env."+displayText(name)] = displayValue(v)
	}
	for name, v := range s.Headers {
		out["headers."+displayText(name)] = displayValue(v)
	}
	return out
}

func appendMCPChange(out []string, field, old, cur string, showOld bool) []string {
	switch {
	case old == cur:
		return out
	case showOld:
		return append(out, fmt.Sprintf("%s: %s → %s", field, orNone(old), orNone(cur)))
	default:
		return append(out, fmt.Sprintf("%s: now %s", field, orNone(cur)))
	}
}

func displayValue(v mcp.Value) string {
	if v.FromEnv != "" {
		return "${" + v.FromEnv + "}"
	}
	return displayText(v.Literal)
}

func displayArgs(args []string) string {
	out := make([]string, len(args))
	for i, a := range args {
		out[i] = displayText(a)
	}
	return strings.Join(out, " ")
}

// displayText quotes plugin text the user confirms when it could show as something
// else: where it ends is unclear, it holds characters that do not print, or it
// reads like part of appendMCPChange's own format.
func displayText(s string) string {
	switch {
	case strings.Contains(s, "→"):
		return strconv.QuoteToASCII(s)
	case s == "", s == "now", s == "(none)", strings.ContainsAny(s, " \"'"),
		strings.ContainsFunc(s, func(r rune) bool { return !unicode.IsPrint(r) }):
		return strconv.Quote(s)
	}
	return s
}

func orNone(s string) string {
	if s == "" {
		return "(none)"
	}
	return s
}

// stageAndAuditSkills audits copies of the planned skills. repoURL is the
// repository they come from, as their metadata will record it.
func (s *Service) stageAndAuditSkills(plannedSkills []plannedSkill, repoURL string, opts applyBundleOptions) ([]stagedSkill, []ItemAction, []string, error) {
	threshold := s.effectiveThreshold(opts.auditThreshold)
	var staged []stagedSkill
	var items []ItemAction
	var warnings []string
	var blockedErrs []string

	for _, ps := range plannedSkills {
		if ps.action == "up_to_date" {
			items = append(items, ItemAction{Kind: "skill", Name: ps.relPath, Action: "up_to_date"})
			continue
		}
		tmpParent, err := os.MkdirTemp("", "skillshare-bundle-stage-")
		if err != nil {
			return staged, items, warnings, err
		}
		stageDir := filepath.Join(tmpParent, ps.item.Name)
		cleanup := func() { _ = os.RemoveAll(tmpParent) }
		if err := copySkillDir(ps.item.Dir, stageDir); err != nil {
			cleanup()
			return staged, items, warnings, fmt.Errorf("stage skill %q: %w", ps.relPath, err)
		}
		var accepted []string
		if !opts.skipAudit {
			scanRes, scanErr := audit.ScanSkillFrom(stageDir, repoURL, s.ProjectRoot, nil)
			if scanErr != nil {
				cleanup()
				return staged, items, warnings, fmt.Errorf("audit skill %q: %w", ps.relPath, scanErr)
			}
			scanRes.Threshold = threshold
			// acceptedKeyPath needs the absolute skill path to derive its key.
			install.ApplyAcceptedFindings(s.SkillsSource, ps.destDir, scanRes)
			scanRes.IsBlocked = scanRes.HasSeverityAtOrAbove(threshold)
			if scanRes.IsBlocked && !opts.acceptAudit {
				cleanup()
				msg := formatBlockedAudit(ps.relPath, scanRes, threshold)
				items = append(items, ItemAction{Kind: "skill", Name: ps.relPath, Action: "blocked", Reason: msg})
				blockedErrs = append(blockedErrs, msg)
				continue
			}
			if scanRes.IsBlocked && opts.acceptAudit {
				warnings = append(warnings, fmt.Sprintf("skill %q had audit findings at/above %s; accepted with --accept-audit", ps.relPath, threshold))
				accepted = scanRes.AcceptKeysAtOrAbove(threshold)
			}
			if ps.takeover {
				// The user's copy goes to trash with its record. Text it accepted let
				// this copy pass, so that text has to stay accepted.
				for _, f := range scanRes.Findings {
					if f.Acknowledged && audit.HasAcceptEvidence(f) {
						accepted = append(accepted, audit.AcceptKey(f))
					}
				}
			}
		}
		staged = append(staged, stagedSkill{plan: ps, stageDir: stageDir, cleanup: cleanup, accepted: accepted})
	}
	if len(blockedErrs) > 0 {
		return staged, items, warnings, fmt.Errorf("security audit blocked %d skill(s):\n%s\n%w", len(blockedErrs), strings.Join(blockedErrs, "\n"), audit.ErrBlocked)
	}
	return staged, items, warnings, nil
}

func (s *Service) publishBundleSkills(
	b Bundle,
	pi PluginInfo,
	acq *acquiredSource,
	store *install.MetadataStore,
	plannedSkills []plannedSkill,
	staged []stagedSkill,
	skillsToRemove []string,
	priorItems []ItemAction,
	opts applyBundleOptions,
) (map[string]bool, []ItemAction, []string, error) {
	root, err := sourcefs.Create(s.SkillsSource)
	if err != nil {
		return nil, nil, nil, err
	}
	defer root.Close()
	owned := map[string]bool{}
	for _, ps := range plannedSkills {
		if ps.action == "up_to_date" {
			owned[ps.relPath] = true
		}
	}
	for _, it := range priorItems {
		if it.Kind == "skill" && it.Action == "modified" {
			owned[it.Name] = true
		}
	}

	var items []ItemAction
	var warnings []string

	// Moving a skill or its parent to trash prunes its audit acceptances.
	// Keep earlier acceptances only for copies the bundle already owned.
	var takeovers []string
	accepted := map[string][]string{}
	for _, stg := range staged {
		rel := stg.plan.relPath
		if stg.plan.takeover {
			takeovers = append(takeovers, rel)
		}
		if e := store.GetByPath(rel); e != nil && e.Bundle == b.Name {
			accepted[rel] = slices.Clone(store.AuditAccepted[rel])
		}
	}
	trashWarnings, err := s.trashSkills(root, store, takeovers, opts.force)
	warnings = append(warnings, trashWarnings...)
	if err != nil {
		return nil, items, warnings, err
	}
	// Check and move deselected parents before installing anything under them.
	var removed []string
	for _, rel := range skillsToRemove {
		action := s.skillRemoval(store, rel, opts.force)
		items = append(items, action)
		if action.Action == "modified" {
			s.releaseEditedSkill(store.GetByPath(rel))
			warnings = append(warnings, fmt.Sprintf("deselected skill %q has local edits and was kept as your own; remove it with: skillshare uninstall %s", rel, rel))
		} else {
			removed = append(removed, rel)
		}
	}
	trashWarnings, trashErr := s.trashSkills(root, store, removed, opts.force)
	warnings = append(warnings, trashWarnings...)

	var installErr error
	for _, stg := range staged {
		ps := stg.plan
		name := filepath.FromSlash(ps.relPath)
		if err := root.RemoveAll(name); err != nil {
			installErr = fmt.Errorf("replace skill %q: %w", ps.relPath, err)
			break
		}
		if err := root.MkdirAll(filepath.Dir(name), 0755); err != nil {
			installErr = err
			break
		}
		if err := root.CopyIn(stg.stageDir, name); err != nil {
			installErr = fmt.Errorf("install skill %q: %w", ps.relPath, err)
			break
		}
		hashes, err := install.ComputeFileHashes(ps.destDir)
		if err != nil {
			installErr = fmt.Errorf("hash skill %q: %w", ps.relPath, err)
			break
		}
		store.AcceptFindings(ps.relPath, accepted[ps.relPath])
		store.AcceptFindings(ps.relPath, stg.accepted)
		store.Set(ps.relPath, buildSkillMetadataEntry(b, pi, ps.item, acq, hashes))
		owned[ps.relPath] = true
		items = append(items, ItemAction{Kind: "skill", Name: ps.relPath, Action: ps.action})
	}

	// Persist releases and completed installs even if a later move or copy failed.
	ignored := owned
	if s.ProjectRoot != "" && acq.IsLocal {
		// Teammates cannot restore a plugin from a path outside the project.
		_, inside := projectPluginPath(s.ProjectRoot, acq.Normalized)
		_, resolvedInside := projectPluginPath(utils.ResolveExisting(s.ProjectRoot), acq.Root)
		if !inside || !resolvedInside {
			ignored = nil
		}
	}
	warnings, err = s.saveBundleSkills(store, ignored, skillsToRemove, errors.Join(trashErr, installErr), warnings)
	if err != nil {
		return nil, items, warnings, err
	}
	return owned, items, warnings, nil
}

// ErrSourceMoved reports that a plugin source resolves to another commit than the
// one the caller reviewed, so what it accepted may no longer be what is applied.
var ErrSourceMoved = errors.New("the plugin source changed since it was reviewed; review it again")

// checkReviewedCommit holds a caller to the commit it reviewed. An empty one
// binds only when bound is set, and then matches only a source without a commit.
func checkReviewedCommit(reviewed, current string, bound bool) error {
	if reviewed == current || (reviewed == "" && !bound) {
		return nil
	}
	if reviewed == "" {
		return fmt.Errorf("%w (reviewed without a commit, now %s)", ErrSourceMoved, shortCommit(current))
	}
	return fmt.Errorf("%w (reviewed %s, now %s)", ErrSourceMoved, shortCommit(reviewed), shortCommit(current))
}

func shortCommit(c string) string {
	if len(c) > 7 {
		return c[:7]
	}
	return c
}

// checkBundleMCPs asks mcp.servers whether it would accept the servers the
// bundle adds or changes, without saving them.
func (s *Service) checkBundleMCPs(planned []plannedMCP) error {
	var mutations []mcp.Mutation
	for _, pm := range planned {
		if pm.action == "up_to_date" {
			continue
		}
		srv := pm.server
		mutations = append(mutations, mcp.Mutation{Name: pm.name, Server: &srv, Replace: true})
	}
	if len(mutations) == 0 {
		return nil
	}
	if _, err := s.mcpService().PreviewMutations(mutations); err != nil {
		return fmt.Errorf("update mcp.servers: %w", err)
	}
	return nil
}

func (s *Service) applyBundleMCPMutations(
	prev BundleState,
	mcpSrc *mcp.Source,
	plannedMCPs []plannedMCP,
	mcpsToRemove []string,
	priorItems []ItemAction,
	opts applyBundleOptions,
) (map[string]string, []ItemAction, []string, error) {
	var mutations []mcp.Mutation
	var items []ItemAction
	var warnings []string

	owned := map[string]string{}
	for _, it := range priorItems {
		if it.Kind == "mcp" && it.Action == "modified" {
			if h, ok := prev.MCPs[it.Name]; ok {
				owned[it.Name] = h
			}
		}
	}
	for _, pm := range plannedMCPs {
		if pm.action == "up_to_date" {
			owned[pm.name] = hashMCPServer(pm.server)
			items = append(items, ItemAction{Kind: "mcp", Name: pm.name, Action: "up_to_date"})
			continue
		}
		srvCopy := pm.server
		mutations = append(mutations, mcp.Mutation{Name: pm.name, Server: &srvCopy, Replace: true})
		owned[pm.name] = hashMCPServer(pm.server)
		items = append(items, plannedMCPItem(pm))
	}
	for _, name := range mcpsToRemove {
		existing, exists := mcpSrc.Servers[name]
		if !exists {
			continue
		}
		prevHash := prev.MCPs[name]
		if prevHash != "" && hashMCPServer(existing) != prevHash && !opts.force {
			items = append(items, ItemAction{
				Kind:   "mcp",
				Name:   name,
				Action: "modified",
				Reason: "edited locally; left in mcp.servers (use --force to remove)",
			})
			warnings = append(warnings, fmt.Sprintf("deselected MCP server %q has local edits and was kept (use --force to remove)", name))
			owned[name] = prevHash
			continue
		}
		mutations = append(mutations, mcp.Mutation{Name: name, Remove: true})
		items = append(items, ItemAction{Kind: "mcp", Name: name, Action: "remove"})
	}
	if len(mutations) > 0 {
		if _, err := s.mcpService().MutateBatch(mutations, "", false); err != nil {
			return nil, items, warnings, fmt.Errorf("update mcp.servers: %w", err)
		}
	}
	return owned, items, warnings, nil
}

func formatBlockedAudit(skillName string, res *audit.Result, threshold string) string {
	var lines []string
	for _, f := range res.Findings {
		if audit.SeverityRank(f.Severity) <= audit.SeverityRank(threshold) {
			lines = append(lines, fmt.Sprintf("  %s [%s]: %s (%s:%d)", skillName, f.Severity, f.Message, f.File, f.Line))
		}
	}
	if len(lines) == 0 {
		return fmt.Sprintf("%s: audit findings at/above %s", skillName, threshold)
	}
	return strings.Join(lines, "\n")
}

func buildSkillMetadataEntry(b Bundle, pi PluginInfo, sk SkillItem, acq *acquiredSource, hashes map[string]string) *install.MetadataEntry {
	subdir := sk.RelPath
	if pi.Path != "" && pi.Path != "." {
		subdir = path.Join(pi.Path, sk.RelPath)
	}
	if acq.Subdir != "" {
		subdir = path.Join(acq.Subdir, subdir)
	}
	sourceStr := acq.Normalized
	if acq.IsLocal {
		sourceStr = sk.Dir
	} else {
		sourceStr = strings.TrimRight(acq.CloneURL, "/") + "/" + subdir
	}
	entryType := "git"
	if acq.IsLocal {
		entryType = "local"
	} else if strings.Contains(acq.CloneURL, "github.com") {
		entryType = "github"
	}
	ver := pi.Version
	if ver == "" && len(acq.Commit) >= 7 {
		ver = acq.Commit[:7]
	}
	return &install.MetadataEntry{
		Source:      sourceStr,
		Type:        entryType,
		Group:       b.Into,
		Branch:      b.SourceRef,
		Into:        b.Into,
		InstalledAt: time.Now().UTC(),
		RepoURL:     acq.CloneURL,
		Subdir:      subdir,
		Version:     ver,
		Commit:      acq.Commit,
		FileHashes:  hashes,
		Bundle:      b.EffectiveName(),
	}
}

// Check inspects configured bundles (or specific named bundles) for upstream or local changes.
func (s *Service) Check(ctx context.Context, names ...string) ([]CheckResult, error) {
	doc, err := s.loadConfig()
	if err != nil {
		return nil, err
	}
	st, err := s.loadState()
	if err != nil {
		return nil, err
	}
	selected, err := filterBundles(doc.bundles, names)
	if err != nil {
		return nil, err
	}
	if len(selected) == 0 {
		return []CheckResult{}, nil
	}

	store, err := install.LoadMetadata(s.SkillsSource)
	if err != nil {
		return nil, err
	}
	mcpSrc, _ := mcp.LoadSource(s.ConfigPath)
	if mcpSrc == nil {
		mcpSrc = &mcp.Source{Servers: map[string]mcp.Server{}}
	}

	cache := map[string]*acquiredSource{}
	defer func() {
		for _, acq := range cache {
			acq.Cleanup()
		}
	}()

	results := make([]CheckResult, 0, len(selected))
	for _, b := range selected {
		name := b.EffectiveName()
		prev := st.Bundles[name]
		res := CheckResult{
			Name:          name,
			Source:        b.Source,
			Plugin:        b.Plugin,
			CurrentCommit: prev.Commit,
			CurrentVer:    prev.Version,
		}

		// Detect local drift first.
		localModItems, missingLocal := s.detectLocalDrift(b, prev, store, mcpSrc)

		if canSkipFetch(b, b.SourceRef, prev, localModItems, missingLocal) {
			if head, headErr := remoteHead(ctx, b.Source); headErr == nil && head == prev.Commit {
				res.Status = "up_to_date"
				res.LatestCommit = head
				res.LatestVer = prev.Version
				results = append(results, res)
				continue
			}
		}

		acq, err := acquireCached(ctx, cache, b.Source, b.SourceRef)
		if err != nil {
			res.Status = "error"
			res.Error = err.Error()
			results = append(results, res)
			continue
		}
		plugins, discWarnings, err := discoverPlugins(acq.Root)
		if err != nil {
			res.Status = "error"
			res.Error = err.Error()
			results = append(results, res)
			continue
		}
		pi, err := SelectPlugin(plugins, b.Plugin)
		if err != nil {
			res.Status = "error"
			res.Error = err.Error()
			results = append(results, res)
			continue
		}

		res.LatestCommit = acq.Commit
		res.LatestVer = pi.Version
		res.Skipped = slices.Clone(pi.Skipped)
		res.Warnings = append(res.Warnings, discWarnings...)

		_, items, warnings, applyErr := s.applyPluginToWorkspace(b, *pi, acq, prev, applyBundleOptions{dryRun: true})
		res.Warnings = append(res.Warnings, warnings...)
		if applyErr != nil {
			res.Status = "error"
			res.Error = applyErr.Error()
			results = append(results, res)
			continue
		}
		res.Items = items
		res.NewSkills, res.NewMCPs = findNewUpstreamItems(b, *pi, prev)

		hasUpdate := false
		hasConflict := false
		hasModified := false
		for _, it := range items {
			switch it.Action {
			case "install", "update", "remove":
				hasUpdate = true
			case "conflict":
				hasConflict = true
			case "modified":
				hasModified = true
			}
		}
		switch {
		case hasUpdate:
			res.Status = "update_available"
		case hasConflict:
			res.Status = "conflict"
		case hasModified:
			res.Status = "modified"
		default:
			res.Status = "up_to_date"
		}
		results = append(results, res)
	}
	return results, nil
}

// Update refreshes one or more configured bundles (or all when opts.All is true).
func (s *Service) Update(ctx context.Context, opts UpdateOptions) ([]UpdateResult, error) {
	if !opts.DryRun {
		unlock, err := s.lock()
		if err != nil {
			return nil, err
		}
		defer unlock()
	}
	doc, err := s.loadConfig()
	if err != nil {
		return nil, err
	}
	st, err := s.loadState()
	if err != nil {
		return nil, err
	}

	var names []string
	if !opts.All {
		names = opts.Names
	}
	selected, err := filterBundles(doc.bundles, names)
	if err != nil {
		return nil, err
	}
	if len(selected) == 0 {
		return []UpdateResult{}, nil
	}

	store, err := install.LoadMetadata(s.SkillsSource)
	if err != nil {
		return nil, err
	}
	mcpSrc, _ := mcp.LoadSource(s.ConfigPath)
	if mcpSrc == nil {
		mcpSrc = &mcp.Source{Servers: map[string]mcp.Server{}}
	}

	cache := map[string]*acquiredSource{}
	defer func() {
		for _, acq := range cache {
			acq.Cleanup()
		}
	}()

	results := make([]UpdateResult, 0, len(selected))
	bundlesChanged := false
	updatedBundles := slices.Clone(doc.bundles)

	for _, b := range selected {
		name := b.EffectiveName()
		prev := st.Bundles[name]
		ref := b.SourceRef
		if opts.SourceRef != "" {
			ref = opts.SourceRef
		}

		res := UpdateResult{
			Name:          name,
			CurrentCommit: prev.Commit,
			Version:       prev.Version,
		}

		localModItems, missingLocal := s.detectLocalDrift(b, prev, store, mcpSrc)
		if !opts.Force && canSkipFetch(b, ref, prev, localModItems, missingLocal) {
			if head, headErr := remoteHead(ctx, b.Source); headErr == nil && head == prev.Commit {
				res.Status = "up_to_date"
				res.LatestCommit = head
				results = append(results, res)
				continue
			}
		}

		acq, err := acquireCached(ctx, cache, b.Source, ref)
		if err == nil {
			err = checkReviewedCommit(opts.Commit, acq.Commit, opts.Reviewed)
		}
		if err != nil {
			res.Status = "failed"
			res.Error = err.Error()
			results = append(results, res)
			continue
		}
		plugins, discWarnings, err := discoverPlugins(acq.Root)
		if err != nil {
			res.Status = "failed"
			res.Error = err.Error()
			results = append(results, res)
			continue
		}
		pi, err := SelectPlugin(plugins, b.Plugin)
		if err != nil {
			res.Status = "failed"
			res.Error = err.Error()
			results = append(results, res)
			continue
		}

		bRun := b
		bRun.SourceRef = ref
		res.LatestCommit = acq.Commit
		res.Version = pi.Version
		res.Skipped = slices.Clone(pi.Skipped)
		res.Warnings = append(res.Warnings, discWarnings...)
		res.NewSkills, res.NewMCPs = findNewUpstreamItems(bRun, *pi, prev)

		nextState, items, warnings, applyErr := s.applyPluginToWorkspace(bRun, *pi, acq, prev, applyBundleOptions{
			dryRun:         opts.DryRun,
			force:          opts.Force,
			skipAudit:      opts.SkipAudit,
			acceptAudit:    opts.AcceptAudit,
			confirmMCP:     opts.ConfirmMCP,
			auditThreshold: opts.AuditThreshold,
		})
		res.Items = items
		res.Warnings = append(res.Warnings, warnings...)
		if applyErr != nil {
			switch {
			case errors.Is(applyErr, audit.ErrBlocked):
				res.Status = "security_blocked"
			case errors.Is(applyErr, ErrMCPChangeUnconfirmed):
				res.Status = "needs_confirm"
			default:
				res.Status = "failed"
			}
			res.Error = applyErr.Error()
			results = append(results, res)
			continue
		}

		changed := false
		skippedMod := false
		for _, it := range items {
			switch it.Action {
			case "install", "update", "remove":
				changed = true
			case "modified", "conflict":
				skippedMod = true
			}
		}

		if !opts.DryRun {
			st.Bundles[name] = nextState
			if opts.SourceRef != "" && opts.SourceRef != b.SourceRef {
				if idx, _ := FindBundle(updatedBundles, name); idx >= 0 {
					updatedBundles[idx].SourceRef = opts.SourceRef
					bundlesChanged = true
				}
			}
		}

		switch {
		case changed:
			res.Status = "updated"
		case skippedMod:
			res.Status = "skipped"
		default:
			res.Status = "up_to_date"
		}
		results = append(results, res)
	}

	if !opts.DryRun {
		if bundlesChanged {
			if err := s.saveBundles(updatedBundles); err != nil {
				return results, err
			}
		}
		if err := s.saveState(st); err != nil {
			return results, err
		}
	}
	return results, nil
}

// Remove deletes an unpacked bundle's owned skills, owned MCP servers, config entry, and state.
func (s *Service) Remove(name string, dryRun, force bool) (*RemoveResult, error) {
	if !dryRun {
		unlock, err := s.lock()
		if err != nil {
			return nil, err
		}
		defer unlock()
	}
	doc, err := s.loadConfig()
	if err != nil {
		return nil, err
	}
	idx, _ := FindBundle(doc.bundles, name)
	if idx < 0 {
		return nil, fmt.Errorf("unpacked plugin bundle %q not found", name)
	}
	st, err := s.loadState()
	if err != nil {
		return nil, err
	}
	bs := st.Bundles[name]

	store, err := install.LoadMetadataWithMigration(s.SkillsSource, "")
	if err != nil {
		store = install.NewMetadataStore()
	}
	mcpSrc, _ := mcp.LoadSource(s.ConfigPath)
	if mcpSrc == nil {
		mcpSrc = &mcp.Source{Servers: map[string]mcp.Server{}}
	}

	paths := sortedMapKeys(ownedSkillPaths(store, name))
	res := &RemoveResult{Name: name, DryRun: dryRun, Items: []ItemAction{}}
	var mutations []mcp.Mutation
	var removed []string

	for _, rel := range paths {
		action := s.skillRemoval(store, rel, force)
		res.Items = append(res.Items, action)
		if action.Action == "modified" {
			res.Warnings = append(res.Warnings, fmt.Sprintf("skill %q has local edits. Removing the plugin keeps it as your own. You can then run skillshare uninstall %s", rel, rel))
			if !dryRun {
				s.releaseEditedSkill(store.GetByPath(rel))
			}
			continue
		}
		removed = append(removed, rel)
	}

	for _, srvName := range sortedMapKeys(bs.MCPs) {
		existing, exists := mcpSrc.Servers[srvName]
		if !exists {
			continue
		}
		if prevHash := bs.MCPs[srvName]; prevHash != "" && hashMCPServer(existing) != prevHash && !force {
			res.Items = append(res.Items, ItemAction{
				Kind:   "mcp",
				Name:   srvName,
				Action: "modified",
				Reason: "edited locally; kept in mcp.servers (use --force to remove)",
			})
			res.Warnings = append(res.Warnings, fmt.Sprintf("MCP server %q has local edits and was kept (use --force to remove)", srvName))
			continue
		}
		res.Items = append(res.Items, ItemAction{Kind: "mcp", Name: srvName, Action: "remove"})
		mutations = append(mutations, mcp.Mutation{Name: srvName, Remove: true})
	}

	if dryRun {
		return res, nil
	}

	var trashErr error
	if len(removed) > 0 {
		root, err := sourcefs.Open(s.SkillsSource)
		if err != nil {
			return res, err
		}
		var warnings []string
		warnings, trashErr = s.trashSkills(root, store, removed, force)
		root.Close()
		res.Warnings = append(res.Warnings, warnings...)
	}
	res.Warnings, err = s.saveBundleSkills(store, nil, paths, trashErr, res.Warnings)
	if err != nil {
		return res, err
	}
	if len(mutations) > 0 {
		if _, err := s.mcpService().MutateBatch(mutations, "", false); err != nil {
			return res, fmt.Errorf("remove MCP servers: %w", err)
		}
	}
	updatedBundles := slices.Delete(slices.Clone(doc.bundles), idx, idx+1)
	if err := s.saveBundles(updatedBundles); err != nil {
		return res, err
	}
	delete(st.Bundles, name)
	if err := s.saveState(st); err != nil {
		return res, err
	}
	return res, nil
}

// canSkipFetch reports whether b may be reported up to date when the remote
// HEAD still matches the recorded commit, without fetching the source: a remote
// Git source with no pinned ref, no local drift, and the same selection as the
// last apply. detectLocalDrift only sees items from that apply, so a selection
// edit (by hand or from a teammate's project config) must take the full path to
// install or remove what it changed. State written before the selection was
// recorded takes the full path once.
func canSkipFetch(b Bundle, ref string, prev BundleState, drift []ItemAction, missing bool) bool {
	if missing || len(drift) > 0 || ref != "" || prev.Commit == "" || isLocalDir(b.Source) {
		return false
	}
	if prev.Selection == "" || prev.Selection != selectionFingerprint(b) {
		return false
	}
	// A selected item the last apply did not take, such as one whose name was
	// in use, is tried again once the user may have cleared the way.
	for _, name := range prev.KnownSkills {
		if b.Skills.Selects(name) && !slices.Contains(prev.Skills, skillDestRelPath(b.Into, name)) {
			return false
		}
	}
	for _, name := range prev.KnownMCPs {
		if _, owned := prev.MCPs[name]; b.MCP.Selects(name) && !owned {
			return false
		}
	}
	_, _, _, isTree := parseGitHubTreeURL(b.Source)
	return !isTree
}

func (s *Service) detectLocalDrift(b Bundle, prev BundleState, store *install.MetadataStore, mcpSrc *mcp.Source) (modified []ItemAction, missing bool) {
	for _, rel := range prev.Skills {
		destDir := filepath.Join(s.SkillsSource, filepath.FromSlash(rel))
		if _, err := os.Stat(destDir); err != nil {
			missing = true
			continue
		}
		entry := store.GetByPath(rel)
		if entry != nil && len(entry.FileHashes) > 0 {
			if cur, err := install.ComputeFileHashes(destDir); err != nil || !maps.Equal(cur, entry.FileHashes) {
				modified = append(modified, ItemAction{Kind: "skill", Name: rel, Action: "modified"})
			}
		}
	}
	for srvName, prevHash := range prev.MCPs {
		existing, exists := mcpSrc.Servers[srvName]
		if !exists {
			missing = true
			continue
		}
		if prevHash != "" && hashMCPServer(existing) != prevHash {
			modified = append(modified, ItemAction{Kind: "mcp", Name: srvName, Action: "modified"})
		}
	}
	return modified, missing
}

func findNewUpstreamItems(b Bundle, pi PluginInfo, prev BundleState) (newSkills []string, newMCPs []string) {
	if len(prev.KnownSkills) > 0 {
		known := make(map[string]bool, len(prev.KnownSkills))
		for _, k := range prev.KnownSkills {
			known[k] = true
		}
		for _, sk := range pi.Skills {
			if !known[sk.Name] && !b.Skills.Selects(sk.Name) {
				newSkills = append(newSkills, sk.Name)
			}
		}
	}
	if len(prev.KnownMCPs) > 0 {
		known := make(map[string]bool, len(prev.KnownMCPs))
		for _, k := range prev.KnownMCPs {
			known[k] = true
		}
		for _, m := range pi.MCPServers {
			if !known[m.Name] && !b.MCP.Selects(m.Name) {
				newMCPs = append(newMCPs, m.Name)
			}
		}
	}
	return newSkills, newMCPs
}

func filterBundles(bundles []Bundle, names []string) ([]Bundle, error) {
	if len(names) == 0 {
		return bundles, nil
	}
	out := make([]Bundle, 0, len(names))
	for _, n := range names {
		idx, b := FindBundle(bundles, n)
		if idx < 0 {
			return nil, fmt.Errorf("unpacked plugin bundle %q not found", n)
		}
		out = append(out, b)
	}
	return out, nil
}

func acquireCached(ctx context.Context, cache map[string]*acquiredSource, source, ref string) (*acquiredSource, error) {
	key := source + "\x00" + ref
	if acq, ok := cache[key]; ok {
		return acq, nil
	}
	acq, err := acquireSource(ctx, source, ref)
	if err != nil {
		return nil, err
	}
	cache[key] = acq
	return acq, nil
}

func isLocalDir(source string) bool {
	info, err := os.Stat(canonicalSource(source))
	return err == nil && info.IsDir()
}

// trashSkills moves skills out of the source into the trash through the
// domain uninstall flow, which prunes their records from store and keeps a
// copy beside each trash entry so a restore puts it back. Folders above a
// skill that its move left empty are removed. The caller saves store, which
// also holds the records of skills whose folders were already gone. force also
// moves a skill that holds a tracked repo with uncommitted changes.
func (s *Service) trashSkills(root *sourcefs.Root, store *install.MetadataStore, rels []string, force bool) (warnings []string, err error) {
	if len(rels) == 0 {
		return nil, nil
	}
	if s.TrashDir == "" {
		return nil, errors.New("no trash directory to move replaced skills into")
	}
	var items []uninstall.Item
	for _, rel := range rels {
		p := filepath.Join(s.SkillsSource, filepath.FromSlash(rel))
		// A folder already gone has nothing to move; only its record goes.
		if _, err := os.Lstat(p); errors.Is(err, fs.ErrNotExist) {
			store.Remove(rel)
			continue
		}
		items = append(items, uninstall.Item{Name: rel, Path: p, TrashName: rel})
	}
	if len(items) == 0 {
		return nil, nil
	}
	out := uninstall.Run(items, uninstall.Options{SourceDir: s.SkillsSource, TrashDir: s.TrashDir, Store: store, Force: force})
	var errs []error
	for _, r := range out.Results {
		if r.Err != nil {
			errs = append(errs, fmt.Errorf("move skill %q to trash: %w", r.Item.Name, r.Err))
			continue
		}
		// Remove refuses a folder that still has entries, which ends the climb.
		for dir := filepath.Dir(filepath.FromSlash(r.Item.Name)); dir != "."; dir = filepath.Dir(dir) {
			if root.Remove(dir) != nil {
				break
			}
		}
	}
	if out.SaveErr != nil {
		errs = append(errs, fmt.Errorf("save skill metadata: %w", out.SaveErr))
	}
	if out.CommandErr != nil {
		warnings = append(warnings, fmt.Sprintf("could not withdraw the approval of an unused install command: %v", out.CommandErr))
	}
	return warnings, errors.Join(errs...)
}

func describeMCPServer(s mcp.Server) string {
	if s.Command != "" {
		return strings.TrimSuffix(displayText(s.Command)+" "+displayArgs(s.Args), " ")
	}
	return displayText(s.URL)
}

// describeMCPDiff names the fields that differ between the existing server and
// the plugin's, without their values: the existing server may be the user's
// own, and its command, args, URL, or headers can carry a token that would
// otherwise reach the terminal, --json output, or logs.
func describeMCPDiff(old, cur mcp.Server) string {
	oldFields, curFields := mcpServerFields(old), mcpServerFields(cur)
	keys := map[string]bool{}
	for k := range oldFields {
		keys[k] = true
	}
	for k := range curFields {
		keys[k] = true
	}
	var changed []string
	for _, k := range slices.Sorted(maps.Keys(keys)) {
		if !bytes.Equal(oldFields[k], curFields[k]) {
			changed = append(changed, k)
		}
	}
	if len(changed) == 0 {
		return "configuration updated"
	}
	return "changed: " + strings.Join(changed, ", ")
}

// mcpServerFields returns a server's JSON-encoded fields keyed by their JSON names.
func mcpServerFields(s mcp.Server) map[string]json.RawMessage {
	data, _ := json.Marshal(s)
	fields := map[string]json.RawMessage{}
	_ = json.Unmarshal(data, &fields)
	return fields
}

func (s *Service) releaseEditedSkill(entry *install.MetadataEntry) {
	if s.ProjectRoot != "" {
		// Keep the skill boundary, but no source that a later install could redeclare.
		*entry = install.MetadataEntry{Group: entry.Group, Into: entry.Into}
		return
	}
	entry.Release()
}

func (s *Service) saveBundleSkills(store *install.MetadataStore, owned map[string]bool, removed []string, writeErr error, warnings []string) ([]string, error) {
	if err := store.Save(s.SkillsSource); err != nil {
		return warnings, errors.Join(writeErr, fmt.Errorf("save skill metadata: %w", err))
	}
	var released []string
	for _, rel := range removed {
		// Failed moves keep their record and their ignore rule.
		if e := store.GetExact(rel); e == nil || e.Bundle == "" {
			released = append(released, rel)
		}
	}
	if err := config.ReconcileProjectBundleIgnores(s.ProjectRoot, s.SkillsSource, sortedMapKeys(owned), released); err != nil {
		warnings = append(warnings, err.Error())
	}
	return warnings, writeErr
}
