package plugin

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	codexHookReviewOutcomeKey     = "plugins.outcome.codexHookReview"
	codexHookReviewOutcomeMessage = "This Codex plugin declares hooks. Review them in /hooks. If an open session still reports the old error, resume it."
)

func (s *Service) Apply(ctx context.Context, r Request, revision string) (*Result, error) {
	if revision == "" {
		return nil, fmt.Errorf("preview the plugin changes before applying")
	}
	unlock, err := s.Lock()
	if err != nil {
		return nil, err
	}
	defer unlock()
	// CLI commands may cache discovery across preview and apply. Reuse
	// immutable checkouts, but re-resolve the published tag and its commit.
	bulk := s.reads != nil && r.Action == "update" && r.All
	if s.reads != nil && !bulk {
		m := &s.reads.releases
		m.mu.Lock()
		m.calls = nil
		m.mu.Unlock()
	}
	p, err := s.Preview(ctx, r)
	if err != nil {
		return nil, err
	}
	if p.Revision != revision {
		// A source that answered the preview but not this second look is a likely
		// change: name it, so a flaky network does not read as an edit (#1167).
		var unread []string
		for _, c := range p.Changes {
			if c.Failed {
				unread = append(unread, c.Name+" ("+c.Target+"): "+c.Message)
			}
		}
		if len(unread) != 0 {
			return nil, fmt.Errorf("plugin state changed since preview; preview again. Could not read: %s", strings.Join(unread, "; "))
		}
		return nil, fmt.Errorf("plugin state changed since preview; preview again")
	}
	if bulk {
		recheckBulkReleases(ctx, p.Changes)
	}
	if len(r.Plugins) > 1 {
		batch := *s
		batch.batchSources = make(map[[2]string]pluginCheckout)
		defer func() {
			for _, checkout := range batch.batchSources {
				checkout.cleanup()
			}
		}()
		return batch.applyPlan(ctx, r, p)
	}
	return s.applyPlan(ctx, r, p)
}

func cachedRelease(ctx context.Context, cache *memo[resolvedRelease], source, prefix string) (resolvedRelease, error) {
	return cache.get(source+"\x00"+prefix, func() (resolvedRelease, error) {
		tag, commit, err := lookupPluginRelease(ctx, source, prefix)
		return resolvedRelease{tag, commit}, err
	})
}

// The CLI shares one discovery cache for update --all. Verify the complete
// reviewed plan under the lock first. A release that moved or disappeared
// since discovery can then only remove work, never authorize a new commit.
func recheckBulkReleases(ctx context.Context, changes []Change) {
	var fresh memo[resolvedRelease]
	failed := make(map[[2]string]error)
	for _, c := range changes {
		b := c.Binding
		if b.Track != "release" || (c.Action != "install" && c.Action != "update" && c.Action != "noop") {
			continue
		}
		rel, err := cachedRelease(ctx, &fresh, b.Source, releasePrefix(b.TagPrefix))
		if err == nil && (rel.tag != b.ReleaseTag || rel.commit != b.Commit) {
			err = ErrSourceMoved
		}
		if err != nil {
			failed[[2]string{c.Name, c.Target}] = err
		}
	}
	// A replacement can include a removal before its install. Skip both.
	for i, c := range changes {
		if err := failed[[2]string{c.Name, c.Target}]; err != nil {
			changes[i], _ = sourceChangeFailure(c.Name, c.Target, true, err)
		}
	}
}

// ompReplacementInstall is the install from a source that follows c when c removes an OMP
// registration to replace it: an update's refresh, or a changed source. It is nil when
// that install would use the snapshot of the installation c removes.
func (s *Service) ompReplacementInstall(changes []Change, c Change) *Change {
	if c.ompRemoval == nil {
		return nil
	}
	for i := range changes {
		next := &changes[i]
		if next.Action == "install" && next.Binding.Source != "" && next.Name == c.Name && next.Target == c.Target {
			if s.snapshotPath(next.Binding, c.Target) == s.snapshotPath(c.Binding, c.Target) {
				return nil
			}
			return next
		}
	}
	return nil
}

