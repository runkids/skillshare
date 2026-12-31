package plugin

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
)

// herdrPlaceable reports whether a request adds one mod to Herdr app only, the
// only add that can also put the mod's panel into Herdr's layout.
func herdrPlaceable(r Request) bool {
	return r.Action == "add" && r.Entry == "" && len(r.Plugins) == 0 && !isNpmSource(r.Source) && slices.Equal(r.Targets, []string{"herdr-app"})
}

func hash(data []byte) string { sum := sha256.Sum256(data); return hex.EncodeToString(sum[:]) }

func (s *Service) managedRoot() string {
	p, _ := filepath.Abs(s.ConfigPath)
	return filepath.Join(s.StateDir, "plugins", hash([]byte(p))[:16])
}

// discover shares a reviewed source within one preview (including recursive adds)
// or the existing update batch, without caching it across standalone previews.
func (s *Service) discover(ctx context.Context, source, ref, entry string) (*Discovery, error) {
	return s.reads.sources.get(source+"\x00"+ref+"\x00"+entry, func() (*Discovery, error) {
		return DiscoverOptions(ctx, source, ref, entry)
	})
}

// Addable returns the candidates every requested target can install in this scope, or any target
// when none is requested.
func (s *Service) Addable(candidates []Candidate, targets []string) []Candidate {
	var out []Candidate
	for _, c := range candidates {
		if c.Problem != "" || len(c.Targets) == 0 {
			continue
		}
		if !slices.ContainsFunc(targets, func(target string) bool {
			return s.addRefusal(target) != "" || !slices.Contains(c.Targets, s.agentOf(target))
		}) {
			out = append(out, c)
		}
	}
	return out
}

// addRefusal says why Skillshare cannot add any plugin to target in this scope, or "" when it can.
func (s *Service) addRefusal(target string) string {
	refusal := "Skillshare cannot add plugins to " + target
	for _, d := range s.TargetDefinitions() {
		if d.Target != target || !slices.Contains(d.Operations, "add") {
			continue
		}
		if s.ProjectRoot != "" && !d.Project {
			return refusal + " in project mode"
		}
		return ""
	}
	return refusal
}

// NoneAddable says why no plugin in the source fits every requested target.
func (s *Service) NoneAddable(targets []string) string {
	for _, target := range targets {
		if refusal := s.addRefusal(target); refusal != "" {
			return refusal
		}
	}
	if len(targets) > 1 {
		return "no plugin in this source supports all of " + strings.Join(targets, ", ")
	}
	return "no plugin in this source supports " + strings.Join(targets, ", ")
}

// pluginSelectionError reports an unrecognized --plugin value or a missing
// --plugin selector on a multi-plugin source, naming the candidates that the
// requested targets can add from this source.
func (s *Service) pluginSelectionError(selector string, candidates []Candidate, targets []string) error {
	message := "choose a plugin from this source using --plugin"
	if selector != "" {
		message = fmt.Sprintf("plugin %q not found in source", selector)
	}
	addable := s.Addable(candidates, targets)
	if len(addable) == 0 && len(s.Addable(candidates, nil)) > 0 {
		if selector == "" {
			return errors.New(s.NoneAddable(targets))
		}
		return fmt.Errorf("%s; %s", message, s.NoneAddable(targets))
	}
	var names []string
	for _, c := range addable {
		names = append(names, c.Name)
	}
	if len(names) > 0 {
		message += fmt.Sprintf(" (available: %s)", strings.Join(names, ", "))
	}
	return errors.New(message)
}

// updateCandidate preserves the selected update's missing/unsupported distinction.
func updateCandidate(d *Discovery, name, agent string) (*Candidate, error) {
	for _, candidate := range d.Candidates {
		if candidate.Name != name {
			continue
		}
		if candidate.Problem != "" || !slices.Contains(candidate.Targets, agent) {
			if problem := candidate.TargetInfo[agent].Problem; problem != "" {
				return &candidate, fmt.Errorf("Updated source no longer provides a compatible native plugin: %s", problem)
			}
			return &candidate, fmt.Errorf("Updated source no longer provides a compatible native plugin")
		}
		if folder := candidate.TargetInfo[agent].GitSubdir; folder != nil {
			return &candidate, folder.changedSource(name)
		}
		return &candidate, nil
	}
	return nil, fmt.Errorf("plugin %s no longer exists in source", name)
}

// ValidateTargets refuses unknown and repeated targets. It judges nothing a picker fills in later.
func (s *Service) ValidateTargets(r Request) error {
	seen := map[string]bool{}
	targets := s.targets()
	for _, t := range r.Targets {
		if !slices.Contains(targets, t) && r.Action != "remove" {
			if a := s.Accounts[t]; a.Agent == "muse" && !a.plugins() && s.ProjectRoot == "" {
				return fmt.Errorf("the Muse account %q has no data_dir, so it gets no plugins; set data_dir to the folder its Muse reads as $XDG_DATA_HOME/muse", t)
			}
			if a := s.Accounts[t]; a.Agent == "omp" && !a.plugins() && s.ProjectRoot == "" {
				return fmt.Errorf("the OMP account %q gets no plugins, because its config_dir is not a named profile's agent folder; use ~/.omp/profiles/<name>/agent", t)
			}
			return fmt.Errorf("unsupported plugin target %q", t)
		}
		if seen[t] {
			return fmt.Errorf("duplicate plugin target %q", t)
		}
		seen[t] = true
	}
	return nil
}

func (s *Service) validate(r Request) error {
	switch r.Action {
	case "add", "import", "unimport", "manage", "sync", "remove", "update", "check", "enable", "disable":
	default:
		return fmt.Errorf("unknown plugin action %q", r.Action)
	}
	if r.Name != "" && !namePattern.MatchString(r.Name) {
		return fmt.Errorf("invalid package name")
	}
	if len(r.Names) != 0 {
		if r.Name != "" || r.All || r.Action != "remove" && r.Action != "enable" && r.Action != "disable" {
			return fmt.Errorf("several package names are only supported for remove, enable or disable")
		}
		seen := make(map[string]bool, len(r.Names))
		for _, name := range r.Names {
			if !namePattern.MatchString(name) || seen[name] {
				return fmt.Errorf("invalid or duplicate package name %q", name)
			}
			seen[name] = true
		}
	}
	if r.Source != "" && r.Action != "add" {
		return fmt.Errorf("source is only valid for add")
	}
	if r.SourceRef != "" && r.Action != "add" && r.Action != "update" {
		return fmt.Errorf("source ref is only valid for add or update")
	}
	if r.Entry != "" && r.Action != "add" {
		return fmt.Errorf("entry is only valid for add")
	}
	if r.From != "" && r.Action != "import" {
		return fmt.Errorf("from is only valid for import")
	}
	if r.Plugin != "" && r.Action != "add" && r.Action != "import" {
		return fmt.Errorf("plugin selector is only valid for add or import")
	}
	if r.Share && r.Action != "import" {
		return fmt.Errorf("share is only valid for import")
	}
	if r.MachineLocal && r.Action != "enable" && r.Action != "disable" {
		return fmt.Errorf("machine-local is only valid for enable or disable")
	}
	if r.AcceptNative && r.Action != "sync" && r.Action != "update" {
		return fmt.Errorf("accept-native is only valid for sync or update")
	}
	if err := s.ValidateTargets(r); err != nil {
		return err
	}
	if len(r.Plugins) != 0 {
		if r.Action != "add" || r.Plugin != "" || r.Name != "" || r.Entry != "" || r.HerdrPanel || isNpmSource(r.Source) || !slices.Equal(r.Targets, []string{"herdr-app"}) {
			return fmt.Errorf("batch selection only supports adding Herdr mods by their source names")
		}
		names := make(map[string]bool, len(r.Plugins))
		for _, name := range r.Plugins {
			key := strings.ToLower(name)
			if !namePattern.MatchString(name) || names[key] {
				return fmt.Errorf("invalid or duplicate Herdr mod name %q", name)
			}
			names[key] = true
		}
	}
	if r.Action == "add" && r.Source == "" {
		return fmt.Errorf("add requires a source")
	}
	if r.HerdrPanel && !herdrPlaceable(r) {
		return fmt.Errorf("Herdr layout placement requires adding one mod to Herdr app")
	}
	if r.Action == "add" && isNpmSource(r.Source) {
		if !validNpmSource(r.Source) {
			return fmt.Errorf("invalid npm source; use npm:<package> or npm:<package>@<version>")
		}
		// OMP installs a plugin from the package's tarball, so a selector chooses among several.
		omp := slices.ContainsFunc(r.Targets, func(t string) bool { return s.agentOf(t) == "omp" })
		if r.SourceRef != "" || r.Entry != "" || r.Plugin != "" && !omp {
			return fmt.Errorf("an npm source takes no source ref, entry or plugin selector")
		}
		if len(r.Targets) == 0 {
			return fmt.Errorf("npm packages are installed by Pi or Oh My Pi; choose one of their targets")
		}
		if omp {
			if err := ompNpmSpecError(r.Source); err != nil {
				return err
			}
		}
	}
	if r.Action == "import" && s.agentOf(r.From) == "omp" && !validID(r.Plugin) && ompPackageName.MatchString(r.Plugin) {
		return agentError{key: "plugins.error.ompPackageImport", message: "This OMP plugin was installed by bun from npm, Git or a local link, which runs its install scripts; Skillshare manages OMP marketplace plugins only. Keep managing it in omp."}
	}
	if r.Action == "import" && (!slices.Contains(s.targets(), r.From) || !validTargetID(s.agentOf(r.From), r.Plugin)) {
		return fmt.Errorf("import requires --from <target> and a native plugin identifier")
	}
	if r.All {
		if r.Action != "update" {
			return fmt.Errorf("--all is only supported for update")
		}
		if r.Name != "" {
			return fmt.Errorf("--all cannot be combined with a package name")
		}
		if r.SourceRef != "" {
			return fmt.Errorf("--source-ref cannot be combined with --all")
		}
	}
	if r.Action == "update" && r.Name == "" && !r.All {
		return fmt.Errorf("update requires a package name or --all")
	}
	if (r.Action == "unimport" || r.Action == "manage" || r.Action == "remove" || r.Action == "enable" || r.Action == "disable") && r.Name == "" && len(r.Names) == 0 {
		return fmt.Errorf("%s requires a package name", r.Action)
	}
	if r.Action == "unimport" && len(r.Targets) == 0 {
		return agentError{key: "plugins.error.unimportTargetRequired", message: "unimport requires --target to select a local import receipt"}
	}
	if r.Action == "manage" && len(r.Targets) == 0 {
		return agentError{key: "plugins.error.manageTargetRequired", message: "manage requires a target to select a local import"}
	}
	return nil
}