// Lock serializes CLI and UI mutations across processes, not just HTTP requests.
func (s *Service) Lock() (unlock func(), err error) {
	path := s.operationLockPath()
	if err := noSymlink(s.StateDir, path); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	lock, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return nil, fmt.Errorf("another plugin operation is running (lock: %s)", path)
	}
	_ = lock.Close()
	return func() { _ = os.Remove(path) }, nil
}

// applyPlan persists declarations once, then records all native work privately.
func (s *Service) applyPlan(ctx context.Context, r Request, p *Plan) (_ *Result, resultErr error) {
	if p.Blocked {
		return nil, fmt.Errorf("resolve blocked plugin targets before applying")
	}
	if r.Action == "check" {
		return nil, fmt.Errorf("check is read-only")
	}
	d, err := s.load()
	if err != nil {
		return nil, err
	}
	// Reuse the inventory already observed by this apply's fresh Preview.
	s.adoptLegacy(d, func(target string) Host {
		if h, ok := p.hosts[target]; ok {
			return h
		}
		return s.host(ctx, target)
	})
	before, _ := yaml.Marshal(d.intent)
	for _, c := range p.Changes {
		if c.Action == "skip" || c.Action == "blocked" {
			continue
		}
		pack := d.intent[c.Name]
		if pack.Bindings == nil {
			pack.Bindings = map[string]declaration{}
		}
		switch r.Action {
		case "add":
			decl := declarationForAdd(r, c)
			if old, exists := pack.Bindings[c.Target]; exists {
				decl.Sync = old.Sync
			}
			if c.Target == "" || pack.Source == "" {
				source := decl
				if c.catalog != nil {
					source = *c.catalog
				}
				pack.Track, pack.TagPrefix = source.Track, source.TagPrefix
				pack.Source, pack.SourceRef, pack.Plugin, pack.Entry = source.Source, source.SourceRef, source.Plugin, source.Entry
			}
			if c.Target != "" {
				pack.Bindings[c.Target] = decl
			}
			d.intent[c.Name] = pack
		case "manage":
			// Only the install carries the recipe; the removal before it leaves intent alone.
			if c.recipe != nil {
				decl := *c.recipe
				decl.Sync = pack.Bindings[c.Target].Sync
				pack.Bindings[c.Target] = decl
				d.intent[c.Name] = pack
			}
		case "import":
			// Importing an existing declaration records only local evidence, unless
			// the import is shared: then its native ID replaces the declaration.
			if c.nativeShare != "" {
				pack.Bindings[c.Target] = declaration{Imported: true, Native: c.nativeShare, Marketplace: c.nativeMarket, Sync: pack.Bindings[c.Target].Sync}
				d.intent[c.Name] = pack
			} else if old, exists := pack.Bindings[c.Target]; !exists {
				pack.Bindings[c.Target] = declaration{Imported: true, Sync: old.Sync}
				d.intent[c.Name] = pack
			}
		case "enable", "disable":
			selected := r.Action == "enable"
			// A shared selection made here, or a local one that matches it, drops this
			// machine's own (#1169).
			local := d.state.Bindings[c.Name][c.Target]
			local.Sync = nil
			if c.Binding.MachineLocal {
				local.Sync = &selected
			}
			d.putLocal(c.Name, c.Target, local)
			if !r.MachineLocal {
				b := pack.Bindings[c.Target]
				b.Sync = &selected
				pack.Bindings[c.Target] = b
				d.intent[c.Name] = pack
			}
		case "remove":
			if len(r.Targets) == 0 {
				delete(d.intent, c.Name)
			} else {
				delete(pack.Bindings, c.Target)
				if len(pack.Bindings) == 0 && pack.Source == "" {
					delete(d.intent, c.Name)
				} else {
					d.intent[c.Name] = pack
				}
			}
		case "update":
			if (r.SourceRef != "" || r.Track != "") && c.Target != "" {
				b := pack.Bindings[c.Target]
				b.SourceRef, b.Track, b.TagPrefix = r.SourceRef, r.Track, r.TagPrefix
				pack.Bindings[c.Target] = b
				d.intent[c.Name] = pack
			}
		}
	}
	after, _ := yaml.Marshal(recordPackageVersions(d, r, p))
	if !bytes.Equal(before, after) {
		// Preserve verified receipts and unresolved proof candidates before rewriting legacy YAML.
		if d.hasLocalState() {
			if err := s.saveState(d); err != nil {
				return nil, err
			}
		}
		if err := s.saveAndPruneVersions(d); err != nil {
			return nil, err
		}
	}
	s.applyConfig = &d.raw
	defer func() { s.applyConfig = nil }()
	result := &Result{Results: []Outcome{}, SkippedTargets: p.SkippedTargets}
	var layout herdrLayoutReceipt
	if p.HerdrPanel != nil && p.HerdrPanel.Mod != "" {
		// On first install Herdr can dock into the active layout as soon as
		// the folder appears. Place the reviewed dock first.
		defer func() {
			if layout.placedValid() {
				resultErr = errors.Join(resultErr, s.takeHerdrPlacement(ctx, d, p.Changes[0].Name, layout, true))
			}
		}()
		if err := s.checkApplyIntent(); err != nil {
			return nil, err
		}
		layout, err = s.applyHerdrPanel(ctx, d, p.HerdrPanel)
		if err != nil {
			return nil, err
		}
	}
	failures := []error{}
	failed := map[string]bool{}
	// OMP targets an earlier change in this apply already wrote natively.
	ompWritten := map[string]bool{}
	restores := map[string]piRestoreReceipt{}
	for _, c := range p.Changes {
		key := c.Name + "\x00" + c.Target
		if failed[key] {
			continue
		}
		outcome := Outcome{Name: c.Name, Target: c.Target, Guidance: c.Guidance}
		if c.Action == "skip" {
			outcome.Status = "skipped"
			if c.Failed {
				outcome.Status, failed[key] = "failed", true
				failures = append(failures, errors.New(c.Message))
			}
			outcome.Message, outcome.MessageKey, outcome.MessageArgs = c.Message, c.MessageKey, c.MessageArgs
			result.Results = append(result.Results, outcome)
			continue
		}
		if c.Action == "selection" || c.Target == "" || c.ID == "" && c.Action == "forget" {
			outcome.Status = "saved"

			if c.Action == "forget" {
				outcome.Status = "removed"
				outcome.Message = "Removed from Skillshare."
				for target, local := range d.state.Bindings[c.Name] {
					if c.Target == "" || c.Target == target {
						local.Legacy = nil
						d.putLocal(c.Name, target, local)
					}
				}
			}
			result.Results = append(result.Results, outcome)
			continue
		}
		local := d.state.Bindings[c.Name][c.Target]
		decl, declared := d.intent[c.Name].Bindings[c.Target]
		view := c.herdrLayoutView
		herdrEnabledSync := r.Action == "sync" && c.Target == "herdr-app" && c.Binding.Selected()
		if view != nil && (!view.Resume || c.Action == "noop") {
			if err := d.checkIntent(s.ConfigPath); err != nil {
				return result, errors.Join(append(failures, err)...)
			}
			if err := s.applyHerdrLayoutView(ctx, d, view, &local); err != nil {
				return result, errors.Join(append(failures, err)...)
			}
			d.putLocal(c.Name, c.Target, local)
			if err := s.saveState(d); err != nil {
				return result, errors.Join(append(failures, err)...)
			}
		}
		var stuck []string
		if place := c.herdrPlacement; place != nil && (place.Off || c.Action == "noop") {
			if err := d.checkIntent(s.ConfigPath); err != nil {
				return result, errors.Join(append(failures, err)...)
			}
			if place.Off {
				if err := s.herdrPlacementOff(ctx, d, &c, &local); err != nil {
					return result, errors.Join(append(failures, err)...)
				}
			} else {
				stuck = herdrPlacementOn(&local)
			}
			d.putLocal(c.Name, c.Target, local)
			if err := s.saveState(d); err != nil {
				return result, errors.Join(append(failures, err)...)
			}
		}

		if c.Action == "noop" {
			if r.Action == "add" && !c.Binding.Imported && local.Applied != nil && c.Binding.ID == local.Applied.Binding.ID {
				local.Applied.Intent, local.Applied.Binding.Imported = decl.fingerprint(), c.Binding.Imported
				local.Legacy = nil
				d.putLocal(c.Name, c.Target, local)
			}
			if local.Pending != nil && local.Applied == nil && c.Binding.Selected() && !c.Binding.Cleanup && local.Pending.Intent == decl.fingerprint() {
				h := s.host(ctx, c.Target)
				if h.Error != "" || !slices.ContainsFunc(h.Installed, func(i Installed) bool { return i.ID == c.ID }) || c.Binding.Source != "" && !s.ownedSnapshot(c.Binding, c.Target) {
					return result, fmt.Errorf("pending installation could not be verified; preview again")
				}
				local.Applied = local.Pending
				local.Applied.Action = ""
			}
			if local.Pending != nil {
				local.Pending = nil
				d.putLocal(c.Name, c.Target, local)
			}
			outcome.Status = "unchanged"
			outcome.Message, outcome.MessageKey, outcome.MessageArgs = c.Message, c.MessageKey, c.MessageArgs
			if len(stuck) != 0 {
				outcome.Message, outcome.MessageKey = "Its panel could not be put back in the Herdr layout "+strings.Join(stuck, ", ")+" because the layout changed.", "plugins.note.herdrPlacementStuck"
				outcome.MessageArgs = map[string]string{"layout": strings.Join(stuck, ", ")}
			}
			if c.ompDependencies != "" {
				outcome.Guidance = false
				outcome.Message, outcome.MessageKey, outcome.MessageArgs = "Installed the plugin's npm dependencies with bun in OMP's cache. OMP loads its extensions at its next startup.", "plugins.outcome.ompDependenciesInstalled", nil
				if err := s.repairOMPDependencies(ctx, c.ompDependencies); err != nil {
					outcome.Status, outcome.Message = "failed", err.Error()
					outcome.MessageKey, outcome.MessageArgs = ErrorKey(err)
					failures = append(failures, err)
				}
			}
			result.Results = append(result.Results, outcome)
			continue
		}
		// Replacing an OMP plugin removes this scope's registration before it installs
		// the new source, so download and check that source first: one that can't be
		// read must leave the old install as it is (#1167).
		if replacement := s.ompReplacementInstall(p.Changes, c); replacement != nil {
			if _, err := s.materialize(ctx, replacement.Binding, c.Target); err != nil {
				outcome.Status, outcome.Message = "failed", err.Error()
				outcome.MessageKey, outcome.MessageArgs = ErrorKey(err)
				failures = append(failures, err)
				failed[key] = true
				result.Results = append(result.Results, outcome)
				continue
			}
			// The replacement's identity is not the installation this removes, and nothing
			// installed in this scope comes from it, so a snapshot this replaced backs up no
			// installation; keeping it would stop the install. materialize already refused a
			// backup left by an unfinished replacement.
			_ = os.RemoveAll(s.snapshotPath(replacement.Binding, c.Target) + ".previous")
		}
		if err := d.checkIntent(s.ConfigPath); err != nil {
			return result, errors.Join(append(failures, err)...)
		}
		if err := s.savePiRegistration(c); err != nil {
			return result, err
		}
		intent := decl.fingerprint()
		if (c.Action == "remove" || c.Action == "forget") && local.Pending != nil && local.Applied == nil {
			// A crash may leave only the old install's pending receipt. Cleanup
			// must retain that recipe identity until it succeeds, so a failed
			// removal still requires replacement by the current declaration.
			intent = local.Pending.Intent
		} else if !declared && local.Applied != nil {
			intent = local.Applied.Intent
		}
		b := c.Binding
		b.Cleanup, b.ContextChanged, b.RefChanged, b.ImportRetained, b.MachineLocal, b.SharedSync = false, false, false, false, false, nil
		local.Pending = &receipt{Intent: intent, Store: s.storeIdentity(c.Target), Binding: b, Action: c.Action}
		if c.ompRemoval != nil {
			local.Pending.OMPRemovalVersion = c.ompRemoval.version
		}
		d.putLocal(c.Name, c.Target, local)
		if err := s.saveState(d); err != nil {
			return result, errors.Join(append(failures, err)...)
		}
		if err := d.checkIntent(s.ConfigPath); err != nil {
			return result, errors.Join(append(failures, err)...)
		}
		c.piRestores = restores
		if c.ompRemoval != nil && ompWritten[c.Target] {
			removal := *c.ompRemoval
			removal.rebase = true
			c.ompRemoval = &removal
		}
		applyErr := s.applyChange(ctx, c, &b)
		if applyErr == nil && view != nil && view.Resume {
			applyErr = s.applyHerdrLayoutView(ctx, d, view, &local)
		}
		if applyErr == nil && len(c.herdrLayoutCleanup) != 0 {
			for _, layout := range c.herdrLayoutCleanup {
				if !layout.Keep {
					applyErr = s.removeHerdrLayout(ctx, layout.herdrLayoutReceipt)
				} else if home, err := filepath.EvalSymlinks(herdrHome()); err == nil && layout.Home == home {
					// A copy kept because it changed loses only this mod's nodes. One
					// that can't be read or rewritten is kept as it is, as before.
					_, _ = stripHerdrLayout(home, layout.herdrLayoutReceipt)
				}
				if applyErr != nil {
					break
				}
			}
			if applyErr == nil {
				local.HerdrLayouts = nil
			}
		}
		if place := c.herdrPlacement; applyErr == nil && place != nil {
			if place.Remove {
				local.HerdrLayouts = slices.DeleteFunc(local.HerdrLayouts, func(r herdrLayoutReceipt) bool { return r.Placed })
			} else if place.On {
				stuck = herdrPlacementOn(&local)
			}
		}
		if s.agentOf(c.Target) == "omp" {
			ompWritten[c.Target] = true
		}
		if applyErr != nil {
			outcome.Status, outcome.Message = "failed", applyErr.Error()
			outcome.MessageKey, outcome.MessageArgs = ErrorKey(applyErr)
			failures = append(failures, applyErr)
			failed[key] = true
		} else {
			if herdrEnabledSync {
				clearHerdrLayoutSuspension(&local, view)
			}
			local.Pending = nil
			local.Legacy = nil
			b.Pending = ""
			outcome.Status, outcome.Message = "installed", "Native installation recorded. Reload the Agent and complete any required login or hook trust."
			if c.Action == "remove" || c.Action == "forget" {
				local.Applied = nil
				outcome.Status = "removed"
				outcome.Message = "Native plugin removed; shared marketplaces are retained."
			} else {
				if c.piRecordAfter {
					if err := s.recordPiEntry(ctx, c.Target, &b); err != nil {
						outcome.Message = "Installed, but its extension settings could not be recorded to restore on a later reinstall: " + err.Error()
					}
				}
				local.Applied = &receipt{Intent: intent, Store: s.storeIdentity(c.Target), Binding: b}
				if c.Action == "uninstall" {
					outcome.Status = "excluded"
					outcome.Message = "Removed from this target; plugin definition retained."
				}
				if c.Action == "import" {
					outcome.Status = "imported"
					outcome.Message = "Existing installation adopted without changing its enabled state."
				}
			}
			if s.agentOf(c.Target) == "herdr-app" {
				mod, launcher := s.herdrLayouts()
				switch {
				case c.Action == "remove" || c.Action == "uninstall" || c.Action == "forget":
					outcome.Message, outcome.MessageKey, outcome.MessageArgs = "Removed.", "plugins.outcome.herdrRemoved", nil
					if kept := c.MessageArgs["keep"]; kept != "" && len(c.herdrLayoutCleanup) != 0 {
						outcome.Message = "Kept edited or unverified Herdr layouts: " + kept + ". This mod's panel was taken out of the edited ones."
						outcome.MessageKey, outcome.MessageArgs = "plugins.note.herdrLayoutKeep", map[string]string{"keep": kept}
					}
				case b.Entry != "" && c.Action == "update":
					outcome.Message = "Updated " + b.ID + "; close and reopen it to use the updated version."
					outcome.MessageKey, outcome.MessageArgs = "plugins.outcome.herdrLauncherUpdated", map[string]string{"id": b.ID}
				case b.Entry != "":
					path := filepath.Join(launcher.root, b.ID, filepath.FromSlash(b.Entry))
					outcome.Message, outcome.MessageKey, outcome.MessageArgs = "Installed at "+path+".", "plugins.outcome.herdrLauncherInstalled", map[string]string{"path": path}
				default:
					path := filepath.Join(mod.root, b.ID)
					outcome.Message = "Installed in " + path + "; Herdr reloads the mod when files change. A mod with `place: none` needs a layout entry."
					outcome.MessageKey, outcome.MessageArgs = "plugins.outcome.herdrModInstalled", map[string]string{"path": path}
				}
			}
			if len(stuck) != 0 {
				outcome.Message, outcome.MessageKey = "Its panel could not be put back in the Herdr layout "+strings.Join(stuck, ", ")+" because the layout changed.", "plugins.note.herdrPlacementStuck"
				outcome.MessageArgs = map[string]string{"layout": strings.Join(stuck, ", ")}
			}
			if s.agentOf(c.Target) == "omp" && (c.Action == "remove" || c.Action == "forget" || c.Action == "uninstall") {
				outcome.Message, outcome.MessageKey = "Removed from this scope; shared cache, marketplaces and plugin settings were retained.", "plugins.outcome.ompRemoved"
			}
			d.putLocal(c.Name, c.Target, local)
			if err := s.saveState(d); err != nil {
				outcome.Status = "failed"
				outcome.Message = "Native operation completed, but recording its result failed; inspect status before retrying."
				outcome.MessageKey, outcome.MessageArgs = "plugins.outcome.recordFailedHelp", nil
				result.Results = append(result.Results, outcome)
				return result, errors.Join(append(failures, err)...)
			}
			if s.agentOf(c.Target) == "codex" && (c.Action == "install" || c.Action == "update") && slices.Contains(c.Binding.Components, "hooks") {
				outcome.Guidance = true
				outcome.Message, outcome.MessageKey = codexHookReviewOutcomeMessage, codexHookReviewOutcomeKey
			}
		}
		result.Results = append(result.Results, outcome)
	}
	// This also persists verified migration receipts on an otherwise unchanged sync.
	if d.hasLocalState() || d.stateRaw != nil {
		if err := s.saveState(d); err != nil {
			return result, errors.Join(append(failures, err)...)
		}
	}
	if p.HerdrNote != "" && len(failures) == 0 {
		// Herdr was asked to show the panel and could not: the files went in without it.
		result.Results = append(result.Results, Outcome{Name: p.Changes[0].Name, Target: "herdr-app", Status: "skipped", Message: p.HerdrNote, MessageKey: p.HerdrNoteKey, MessageArgs: p.HerdrNoteArgs})
	}
	if p.HerdrPanel != nil && len(failures) == 0 {
		outcome := Outcome{Name: p.HerdrPanel.Name, Target: "herdr-app", Status: "installed", MessageArgs: map[string]string{"layout": p.HerdrPanel.Name}}
		outcome.Message, outcome.MessageKey = "Added the Skillshare panel to the Herdr layout "+p.HerdrPanel.Name+".", "plugins.outcome.herdrPanelShown"
		var err error
		if p.HerdrPanel.Mod == "" {
			layout, err = s.applyHerdrPanel(ctx, d, p.HerdrPanel)
			if err != nil && layout.placedValid() {
				err = errors.Join(err, s.takeHerdrPlacement(ctx, d, p.Changes[0].Name, layout, true))
			}
		} else {
			outcome.Message, outcome.MessageKey = "Added the mod panel to the Herdr layout "+p.HerdrPanel.Name+".", "plugins.outcome.herdrDockShown"
		}
		if err == nil {
			name := p.Changes[0].Name // Placement previews select exactly one mod and one target.
			local := d.state.Bindings[name]["herdr-app"]
			// Placing a paused mod again replaces its paused placement there,
			// keeping the clone it owns.
			local.HerdrLayouts = slices.DeleteFunc(local.HerdrLayouts, func(old herdrLayoutReceipt) bool {
				if !old.Placed || !old.Suspended || old.Home != layout.Home || old.Name != layout.Name || old.DockMod != layout.DockMod {
					return false
				}
				if layout.From == "" {
					layout.From, layout.Base, layout.Clicks = old.From, old.Base, old.Clicks
				}
				return true
			})
			local.HerdrLayouts = append(local.HerdrLayouts, layout)
			d.putLocal(name, "herdr-app", local)
			err = s.saveState(d)
			if err == nil {
				layout = herdrLayoutReceipt{} // The recorded copy now belongs to the installation.
			}
		}
		if err != nil {
			outcome.Status, outcome.Message = "failed", err.Error()
			outcome.MessageKey, outcome.MessageArgs = ErrorKey(err)
			failures = append(failures, err)
		}
		result.Results = append(result.Results, outcome)
	}
	return result, errors.Join(failures...)
}