func (s *Service) Preview(ctx context.Context, r Request) (*Plan, error) {
	if r.Action == "check" && r.Name == "" {
		return s.checkAll(ctx, r)
	}
	return s.preview(ctx, r, nil)
}

// cleanup is confined to the source replacement being resolved. Ordinary
// previews cannot borrow a removal from another package or operation.
func (s *Service) preview(ctx context.Context, r Request, cleanup *ompRemoval) (*Plan, error) {
	r.Targets = slices.Clone(r.Targets)
	for i, target := range r.Targets {
		r.Targets[i] = NormalizeTarget(target)
	}
	r.From = NormalizeTarget(r.From)
	if err := s.validate(r); err != nil {
		return nil, err
	}
	// Recursive source previews share this operation's discoveries, not receiver lifetime.
	if s.reads == nil {
		preview := *s
		preview.reads = &reads{}
		s = &preview
	}
	d, err := s.loadFor(r)
	if err != nil {
		return nil, err
	}
	p := &Plan{Changes: []Change{}}
	hosts := map[string]Host{}
	host := func(target string) Host {
		if h, ok := hosts[target]; ok {
			return h
		}
		// The plugins of a check share one read, so it covers every package. Any other request
		// looks up only the packages it names.
		var names []string
		if s.reads.hosts == nil {
			names = slices.Clone(r.Names)
			if r.Name != "" {
				names = append(names, r.Name)
			}
		}
		ids := d.boundIDs(target, names...)
		if r.Action == "import" && r.From == target {
			ids = append(ids, r.Plugin)
		}
		h := s.sharedHost(ctx, target, ids)
		hosts[target] = h
		return h
	}
	// A check of one plugin proves only its own leftover installs, so an Agent another plugin
	// left something on cannot hold it up.
	var own []string
	if r.Action == "check" && r.Name != "" {
		own = append(own, r.Name)
	}
	s.adoptLegacy(d, host, own...)
	// A source replacement previews its install as if the binding it replaces were already
	// cleaned up. adoptLegacy recomposes the packages, so the mark is set after it.
	if r.replacing != "" {
		if b, ok := d.packages[r.Name].Bindings[r.replacing]; ok {
			b.Cleanup = true
			d.packages[r.Name].Bindings[r.replacing] = b
		}
	}
	// ownMarket reports whether the marketplace Skillshare registered for b is still in place.
	ownMarket := func(target string, b Binding) bool {
		market := marketOf(b.ID)
		return marketplaceAgent(s.agentOf(target)) && b.Source != "" && slices.Contains(host(target).ManagedMarketplaces, market)
	}
	// mayOwnMarket also covers an Agent whose marketplace list could not be read, so a removal
	// stays pending instead of dropping the binding before its cleanup.
	mayOwnMarket := func(target string, b Binding) bool {
		return ownMarket(target, b) || marketplaceAgent(s.agentOf(target)) && b.Source != "" && host(target).Marketplaces == nil
	}
	appendPrepared := func(c Change) {
		if c.Action == "blocked" {
			p.Blocked = true
		}
		if c.MessageKey == SkipCLIMissingKey && !slices.Contains(p.SkippedTargets, c.Target) {
			p.SkippedTargets = append(p.SkippedTargets, c.Target)
		}
		p.Changes = append(p.Changes, c)
	}
	appendChange := func(c Change) {
		if c.Action == "noop" && c.Binding.ImportRetained {
			c.Guidance = true
			c.Message = fmt.Sprintf("Shared recipe changed; keeping this local import. To switch to source, run plugin unimport %s --target %s, then plugin sync.", c.Name, c.Target)
			c.MessageKey = "plugins.note.importRecipeChanged"
			c.MessageArgs = map[string]string{"name": c.Name, "target": c.Target}
		}
		appendPrepared(s.prepareChange(ctx, r, d, host, c, cleanup))
	}
	find := func(target, id string) (Installed, bool) {
		for _, i := range host(target).Installed {
			if i.ID == id {
				return i, true
			}
		}
		return Installed{}, false
	}
	// Pi downloads an npm package itself; OMP installs the copy Skillshare downloads and lists,
	// through the generic source path below.
	addTargets := r.Targets
	npmAdd := r.Action == "add" && isNpmSource(r.Source)
	if npmAdd {
		var piTargets []string
		addTargets = nil
		for _, target := range r.Targets {
			if s.agentOf(target) == "omp" {
				addTargets = append(addTargets, target)
			} else {
				piTargets = append(piTargets, target)
			}
		}
		name := r.Name
		if name == "" {
			if name = logicalName(r.Source); name == "" {
				return nil, fmt.Errorf("use --name to choose a package name for this npm source")
			}
		}
		others := []string{}
		for other := range d.packages {
			if other != name {
				others = append(others, other)
			}
		}
		slices.Sort(others)
		for _, target := range slices.Compact(slices.Sorted(slices.Values(piTargets))) {
			owner := ""
			for _, other := range others {
				if b, ok := d.packages[other].Bindings[target]; ok && sameNpmPackage(b.ID, r.Source) {
					owner = other
					break
				}
			}
			old, bound := d.packages[name].Bindings[target]
			c := s.npmChange(name, target, r.Source, owner, old, bound && old.ID != "" && !old.Cleanup, host(target).Installed)
			if old.ContextChanged {
				appendChange(c)
				continue
			}
			// An adopted entry with resource filters keeps them, as an import does. Installing
			// another version over one keeps them too, so its new entry is recorded after the install.
			filtered := func(id string) bool {
				return slices.ContainsFunc(host(target).Installed, func(i Installed) bool { return i.Filtered && (i.ID == id || sameNpmPackage(i.ID, id)) })
			}

			if c.Action == "import" && filtered(c.ID) {
				if err := s.preparePiRegistration(ctx, &c); err != nil {
					c.Action, c.Message = "blocked", err.Error()
				}
			}
			c.piRecordAfter = c.Action == "install" && filtered(c.ID)
			appendChange(c)
		}
	}
	if r.Action == "add" && (!npmAdd || len(addTargets) != 0) {
		discovered, err := s.discover(ctx, r.Source, r.SourceRef, r.Entry)
		if key, _ := ErrorKey(err); npmAdd && key == "plugins.error.noPluginSource" {
			discovered, err = &Discovery{}, nil
		}
		if err != nil {
			return nil, err
		}
		selectors := r.Plugins
		if len(selectors) == 0 {
			selectors = []string{r.Plugin}
		}
		if npmAdd && len(discovered.Candidates) == 0 {
			// Nothing in the package for OMP; Pi's rows above still stand.
			for _, target := range addTargets {
				appendChange(ompNpmNoPlugin(Change{Name: npmPackageName(r), Target: target}))
			}
			selectors = nil
		}
		if err := discovered.selectionWithinLimits(selectors); err != nil {
			return nil, err
		}
		for _, selector := range selectors {
			idx := slices.IndexFunc(discovered.Candidates, func(c Candidate) bool {
				return c.Name == selector || (selector == "" && len(discovered.Candidates) == 1)
			})
			if idx < 0 {
				if len(r.Plugins) != 0 {
					return nil, fmt.Errorf("Herdr mod %q was not found in the source; find plugins again", selector)
				}
				return nil, s.pluginSelectionError(selector, discovered.Candidates, addTargets)
			}
			c := discovered.Candidates[idx]
			if len(r.Plugins) != 0 && c.TargetInfo["herdr-app"].Entry != "" {
				return nil, fmt.Errorf("%q is a Herdr launcher, not a mod", c.Name)
			}
			name := r.Name
			if npmAdd {
				// Pi and OMP share the package an npm source names.
				name = npmPackageName(r)
			}
			if name == "" {
				name = c.Name
			}
			folder := c.TargetInfo["claude"].GitSubdir
			catalog := discovered
			// Keep the catalog when other Agents have their own distributions.
			if folder != nil && c.Problem == "" && len(addTargets) == 0 && len(c.Targets) == 1 {
				catalog, c, err = s.subdirPackage(ctx, *folder, c.Name)
				if err != nil {
					return nil, err
				}
			}
			pack, exists := d.packages[name]
			// The recorded source is where Agents are bound from later. It does not stop one Agent
			// from using another distribution under the same name.
			otherSource := pack.Source != "" && (pack.Source != catalog.Source || pack.Plugin != c.Name || pack.SourceRef != catalog.SourceRef)
			if len(addTargets) == 0 {
				// Only record the package; Agents are bound later from the same source.
				change := Change{Name: name, Action: "record", Components: c.Components, Message: "Add to Skillshare only; choose Agents later.", Binding: Binding{Source: catalog.Source, SourceRef: catalog.SourceRef, Plugin: c.Name, Entry: r.Entry, Version: c.Version}}
				if slices.Contains(c.Targets, "codex") {
					change.Logo = c.TargetInfo["codex"].Logo
				}
				if c.Problem != "" || len(c.Targets) == 0 {
					change.Action = "blocked"
					change.Message = c.Problem
					if change.Message == "" {
						change.Message = "No Agent can use this plugin."
					}
				} else if otherSource {
					change.Action = "blocked"
					change.Message = "Package already uses a different source; choose another name or remove it first."
				} else if exists {
					change.Action = "noop"
				}
				p.Blocked = change.Action == "blocked"
				p.Changes = append(p.Changes, change)
			}
			for _, target := range slices.Compact(slices.Sorted(slices.Values(addTargets))) {
				agent := s.agentOf(target)
				discovered, c := catalog, c
				fromFolder := agent == "claude" && folder != nil && c.Problem == ""
				if fromFolder {
					if r.reconciling {
						return nil, folder.changedSource(c.Name)
					}
					discovered, c, err = s.subdirPackage(ctx, *folder, c.Name)
					if err != nil {
						return nil, err
					}
				}
				// Name the plugin so native marketplace lists show what Skillshare added. OMP
				// named profiles have separate stores, so their marketplace and snapshot stay
				// their own; the default profile keeps its existing name.
				digestInput := s.ConfigPath + "\x00" + discovered.Source + "\x00" + c.Name + "\x00" + target
				if agent == "omp" {
					if roots, key, _, _ := s.ompRoots(target); key == "" && roots.profile != "" {
						digestInput += "\x00" + roots.profile + "\x00" + roots.cacheRoot
					}
				}
				digest := hash([]byte(digestInput))[:16]
				market := "skillshare-" + marketUnsafe.ReplaceAllString(c.Name, "-") + "-" + digest
				b := Binding{ID: c.Name + "@" + market, Source: discovered.Source, SourceRef: discovered.SourceRef, Commit: discovered.Commit, Plugin: c.Name, Digest: discovered.digestFor(c.Name), Version: c.TargetInfo[agent].Version, Components: c.TargetInfo[agent].Components}
				switch agent {
				case "cursor", "antigravity", "antigravity-cli", "copilot", "grok", "muse", "kimi", "hermes", "devin":
					b.ID = c.Name
				case "herdr-app":
					b.ID, b.Entry = c.Name, c.TargetInfo[agent].Entry
				case "omp":
					// omp caps marketplace names at 64 characters, so the plugin name is left out.
					b.ID = c.Name + "@skillshare-" + digest
				case "pi":
					b.ID = filepath.Join(s.snapshotPath(b, target), "content", filepath.FromSlash(c.pathFor(agent)))
				case "opencode":
					b.Entry = c.Entry
					path := filepath.Join(s.snapshotPath(b, target), "content", filepath.FromSlash(c.pathFor(agent)))
					if !openCode2(host(target).Version) {
						path = filepath.Join(path, c.Entry)
					}
					b.ID = fileURL(path)
				}
				recipe := declareBinding(b)
				change := Change{Name: name, Target: target, ID: b.ID, Binding: b, Action: "install", Components: b.Components, recipe: &recipe, sourceVersion: &c.Version}
				if c.Problem != "" || !slices.Contains(c.Targets, agent) {
					change.Action = "blocked"
					change.Message = c.Problem
					if info, ok := c.TargetInfo[agent]; ok && info.Problem != "" {
						change.Message = info.Problem
					}
					if change.Message == "" {
						change.Message = "No native manifest for this target; plugin components will not be silently converted or omitted."
					}
					// Only a package with nothing for OMP at all; any other refusal keeps its reason.
					if _, found := c.TargetInfo[agent]; npmAdd && agent == "omp" && !found {
						change = ompNpmNoPlugin(change)
					}
				}
				if agent == "opencode" {
					problem := c.TargetInfo[agent].openCodeV1Error
					if openCode2(host(target).Version) {
						problem = c.TargetInfo[agent].openCodeV2Error
					}
					if problem != "" {
						change.Action, change.Message = "blocked", problem
					}
				}
				if old, ok := d.packages[name].Bindings[target]; ok && old.ID != "" && !old.Cleanup {
					if old.Source == b.Source && old.Plugin == b.Plugin && old.SourceRef == b.SourceRef || d.intent[name].Bindings[target].Source == b.Source && d.intent[name].Bindings[target].Plugin == b.Plugin && d.intent[name].Bindings[target].SourceRef == b.SourceRef {
						change.Binding = old
						change.ID = old.ID
						if _, ok := find(target, old.ID); ok && change.Action != "blocked" {
							change.Action = "noop"
						}
					} else {
						change.Action = "blocked"
						change.Message = "Package already has a different binding for this target; choose another name or remove it first."
						if fromFolder && old.ID != b.ID {
							change = claudeIDChange(change, old.ID)
						}
					}
				}
				if len(r.Plugins) != 0 && otherSource {
					change.Action = "blocked"
					change.Message = "Package already uses a different source; add this mod individually with a different name."
				}
				if change.Action == "install" {
					change = existingNativeSourceChange(change, host(target).Installed, agent, c.TargetInfo[agent].Marketplace, d.intent[name].Bindings[target].Source, d.packages[name].Bindings[target])
				}
				if _, ok := find(target, change.ID); ok && change.Action == "install" && !(d.packages[name].Bindings[target].Cleanup && d.packages[name].Bindings[target].ID == change.ID) {
					change.Action = "blocked"
					change.Message = "A native installation already uses this identity; import it explicitly instead of replacing it."
					change.MessageKey = "plugins.note.identityInUse"
					if agent == "herdr-app" {
						change.Message = "A Herdr mod or launcher named " + change.ID + " already exists and is not managed by Skillshare; move it aside before adding"
						change.MessageKey, change.MessageArgs = "plugins.note.herdrIdentityInUse", map[string]string{"id": change.ID}
					}
				}
				if fromFolder {
					if len(catalog.Candidates[idx].Targets) > 1 {
						change.catalog = &declaration{Source: catalog.Source, SourceRef: catalog.SourceRef, Plugin: c.Name, Entry: r.Entry}
					}
					if change.Message == "" {
						change.Message = folder.String()
					}
				}
				appendChange(change)
			}
			auto := r.HerdrAuto && !r.HerdrPanel && herdrPlaceable(r)
			if (r.HerdrPanel || auto) && !p.Blocked {
				switch dock := c.TargetInfo["herdr-app"].HerdrDock; {
				case supportsHerdrPanel(r.Source, c.Name):
					p.HerdrPanel, err = s.previewHerdrPanel(ctx, d)
				case dock != nil:
					p.HerdrPanel, err = s.previewHerdrPlacement(ctx, d, c.Name, *dock)
				case r.HerdrPanel:
					err = fmt.Errorf("mod %q does not declare a supported Herdr dock", c.Name)
				}
				if err != nil && auto {
					// Placing is a convenience here: the files still go in.
					p.HerdrPanel = nil
					switch key, args := ErrorKey(err); {
					case key == errHerdrLayoutOpen.key || key == errHerdrDockOpen.key:
						p.HerdrNote, p.HerdrNoteKey = "Herdr is not open on this computer, so the panel was not added. Open Herdr and add the mod again to show it.", "plugins.note.herdrNotOpen"
					case key != "":
						// Skillshare's own reason is translated as itself.
						p.HerdrNote, p.HerdrNoteKey, p.HerdrNoteArgs = "Herdr layout unchanged: "+err.Error(), key, args
					default:
						p.HerdrNote, p.HerdrNoteKey, p.HerdrNoteArgs = "Herdr layout unchanged: "+err.Error(), "plugins.note.herdrLayoutUnchanged", map[string]string{"reason": err.Error()}
					}
					err = nil
				}
				if err != nil {
					return nil, err
				}
			}
		}
	} else if r.Action == "import" {
		installed, ok := find(r.From, r.Plugin)
		if !ok {
			return nil, fmt.Errorf("plugin is not installed in this scope, or native inventory is unavailable")
		}
		name := r.Name
		if name == "" {
			name = installed.Name
			if name == "" {
				name, _, _ = strings.Cut(installed.ID, "@")
			}
			if !namePattern.MatchString(name) {
				return nil, fmt.Errorf("use --name to choose a logical package name for this native identifier")
			}
		}
		if agent := s.agentOf(r.From); agent == "cursor" || agent == "antigravity" || agent == "herdr-app" {
			return nil, fmt.Errorf("Local directory plugins can be added from source; importing existing or marketplace installations is not supported")
		}
		if installed.Filtered && s.agentOf(r.From) != "pi" {
			return nil, fmt.Errorf("this native entry has resource filters or options; manage it in the native client to preserve those settings")
		}
		b := Binding{ID: installed.ID, Version: installed.Version, Imported: true}
		share := ""
		if r.Share {
			if !nativeShareAgent(s.agentOf(r.From)) {
				return nil, fmt.Errorf("--share is only supported for Claude and Codex plugins")
			}
			market := marketOf(installed.ID)
			var err error
			if share, err = s.sharedMarketplace(ctx, r.From, market); err != nil {
				return nil, err
			}
			b.Native = installed.ID
		}
		if old, ok := d.packages[name].Bindings[r.From]; ok {
			if old.ID != "" && old.ID != b.ID {
				return nil, fmt.Errorf("package already manages a different plugin")
			}
			// An import follows what is installed; a source binding keeps the version Skillshare reviewed.
			if old.Source == "" {
				old.Version = installed.Version
			}
			decl, declared := d.intent[name].Bindings[r.From]
			// Sharing replaces the declared recipe, so the install need not match it.
			if declared && !decl.Imported && old.ID == "" && !r.Share {
				matches, err := s.importMatchesRecipe(ctx, r.From, installed, decl)
				if err != nil {
					return nil, err
				}
				if !matches {
					return nil, agentError{key: "plugins.error.importRecipeMismatch", message: "Native plugin does not match the declaration's recipe"}
				}
			}

			if old.ID != "" && declared && !decl.Imported && !r.Share {
				b = old
			}
		}
		change := Change{Name: name, Target: r.From, ID: b.ID, Binding: b, Action: "import", Message: "Record the existing native installation locally; shared recipes, content and enabled state stay unchanged.", MessageKey: "plugins.note.localImportRecorded"}
		if r.Share {
			change.nativeShare, change.nativeMarket = installed.ID, share
			change.Message, change.MessageKey = "Record the existing native installation, and share its ID so other machines install it from the same marketplace.", "plugins.note.nativeShared"
		}
		if installed.Filtered && !d.packages[name].Bindings[r.From].ContextChanged {
			if err := s.preparePiRegistration(ctx, &change); err != nil {
				return nil, err
			}
		}

		appendChange(change)
	} else if r.Action != "add" {
		// The packages the request names; none named means every package.
		picked := r.Names
		if r.Name != "" {
			picked = []string{r.Name}
		}
		for _, name := range picked {
			if _, ok := d.packages[name]; !ok {
				return nil, fmt.Errorf("plugin package %q not found", name)
			}
		}
		if r.Action == "remove" {
			for _, target := range r.Targets {
				if s.supportsTarget(target) {
					continue
				}
				if !slices.ContainsFunc(picked, func(name string) bool { _, ok := d.intent[name].Bindings[target]; return ok }) {
					return nil, fmt.Errorf("unsupported plugin target %q", target)
				}
			}
		}
		names := make([]string, 0, len(d.packages))
		for name := range d.packages {
			names = append(names, name)
		}
		slices.Sort(names)
		for _, name := range names {
			if len(picked) > 0 && !slices.Contains(picked, name) {
				continue
			}
			if r.Action == "manage" {
				changes, err := s.manageChanges(ctx, r, d, host, name)
				if err != nil {
					return nil, err
				}
				for _, c := range changes {
					appendPrepared(c)
				}
				continue
			}
			if r.Action == "unimport" {
				for _, target := range r.Targets {
					if _, ok := d.packages[name].Bindings[target]; !ok {
						return nil, agentError{key: "plugins.error.unimportTargetMissing", message: fmt.Sprintf("%s has no binding for target %s", name, target), args: map[string]string{"name": name, "target": target}}
					}
				}
			}
			// enable and disable toggle a binding the package has; they never add one (#1170).
			if r.Action == "enable" || r.Action == "disable" {
				for _, target := range r.Targets {
					if _, ok := d.packages[name].Bindings[target]; ok {
						continue
					}
					if r.Action == "disable" {
						return nil, agentError{key: "plugins.error.disableTargetMissing", message: fmt.Sprintf("%s has no %s binding; there is nothing to disable", name, target), args: map[string]string{"name": name, "target": target}}
					}
					command := s.addBindingCommand(d.intent[name], name, target)
					return nil, agentError{key: "plugins.error.enableTargetMissing", message: fmt.Sprintf("%s has no %s binding; add it with %s", name, target, command), args: map[string]string{"name": name, "target": target, "command": command}}
				}
			}
			for _, target := range slices.Sorted(maps.Keys(d.packages[name].Bindings)) {
				b, ok := d.packages[name].Bindings[target]
				if !ok || (len(r.Targets) > 0 && !slices.Contains(r.Targets, target)) {
					continue
				}
				// A deleted account has no native store we can safely address.
				if r.Action == "remove" && !s.supportsTarget(target) {
					p.Changes = append(p.Changes, Change{Name: name, Target: target, Action: "forget", Message: "Remove the binding only; the account is no longer configured."})
					continue
				}
				agent := s.agentOf(target)
				if agent == "herdr-app" && (r.Action != "remove" && r.Action != "uninstall") && host(target).Status == HostMissing {
					p.Changes = append(p.Changes, Change{Name: name, Target: target, ID: b.ID, Binding: b, Action: "skip", Message: "Herdr app home is absent; skipped.", MessageKey: "plugins.note.herdrHomeSkipped"})
					continue
				}
				decl, declared := d.intent[name].Bindings[target]
				// Plan with this machine's selection; only intent writes keep the shared one.
				decl.Sync = b.Sync

				if r.Action == "update" && r.SourceRef != "" {
					if decl.Source == "" || decl.Imported || isNpmSource(decl.Source) {
						return nil, fmt.Errorf("source ref requires a reviewed Git source for %s/%s", name, target)
					}
					decl.SourceRef = r.SourceRef
					disc, err := s.discover(ctx, decl.Source, decl.SourceRef, decl.Entry)
					if err != nil {
						return nil, err
					}
					if _, err := updateCandidate(disc, decl.Plugin, agent); err != nil {
						return nil, err
					}
				}
				if r.Action == "enable" || r.Action == "disable" {
					if !declared {
						p.Changes = append(p.Changes, Change{Name: name, Target: target, ID: b.ID, Binding: b, Action: "skip", Message: "This target was removed from shared intent; sync to finish local cleanup.", MessageKey: "plugins.note.removedIntent"})
						continue
					}
					selected := r.Action == "enable"
					b.Sync = &selected
					c := Change{Name: name, Target: target, ID: b.ID, Binding: b, Action: "selection", Message: "Save sync selection only. Run sync to install or remove this managed target.", MessageKey: "plugins.note.selection"}
					// What other machines get; choosing that here drops the override instead (#1169).
					shared := Binding{Sync: d.intent[name].Bindings[target].Sync}.Selected()
					c.Binding.MachineLocal, c.Binding.SharedSync = false, nil
					switch {
					case r.MachineLocal && selected == shared:
						c.Message, c.MessageKey = "Follow shared config on this machine again; shared config is unchanged. Run sync to install or remove this target here.", "plugins.note.localSelectionCleared"
					case r.MachineLocal:
						c.Binding.MachineLocal, c.Binding.SharedSync = true, &shared
						c.Message, c.MessageKey = "Save this machine's selection only; shared config is unchanged. Run sync to install or remove this target here.", "plugins.note.localSelection"
					case b.MachineLocal:
						c.Message, c.MessageKey = "Save sync selection and drop this machine's own selection. Run sync to install or remove this managed target.", "plugins.note.selectionClearsLocal"
					}
					p.Changes = append(p.Changes, c)
					continue
				}
				if r.Action == "unimport" && !d.canUnimport(name, target) {
					return nil, agentError{key: "plugins.error.unimportReceiptRequired", message: fmt.Sprintf("%s/%s has no local import backed by a shared source recipe", name, target), args: map[string]string{"name": name, "target": target}}
				}
				if b.ContextChanged {
					key, message, args := s.contextChanged(target)
					appendChange(Change{Name: name, Target: target, ID: b.ID, Binding: b, Action: "blocked", Message: message, MessageKey: key, MessageArgs: args})
					continue
				}
				// A native install that failed after its receipt was saved is planned again from
				// the declaration, so it still needs approval and still adds the marketplace.
				nativePending := b.Pending == "install" && b.ID == decl.Native
				if (b.ID == "" || nativePending) && declared && decl.Native != "" && b.Selected() && (r.Action == "sync" || r.Action == "update" || r.Action == "check") {
					appendChange(s.nativeChange(name, target, decl, b, host(target), r))
					continue
				}
				if b.ID == "" && (decl.Imported || r.Action == "remove" || !b.Selected()) {
					action, message, key := "skip", localImportMessage(), "plugins.note.localImportRequired"
					if r.Action == "remove" {
						action, message, key = "forget", "Remove declaration; no local native installation is bound.", "plugins.note.noLocalBinding"
					}
					if !b.Selected() && r.Action != "remove" {
						action, message, key = "noop", "", ""
					}
					p.Changes = append(p.Changes, Change{Name: name, Target: target, Binding: b, Action: action, Message: message, MessageKey: key})
					continue
				}
				if b.Cleanup && (r.Action == "sync" || r.Action == "update" || r.Action == "remove") {
					action := "remove"
					if item, exists := find(target, b.ID); (!exists || s.museForeign(target, b, item)) && host(target).Error == "" && !mayOwnMarket(target, b) {
						action = "forget"
					}
					old := b
					old.Cleanup = false
					removal := s.prepareChange(ctx, r, d, host, Change{Name: name, Target: target, ID: old.ID, Binding: old, Action: action, Message: "Remove the previous local installation before reconciling current intent.", MessageKey: "plugins.note.replaceLocal"}, nil)
					if removal.MessageKey == SkipCLIMissingKey {
						appendPrepared(removal)
						continue
					}
					changes, err := s.sourceReplacementChanges(ctx, r, name, target, decl, declared, removal, host(target))
					if err != nil {
						return nil, err
					}
					if len(changes) == 2 {
						changes[1].AddedComponents = s.addedComponents(old, target, changes[1].Components)
						replacement := s.prepareChange(ctx, r, d, host, changes[1], removal.ompRemoval)
						if replacement.Action != "blocked" && replacement.Action != "skip" {
							appendPrepared(changes[0])
						}
						appendPrepared(replacement)
					} else {
						appendPrepared(changes[0])
					}
					continue
				}
				if b.ID == "" && !decl.Imported {
					if r.Action == "check" {
						p.Changes = append(p.Changes, Change{Name: name, Target: target, Binding: b, Action: "native-check", Message: "Installation required on this machine; sync to review and install the source.", MessageKey: "plugins.note.installRequired"})
						continue
					}
					if skipped, ok := skipsMissingCLI(r, host(target), Change{Name: name, Target: target, Binding: b}); ok {
						appendPrepared(skipped)
						continue
					}
					c, err := s.sourceChange(ctx, name, target, decl, r.isolatesSourceErrors(), nil)
					if err != nil {
						return nil, err
					}
					appendChange(c)
					continue
				}
				if r.Action == "unimport" {
					c := Change{Name: name, Target: target, ID: b.ID, Binding: b, Action: "remove", Message: "Remove this machine's imported installation and its receipt; shared intent stays unchanged. The next sync installs the shared source recipe.", MessageKey: "plugins.note.localImportForgotten"}
					if _, exists := find(target, b.ID); !exists && host(target).Error == "" && !mayOwnMarket(target, b) {
						c.Action = "forget"
					}
					appendChange(c)
					continue
				}
				c := Change{Name: name, Target: target, ID: b.ID, Binding: b, Action: r.Action}
				item, exists := find(target, b.ID)
				// A Muse plugin the user installed again from their own folder is not this binding's.
				exists = exists && !s.museForeign(target, b, item)
				action := r.Action
				if r.Action == "sync" && b.Selected() && declared && sameDistribution(b, decl) && (b.SourceRef != decl.SourceRef || b.Pending == "update") {
					action = "update"
				}
				switch action {
				case "sync":
					if !b.Selected() {
						c.Action = "uninstall"
						if !exists && !ownMarket(target, b) && agent != "omp" {
							c.Action = "noop"
						}
						break
					}
					c.Action = b.Pending
					if c.Action == "" {
						c.Action = "install"
						if exists {
							c.Action = "noop"
						}
					}
					if c.Action == "install" && exists && b.PiRegistration == "" {
						c.Action = "noop"
					}
					if c.Action == "remove" && !exists && host(target).Error == "" && !mayOwnMarket(target, b) {
						c.Action = "forget"
					}
					if c.Action == "install" && b.Source == "" {
						c.Message = "Reinstall using its existing native marketplace."
					}
				case "remove":
					if !exists && host(target).Error == "" && !mayOwnMarket(target, b) {
						c.Action = "forget"
					}
				case "enable", "disable":
					selected := r.Action == "enable"
					c.Binding.Sync = &selected
					c.Binding.Pending = ""
					c.Action = "selection"
					c.Message = "Save sync selection only. Run sync to install or remove this managed target."
					c.MessageKey = "plugins.note.selection"
				case "check", "update":
					c, err = s.checkOrUpdate(ctx, r, c, action, decl, declared, exists, host(target))
					if agent == "claude" && exists && c.Action == "update" && c.Binding.Source == "" {
						c.nativeBefore = item.Version
					}
					if err != nil {
						return nil, err
					}
				}
				if (c.Action == "uninstall" || c.Action == "remove") && !exists && ownMarket(target, b) {
					c.Message, c.MessageKey = "The plugin is already gone; remove the marketplace Skillshare registered for it.", "plugins.note.marketplaceCleanup"
				}
				if c.Action == "install" && b.Source == "" && (agent == "antigravity" || agent == "cursor") {
					c.Action = "blocked"
					c.Message = "Imported installation has no reinstall source; install it in the native client, then sync again."
					c.MessageKey = "plugins.note.importInstallRequired"
				}
				local := d.state.Bindings[name][target]
				pendingRemoval := local.Pending != nil && (local.Pending.Action == "remove" || local.Pending.Action == "forget" || local.Pending.Action == "uninstall") && local.Pending.Store == s.storeIdentity(target) && local.Pending.Binding.ID == b.ID
				switch {
				case c.Action == "forget" && agent != "omp" || c.Action == "selection":
					p.Changes = append(p.Changes, c)
				case agent == "omp" && b.Source != "" && (c.Action == "update" && exists || r.Action == "update" && c.Action == "install" && pendingRemoval):
					// OMP's native upgrade replaces cache another project may still use.
					// Refresh the way a source change does: remove only this scope's
					// registration, keep the cache, and install the new commit under a
					// cache identity no project uses.
					removal := s.prepareChange(ctx, r, d, host, Change{Name: name, Target: target, ID: b.ID, Binding: b, Action: "remove", Message: "Remove the previous local installation before reconciling current intent.", MessageKey: "plugins.note.replaceLocal"}, nil)
					if removal.Action != "remove" {
						// Installing over a registration that stays would be the destructive upgrade.
						appendPrepared(removal)
						break
					}
					c.Action, c.ompRefresh = "install", true
					replacement := s.prepareChange(ctx, r, d, host, c, removal.ompRemoval)
					if replacement.Action != "blocked" && replacement.Action != "skip" {
						appendPrepared(removal)
					}
					appendPrepared(replacement)
				default:
					appendChange(c)
				}
			}
			if r.Action == "remove" && len(r.Targets) == 0 && len(d.packages[name].Bindings) == 0 {
				p.Changes = append(p.Changes, Change{Name: name, Action: "forget", Message: "Remove from Skillshare; no Agent has it."})
			}
		}
	}

	// A native installation can have only one owner in this configuration.
	for i := range p.Changes {
		c := &p.Changes[i]
		if c.Target == "" {
			continue
		}
		for name, pack := range d.packages {
			if c.ID != "" && name != c.Name && pack.Bindings[c.Target].ID == c.ID {
				c.Action = "blocked"
				c.Message = "This native plugin is already managed by package " + name
				p.Blocked = true
			}
		}
	}
	// Isolating a failed Agent only lets the others update. When none of them has
	// anything to do, the update is blocked as it was before isolation.
	if !r.All && r.isolatesTargets() && !slices.ContainsFunc(p.Changes, func(c Change) bool { return c.Action != "noop" && c.Action != "skip" }) {
		for i, c := range p.Changes {
			if c.Failed {
				p.Changes[i].Action, p.Changes[i].Failed = "blocked", false
				p.Blocked = true
			}
		}
	}
	if !p.Blocked && (r.Action == "remove" || r.Action == "sync") {
		removing := map[string]bool{}
		for _, c := range p.Changes {
			if r.Action == "remove" && c.Target == "herdr-app" && c.ID != "" && (c.Action == "remove" || c.Action == "forget") {
				removing[c.Name] = true
			}
		}
		plan := newHerdrLayoutPlan(d)
		orderHerdrLayoutChanges(p.Changes, plan,
			func(c Change) bool {
				return c.ID != "" && plan.owns(c.Name) && (r.Action == "sync" || removing[c.Name])
			},
			func(c Change) bool { return r.Action != "sync" || !c.Binding.Selected() })
		for i := range p.Changes {
			c := &p.Changes[i]
			if c.Target != "herdr-app" || c.ID == "" {
				continue
			}
			layouts := d.state.Bindings[c.Name][c.Target].HerdrLayouts
			switch {
			case r.Action == "remove" && (c.Action == "remove" || c.Action == "forget"):
				if err := s.prepareHerdrLayoutCleanup(ctx, c, d, removing); err != nil {
					return nil, err
				}
				if err := s.prepareHerdrLayoutView(ctx, c, plan, layouts, false, false); err != nil {
					return nil, err
				}
				planHerdrPlacement(c, layouts, true)
			case r.Action == "sync" && (c.Action == "uninstall" || c.Action == "install" || c.Action == "noop"):
				if err := s.prepareHerdrLayoutView(ctx, c, plan, layouts, c.Binding.Selected(), true); err != nil {
					return nil, err
				}
				planHerdrPlacement(c, layouts, false)
			}
		}
	}
	// Bind previews to source bytes, selected operations, native versions/inventory,
	// and config bytes. A changed selection or external edit invalidates approval.
	ompRoots := map[string]string{}
	for target, host := range hosts {
		if host.ompCacheRoot != "" {
			ompRoots[target] = host.ompCacheRoot
		}
	}
	ompRemovals := map[string]string{}
	ompRuntimePaths := map[string]string{}
	for _, c := range p.Changes {
		if c.ompRuntimePath != "" {
			ompRuntimePaths[c.Target+"\x00"+c.ID] = c.ompRuntimePath
		}
		if c.ompRemoval != nil {
			ompRemovals[c.Target+"\x00"+c.ID] = c.ompRemoval.revision
		}
	}
	stores := map[string]string{}
	for _, target := range s.targets() {
		stores[target] = s.storeIdentity(target)
	}
	var herdrPanelRevision string
	if p.HerdrPanel != nil {
		reviewed, _ := json.Marshal(struct {
			*HerdrPanelPlan
			Dock herdrDock
		}{p.HerdrPanel, p.HerdrPanel.dock})
		herdrPanelRevision = string(reviewed) + "\x00" + p.HerdrPanel.digest
	}
	fingerprint, _ := json.Marshal(struct {
		Request         Request
		Raw             string
		State           string
		Stores          map[string]string
		Changes         any
		Hosts           map[string]Host
		OMPCacheRoots   map[string]string
		OMPRemovals     map[string]string
		OMPRuntimePaths map[string]string
		HerdrPanel      string
	}{r, string(d.raw), string(d.stateRaw), stores, reviewedChanges(p.Changes), hosts, ompRoots, ompRemovals, ompRuntimePaths, herdrPanelRevision})
	p.hosts = hosts
	p.Revision = hash(fingerprint)
	return p, nil
}

// existingNativeSourceChange preserves explicit add adoption while protecting a
// shared source from a same-name native installation that can shadow its hooks.
func existingNativeSourceChange(c Change, installed []Installed, agent, market, declaredSource string, old Binding) Change {
	for _, native := range installed {
		if old.Cleanup && native.ID == old.ID {
			continue
		}
		if declaredSource != "" && agent == "claude" {
			name := native.Name
			if name == "" {
				name, _, _ = strings.Cut(native.ID, "@")
			}
			if name == c.Binding.Plugin {
				c.Action = "blocked"
				c.Message = "An independent native plugin has the same name and may shadow the reviewed source. Remove it in the native client before syncing, or use plugin import explicitly to keep the native installation."
				c.MessageKey = "plugins.note.independentNative"
				return c
			}
		}
		if declaredSource == "" && market != "" && native.ID == c.Binding.Plugin+"@"+market {
			c.Action = "import"
			c.ID = native.ID
			c.Binding = Binding{ID: native.ID, Version: native.Version}
			c.Message = "Already installed natively; adopt without reinstalling."
			c.MessageKey = "plugins.note.nativeAdopt"
			return c
		}
	}
	return c
}

// SkipCLIMissingKey marks a sync change left for a machine that has the Agent's CLI.
const SkipCLIMissingKey = "plugins.skip.cliMissing"

// skipsMissingCLI returns the change sync leaves for a target whose CLI is not installed
// here. A shared config names Agents this machine may not have (#1189): sync leaves such a
// target, whatever else would block it, and applies the rest. Nothing runs for it, so its
// receipts and pending removals wait for the CLI, and its source is not resolved: this
// machine may not have it. A target named with --target still fails; a change that
// touches no Agent keeps its own action.
func skipsMissingCLI(r Request, h Host, c Change) (Change, bool) {
	if r.Action != "sync" || h.Status != HostMissing || h.Error == "" || slices.Contains(r.Targets, c.Target) ||
		c.Action == "skip" || c.Action == "forget" || c.Action == "selection" {
		return c, false
	}
	c.Action, c.Failed, c.Message = "skip", false, c.Target+" CLI is not installed here; skipped."
	c.MessageKey, c.MessageArgs = SkipCLIMissingKey, map[string]string{"target": c.Target}
	return c, true
}

func (s *Service) prepareChange(ctx context.Context, r Request, d *document, host func(string) Host, c Change, cleanup *ompRemoval) Change {
	if (r.Action == "add" || r.Action == "import") && d.packages[c.Name].Bindings[c.Target].ContextChanged {
		c.Action = "blocked"
		c.MessageKey, c.Message, c.MessageArgs = s.contextChanged(c.Target)
		return c
	}
	h := host(c.Target)
	if skipped, ok := skipsMissingCLI(r, h, c); ok {
		return skipped
	}
	agent := s.agentOf(c.Target)
	failChange := func(message, key string, args map[string]string) {
		if r.isolatesTargets() {
			c.Action, c.Failed = "skip", true
		} else {
			c.Action = "blocked"
		}
		c.Message, c.MessageKey, c.MessageArgs = message, key, args
	}
	if agent == "pi" && c.Binding.PiRegistration != "" && len(c.piRecord) == 0 && (c.Action == "install" || c.Action == "uninstall" || c.Action == "remove" || c.Action == "update") {
		if err := s.preparePiRegistration(ctx, &c); err != nil {
			failChange(err.Error(), "", nil)
		}
	}
	if agent == "herdr-app" && r.Action == "add" && h.Status == HostMissing {
		c.Action = "blocked"
		c.Message = "Herdr app home is absent: " + herdrHome()
		c.MessageKey, c.MessageArgs = "plugins.note.herdrAddHomeMissing", map[string]string{"path": herdrHome()}
	}
	if agent == "herdr-app" && c.Action == "update" && c.Binding.Entry != "" {
		c.Message = "Close " + c.ID + "'s chat before applying; reopen it after."
		c.MessageKey, c.MessageArgs = "plugins.note.herdrLauncherUpdate", map[string]string{"id": c.ID}
	}
	// A change already blocked or skipped keeps its own reason; the key always matches the message.
	if h.Error != "" && c.Action != "blocked" && c.Action != "skip" {
		failChange(h.Error, h.ErrorKey, h.ErrorArgs)
	}
	if agent == "omp" && (c.Action == "install" || c.Action == "import") {
		if key, message, args := s.ompOwnerConflict(c); key != "" {
			failChange(message, key, args)
		}
	}
	if agent == "opencode" && openCode2(h.Version) && c.Action != "remove" && c.Action != "uninstall" && c.Action != "forget" && c.Action != "blocked" {
		path, err := s.openCodeLocalPath(c.Target, c.ID)
		if err != nil {
			failChange(err.Error(), "", nil)
		}
		if path != "" && isRegularFile(path) {
			failChange("OpenCode v2 requires a directory registration, not a plugin file; remove this binding and add its package again.", "plugins.problem.opencodeDirectory", nil)
		}
		if path != "" && c.Binding.Source == "" && c.Action != "blocked" && c.Action != "skip" {
			if err := openCodeDirectory(path); err != nil {
				failChange(err.Error(), "", nil)
			}
		}
	}
	reinstall := r.Action == "update" && c.Action == "install"
	if (agent == "cursor" || agent == "antigravity") && (r.Action == "update" || r.Action == "remove") &&
		(c.Action == "update" || c.Action == "remove" || reinstall) {
		if err := s.previewLocalCopy(c.Target, c.ID); err != nil {
			c.Failed = true
			c.Message, c.MessageKey, c.MessageArgs = err.Error(), "", nil
		}
	}
	// An update that cannot reach a target skips it, so the plugin's other Agents still update.
	skip := func(key, message string, args map[string]string) {
		c.Action = "skip"
		c.Message, c.MessageKey, c.MessageArgs = message, key, args
	}
	// An import receipt is not a reviewed reinstall source. Report a missing
	// marketplace before directing the user to repair it in the native client.
	if c.Binding.Source == "" && marketplaceAgent(agent) && (c.Action == "install" || c.Action == "update") && h.Marketplaces != nil {
		market := marketOf(c.ID)
		if _, ok := h.Marketplaces[market]; !ok && c.Binding.Native != "" && c.Action == "install" {
			// A declared native ID adds its marketplace first, when it names one.
			if c.nativeMarket == "" {
				failChange(fmt.Sprintf("Marketplace %s is not registered here and the declaration names no marketplace to add it from; add marketplace: to the binding, or add the marketplace in the native client.", market), "plugins.error.nativeMarketplaceMissing", map[string]string{"market": market})
			}
		} else if !ok {
			skip("plugins.skip.marketplaceGone", fmt.Sprintf("The native marketplace %s is gone. Restore it in the native client, or remove this Agent and add the plugin again from its source.", market), map[string]string{"market": market})
		}
	}
	// Claude reads a skill folder that has a plugin manifest as <name>@skills-dir, and loads
	// only one plugin per name.
	if c.Action == "install" && agent == "claude" && c.MessageKey == "" {
		name, _, _ := strings.Cut(c.ID, "@")
		// Check after native adoption, including later installs from a recorded folder or sync.
		folder := strings.HasPrefix(c.Binding.Source, "https://github.com/") && strings.Contains(c.Binding.Source, "/tree/HEAD/")
		for _, item := range h.Installed {
			if folder && item.ID != c.ID && item.ID != name+"@skills-dir" && strings.HasPrefix(item.ID, name+"@") {
				return claudeIDChange(c, item.ID)
			}
			if item.ID == name+"@skills-dir" {
				c.Message = fmt.Sprintf("Claude's skills folder also has a %s plugin; Claude will load this plugin and skip that copy until one of them is renamed or removed.", name)
				c.MessageKey, c.MessageArgs = "plugins.note.skillsDirClash", map[string]string{"name": name}
			}
		}
	}
	// omp copies a marketplace plugin without running it, but imports its extension modules
	// and tools in-process at its next start; there is no native trust prompt to lean on.
	if agent == "omp" && (c.Action == "install" || c.Action == "update") && c.Message == "" {
		c.Message, c.MessageKey = "Installs the reviewed snapshot. If the plugin provides extensions or tools, OMP loads them at its next startup.", "plugins.note.ompRuntime"
	}
	// pi update keeps an npm package pinned to an exact version.
	if version := pinnedNpm(c.ID); c.Action == "update" && agent == "pi" && version != "" {
		skip("plugins.skip.npmPinned", fmt.Sprintf("Pinned to %s; to use another version, add the package again with that version.", version), map[string]string{"version": version})
	}
	// pi update has no project scope, and OpenCode v1 has no update command. omp's upgrade
	// would reinstall whatever the native marketplace holds, which Skillshare never reviewed.
	if c.Action == "update" && c.Binding.Source == "" && (s.ProjectRoot != "" && agent == "pi" || agent == "omp") || c.Action == "update" && c.Binding.Source == "" && agent == "opencode" && (s.ProjectRoot != "" || !openCode2(h.Version)) {
		skip("plugins.skip.imported", "Update imported packages in the native client; Skillshare updates reviewed source snapshots only.", nil)
	}
	if c.Action == "update" && agent == "opencode" && c.Binding.Source == "" {
		path, err := s.openCodeLocalPath(c.Target, c.ID)
		if err != nil {
			failChange(err.Error(), "", nil)
		} else if path != "" {
			skip("plugins.skip.opencodeLocal", "Imported local package: edit it at its source; Skillshare does not run a dependency installer.", nil)
		}
	}
	// OpenCode would answer that the package is not configured, which reads like its loading race.
	if c.Action == "update" && agent == "opencode" && c.Binding.Source == "" && !slices.ContainsFunc(h.Installed, func(item Installed) bool { return item.ID == c.ID }) {
		skip("plugins.skip.opencodeNotConfigured", "OpenCode's settings no longer list this package; add it again in OpenCode, or remove this Agent from the plugin.", nil)
	}
	if c.Action == "update" && agent == "opencode" && c.Binding.Source == "" {
		help, err := s.run(ctx, c.Target, "plugin", "update", "--help")
		if err != nil || !strings.Contains(string(help), "update") {
			skip("plugins.skip.opencodeNoUpdate", "Installed OpenCode does not expose a verified plugin update command.", nil)
		}
	}
	if c.Binding.Source == "" && commandTarget(agent) && c.Action == "install" {
		c.Action = "blocked"
		c.Message = "This imported plugin has no reviewed reinstall source; install or update in the native client."
		c.MessageKey = "plugins.note.importInstallRequired"
	}
	if c.Binding.Source == "" && commandTarget(agent) && c.Action == "update" {
		skip("plugins.skip.imported", "This imported plugin has no reviewed reinstall source; update it in the native client.", nil)
	}
	if (c.Action == "update" || r.Action == "update" && c.Action == "install") && (agent == "copilot" || agent == "antigravity-cli") {
		label := "GitHub Copilot CLI"
		msg := "Update in Copilot to preserve native enablement."
		if agent == "antigravity-cli" {
			label = "Antigravity CLI"
			msg = "Update in Antigravity CLI to preserve native enablement."
		}
		enabled := false
		for _, item := range h.Installed {
			if item.ID == c.ID && item.EnabledKnown && item.Enabled {
				enabled = true
				break
			}
		}
		if !enabled {
			skip("plugins.skip.keepEnablement", msg, map[string]string{"agent": label})
		}
	}
	if c.Action == "update" && agent == "codex" && c.Binding.Source == "" {
		// An imported plugin comes from a Codex marketplace, which Codex upgrades together
		// with every plugin installed from it, as it also does when it starts.
		market := marketOf(c.ID)
		help, err := s.run(ctx, c.Target, "plugin", "marketplace", "--help")
		if err != nil || !strings.Contains(string(help), "upgrade") {
			skip("plugins.skip.codexNoUpgrade", "Installed Codex cannot upgrade marketplaces; update the plugin in Codex.", nil)
		} else {
			c.Message = fmt.Sprintf("Upgrades the Codex marketplace %s, which reinstalls every plugin installed from it.", market)
			c.MessageKey, c.MessageArgs = "plugins.note.codexUpgrade", map[string]string{"market": market}
		}
	}
	if c.Action == "update" && agent == "codex" && c.Binding.Source != "" {
		for _, item := range h.Installed {
			// Codex's add, which updates the plugin, always enables it.
			if item.ID == c.ID && !item.Enabled {
				skip("plugins.skip.codexDisabled", "Enable the plugin in Codex before updating it; updating would turn it back on.", nil)
			}
		}
	}
	if c.Action == "update" && agent == "claude" && c.Binding.Source != "" {
		for _, item := range h.Installed {
			if item.ID != c.ID {
				continue
			}
			// Claude's native plugin update skips a plugin whose version did not change.
			// Reinstall so updated content reaches Claude, but never re-enable one the
			// user disabled natively.
			if c.Binding.Version == "" || item.Version == c.Binding.Version {
				if item.EnabledKnown && !item.Enabled {
					skip("plugins.skip.keepEnablement", "Update in Claude Code to preserve native enablement.", map[string]string{"agent": "Claude Code"})
				} else {
					c.claudeReinstall = true
				}
			}
			break
		}
	}
	// Only changes that will run a native command need native support; an intentional skip above
	// is not a failed target.
	if c.Action != "blocked" && c.Action != "noop" && c.Action != "forget" && c.Action != "skip" && c.Action != "import" && c.Action != "update-available" && c.Action != "native-check" {
		if c.claudeReinstall {
			for _, op := range []string{"remove-for-reinstall", "install"} {
				if err := s.verifyCommand(ctx, c.Target, op, c.ID); err != nil {
					failChange(err.Error(), "", nil)
					break
				}
			}
		} else if err := s.verifyCommand(ctx, c.Target, c.Action, c.ID); err != nil {
			failChange(err.Error(), "", nil)
		}
	}
	// Skips above are not native commands; what is left for omp must not destroy a shared cache.
	if agent == "omp" && h.Error == "" {
		ompGuard(h, &c)
		if c.Action == "install" {
			s.prepareOMPInstall(ctx, h, &c, cleanup)
		}
		if c.Action == "noop" && !c.Guidance && c.Binding.Selected() && c.Binding.Source != "" && (r.Action == "sync" || r.Action == "update") {
			s.prepareOMPRepair(ctx, h, &c)
		}
		if c.Action == "remove" || c.Action == "uninstall" || c.Action == "forget" {
			local := d.state.Bindings[c.Name][c.Target]
			reviewedVersion := c.Binding.Version
			if local.Pending != nil && (local.Pending.Action == "remove" || local.Pending.Action == "forget" || local.Pending.Action == "uninstall") && local.Pending.Store == s.storeIdentity(c.Target) && local.Pending.Binding.ID == c.Binding.ID && local.Pending.OMPRemovalVersion != "" {
				c.Binding.Version = local.Pending.OMPRemovalVersion
			}
			s.prepareOMPRemoval(h, &c)
			c.Binding.Version = reviewedVersion
		}
	}
	if r.isolatesTargets() && c.Action == "blocked" {
		c.Action, c.Failed = "skip", true
	}
	return c
}

func (s *Service) checkOrUpdate(ctx context.Context, r Request, c Change, action string, decl declaration, declared, exists bool, host Host) (Change, error) {
	b, target := c.Binding, c.Target
	agent := s.agentOf(target)
	if !b.Selected() {
		c.Action = "noop"
		return c, nil
	}
	if r.Action == "check" && b.Cleanup && (!declared || decl.Imported || piNpm(decl)) {
		c.Action, c.Message = "native-check", "Previous installation requires cleanup; sync to reconcile current intent."
		c.MessageKey = "plugins.note.cleanupRequired"
		return c, nil
	}
	if b.Source == "" && (r.Action != "check" || !declared || b.Imported || decl.Imported || piNpm(decl)) {
		// An npm package has no source snapshot to compare; npm names its latest version instead.
		installed, latest := s.npmVersions(ctx, target, b.ID, host)
		known := installed != nil && latest != nil
		if known && slices.Compare(latest, installed) <= 0 {
			c.Action = "noop"
			return c, nil
		}
		if r.Action != "check" {
			// No version is recorded: what Pi installed is read back from the package each time.
			return c, nil
		}
		if known {
			c.Action = "update-available"
			c.Binding.Version = fmt.Sprintf("%d.%d.%d", latest[0], latest[1], latest[2])
			return c, nil
		}
		c.Action = "native-check"
		c.Message, c.MessageKey = "Imported installation: use the native marketplace to check releases.", "plugins.note.nativeCheck"
		return c, nil
	}
	source, ref, plugin, entry := b.Source, b.SourceRef, b.Plugin, b.Entry
	if r.Action == "check" && declared && !decl.Imported {
		source, ref, plugin, entry = decl.Source, decl.SourceRef, decl.Plugin, decl.Entry
	}
	if declared && action == "update" {
		ref = decl.SourceRef
		c.Action = "update"
	}
	if r.SourceRef != "" {
		ref = r.SourceRef
	}
	if r.Action == "check" && s.sourceUnmoved(ctx, b, source, ref, plugin, entry) {
		c.Action, c.Components = "noop", b.Components
		return c, nil
	}
	disc, err := s.discover(ctx, source, ref, entry)
	if err != nil {
		if !r.isolatesSourceErrors() {
			return c, err
		}
		key, args := ErrorKey(err)
		c.Action, c.Failed = "skip", true
		c.Message, c.MessageKey, c.MessageArgs = err.Error(), key, args
		return c, nil
	}

	candidate, candidateErr := updateCandidate(disc, plugin, agent)
	if candidateErr != nil {
		if candidate == nil && !r.isolatesSourceErrors() {
			return c, candidateErr
		}
		c.Action = "blocked"
		if r.isolatesTargets() || candidate == nil {
			c.Action, c.Failed = "skip", true
		}
		c.Message = candidateErr.Error()
		c.MessageKey, c.MessageArgs = ErrorKey(candidateErr)
		return c, nil
	}

	if agent == "opencode" {
		problem := candidate.TargetInfo[agent].openCodeV1Error
		if openCode2(host.Version) {
			problem = candidate.TargetInfo[agent].openCodeV2Error
		}
		if problem != "" {
			c.Action, c.Message = "blocked", problem
			return c, nil
		}
	}
	c.Components, c.sourceVersion = candidate.TargetInfo[agent].Components, &candidate.Version
	digest := disc.digestFor(plugin)
	if digest == b.Digest && b.Pending == "" && source == b.Source && ref == b.SourceRef && plugin == b.Plugin && entry == b.Entry {
		c.Action = "noop"
	} else if r.Action == "check" {
		c.Action = "update-available"
		c.Message, c.MessageKey = "Source content changed; review an update before applying.", "plugins.note.sourceChanged"
		// Check is read-only; the binding carries the source's version, commit and digest so the change can show
		// old → new and a later update can tell whether the source moved again since.
		c.Binding.Source, c.Binding.SourceRef, c.Binding.Plugin, c.Binding.Entry = source, ref, plugin, entry
		c.Binding.Version = candidate.TargetInfo[agent].Version
		c.Binding.Commit = disc.Commit
		c.Binding.Digest = digest
	} else {
		c.Binding.Digest = digest
		c.Binding.Commit = disc.Commit
		c.Binding.SourceRef = disc.SourceRef
		c.Binding.Version = candidate.TargetInfo[agent].Version
		c.Binding.Components = candidate.TargetInfo[agent].Components
		if !exists {
			c.Action = "install"
		}
	}
	if exists && c.Action != "noop" {
		c.AddedComponents = s.addedComponents(b, target, c.Components)
	}
	return c, nil
}

// addedComponents are those of components the copy installed for b does not have. Without a
// digest Skillshare did not install that copy, so what it has is unknown.
func (s *Service) addedComponents(b Binding, target string, components []string) []string {
	if b.Digest == "" {
		return nil
	}
	in := func(had []string) func(string) bool {
		return func(component string) bool { return slices.Contains(had, component) }
	}
	added := slices.DeleteFunc(slices.Clone(components), in(b.Components))
	if len(added) == 0 || !s.ownedSnapshot(b, target) {
		return added
	}
	// The record holds what was detected at install time; the copy itself answers for
	// components an older Skillshare did not detect.
	agent := s.agentOf(target)
	disc, err := discoverRoot(filepath.Join(s.snapshotPath(b, target), "content"), b.Source, b.Entry)
	if err != nil {
		return added
	}
	if candidate, err := updateCandidate(disc, b.Plugin, agent); err == nil {
		added = slices.DeleteFunc(added, in(candidate.TargetInfo[agent].Components))
	}
	return added
}

// addBindingCommand is the plugin add command that gives name a binding for target, from the
// source the package records, or one of its bindings records, in the scope s serves.
func (s *Service) addBindingCommand(pack packageDeclaration, name, target string) string {
	from := declaration{Source: pack.Source, SourceRef: pack.SourceRef, Plugin: pack.Plugin, Entry: pack.Entry}
	if from.Source == "" {
		for _, t := range slices.Sorted(maps.Keys(pack.Bindings)) {
			if b := pack.Bindings[t]; b.Source != "" {
				from = b
				break
			}
		}
	}
	quote := func(v string) string { // single-quote anything beyond characters a shell leaves alone
		if strings.Trim(v, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789@%+=:,./_-") == "" {
			return v
		}
		return "'" + strings.ReplaceAll(v, "'", `'\''`) + "'"
	}
	// A source with a credential or query in it is not repeated in an error.
	source := "<source>"
	if from.Source != "" && redactSource(from.Source) == from.Source {
		source = quote(from.Source)
	}
	args := []string{"skillshare plugin add", source, "--name", name, "--target", target}
	if isNpmSource(from.Source) { // add takes none of these with an npm source, but OMP takes a plugin
		plugin := from.Plugin
		from = declaration{}
		if s.agentOf(target) == "omp" {
			from.Plugin = plugin
		}
	}
	for _, f := range [][2]string{{"--plugin", from.Plugin}, {"--source-ref", from.SourceRef}, {"--entry", from.Entry}} {
		if f[1] != "" {
			args = append(args, f[0], quote(f[1]))
		}
	}
	if s.ProjectRoot != "" {
		return strings.Join(append(args, "-p"), " ")
	}
	return strings.Join(append(args, "-g"), " ")
}
