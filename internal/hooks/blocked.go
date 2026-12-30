package hooks

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

// AddBlocked appends rule to hooks.blocked. The next sync takes the hooks it names out
// of the Agents' files.
func (s *Service) AddBlocked(rule External) error { return s.editRules("blocked", rule, addRule) }

// RemoveBlocked takes rule out of hooks.blocked. Hooks it already took out stay out;
// their backups can put them back.
func (s *Service) RemoveBlocked(rule External) error {
	return s.editRules("blocked", rule, removeRule)
}

// draftRule applies a mutation that blocks or unblocks rules.
func (s *Source) draftRule(m Mutation) error {
	if len(m.Block) > 0 && len(m.Unblock) > 0 || m.Name != "" || m.Project != "" || m.Entry != nil || m.Remove || m.Replace || m.Adopt || m.Unmanage || m.AdoptSource != "" || len(m.ReplaceNames) > 0 {
		return errors.New("a blocked rule is changed on its own")
	}
	section, err := s.section()
	if err != nil {
		return err
	}
	rules, edit := m.Block, addRule
	if len(m.Unblock) > 0 {
		rules, edit = m.Unblock, removeRule
	}
	for _, rule := range rules {
		changed, err := edit(section, "blocked", rule)
		if err != nil {
			return err
		}
		s.touchedRules = s.touchedRules || changed
	}
	s.Blocked, err = decodeExternal(field(section, "blocked"), "hooks.blocked")
	return err
}

// blocking is the first rule that names every handler of an element no config owns.
func blocking(rules []External, item any) *External {
	for i := range rules {
		if (externalRules{rules[i]}).element(item) {
			return &rules[i]
		}
	}
	return nil
}

func (rule External) label() string { return rule.Command + rule.File }

const (
	blockedMessage = "blocked by hooks.blocked"
	// Sync never writes through a link or deletes a folder, so these stay until the user acts.
	blockedLinkMessage   = "blocked by hooks.blocked, but reached through a link; remove it from the linked file yourself"
	blockedFolderMessage = "blocked by hooks.blocked, but it is a folder; remove it yourself"
	// Files an Agent also reads hooks from that sync never edits, such as Codex's config.toml.
	blockedReadOnlyMessage = "blocked by hooks.blocked, but Skillshare does not edit this file; remove it there yourself"
)

func (pl *planner) noteBlocked(target, path, root, name string, rule *External, action, message string) string {
	// No hook name holds a NUL, so a rule never shares a row with a hook.
	key := changeKey(target, path, root, "\x00"+name+rule.label())
	if pl.changes[key] == nil {
		pl.changes[key] = &Change{Target: target, Path: path, Name: name, Root: root, Action: action, Message: message, Blocked: rule}
		pl.order = append(pl.order, key)
	}
	return key
}

// blockingHandler is the first rule that names one handler of an element.
func blockingHandler(rules []External, h map[string]any) *External {
	return blocking(rules, map[string]any{"hooks": []any{h}})
}

// unblocked is item without the handlers blocked rules name, nil when none is left, and
// the first rule that named one, nil when item stays whole.
func unblocked(rules []External, item any) (any, *External) {
	var first *External
	handlers := hookHandlers(item)
	left := withoutHandlers(item, func(n int) bool {
		rule := blockingHandler(rules, handlers[n])
		if first == nil {
			first = rule
		}
		return rule != nil
	})
	return left, first
}

// unblockedEvents is unblocked for an event map, such as an Antigravity block or a
// Copilot hooks file.
func unblockedEvents(rules []External, events map[string]any) (map[string]any, *External) {
	var first *External
	out := map[string]any{}
	for _, event := range sortedKeys(events) {
		items, ok := events[event].([]any)
		if !ok {
			out[event] = events[event]
			continue
		}
		var kept []any
		for _, item := range items {
			left, rule := unblocked(rules, item)
			if first == nil {
				first = rule
			}
			if left != nil {
				kept = append(kept, left)
			}
		}
		if len(kept) > 0 {
			out[event] = kept
		}
	}
	return out, first
}

// noteCommands records on a change what the blocked handlers of an event map run.
func (pl *planner) noteCommands(key string, events map[string]any) {
	for _, event := range sortedKeys(events) {
		items, _ := events[event].([]any)
		for _, item := range items {
			for _, h := range hookHandlers(item) {
				if blockingHandler(pl.source.Blocked, h) == nil {
					continue
				}
				if pl.commands[key] == nil {
					pl.events[key], pl.commands[key] = map[string]string{}, map[string][]string{}
				}
				if pl.changes[key].Action == "remove" {
					pl.events[key][event] = "removed"
				}
				pl.commands[key][event] = append(pl.commands[key][event], handlerCommands(h)...)
			}
		}
	}
}

// blockShared takes the handlers a blocked rule names out of a shared hooks file. An
// element any config owns stays, and a group keeps the other commands it runs.
func (pl *planner) blockShared(f *filePlan, doc *nativeDoc, taken map[string]map[int]string) {
	for _, event := range sortedKeys(doc.events) {
		for i, item := range doc.events[event] {
			if taken[event][i] != "" || slices.ContainsFunc(f.ops, func(op elementOp) bool { return op.Event == event && op.Index == i }) {
				continue
			}
			op := elementOp{Event: event, Index: i, Before: item}
			events := map[string]any{event: []any{item}}
			var rule *External
			if block, _ := item.(map[string]any); f.agent == "antigravity" {
				// A block is named after its hook and holds its own event map.
				events = blockEvents(block)
				var left map[string]any
				if left, rule = unblockedEvents(pl.source.Blocked, events); len(left) > 0 {
					if enabled, ok := block["enabled"]; ok {
						left["enabled"] = enabled
					}
					op.Value = left
				}
			} else {
				op.Value, rule = unblocked(pl.source.Blocked, item)
			}
			if rule == nil {
				continue
			}
			f.ops = append(f.ops, op)
			pl.noteCommands(pl.noteBlocked(f.target, f.path, f.root, rule.label(), rule, "remove", blockedMessage), events)
		}
	}
}

// blockedFiles plans deleting the hook files a blocked rule names, and adds the shared
// files that hold a blocked hook to the ones this plan reads. Sources Skillshare never
// edits, folders and links are reported and stay.
func (pl *planner) blockedFiles(d *desired, state ledger) ([]*filePlan, error) {
	if len(pl.source.Blocked) == 0 {
		return nil, nil
	}
	var out []*filePlan
	add := func(s *Service, root string) error {
		for _, src := range s.nativeSources(state) {
			base, err := pl.s.base(src.target, root)
			if err != nil {
				return err
			}
			if !src.native {
				pl.noteReadOnly(src, root)
				continue
			}
			if src.doc != nil {
				if _, planned := d.targets[src.path]; planned {
					continue
				}
				if rule := blockedIn(pl.source.Blocked, src.doc.events); rule != nil && checkPath(base, src.path) != nil {
					pl.noteCommands(pl.noteBlocked(src.target, src.path, root, rule.label(), rule, "inactive", blockedLinkMessage), anyEvents(src.doc.events))
				} else if rule != nil {
					d.targets[src.path], d.roots[src.path] = src.target, root
				}
				continue
			}
			for _, name := range src.names {
				path := filepath.Join(src.path, name)
				rule := pl.blocksFile(src.agent, path)
				var before, left map[string]any
				if rule == nil && src.agent == "copilot" {
					// A linked file runs like any other; it is reported below and never written.
					if real, err := filepath.EvalSymlinks(path); err == nil {
						if data, _, _, err := safeRead(real); err == nil {
							before, _ = copilotHooks(name, data)
						}
					}
					left, rule = unblockedEvents(pl.source.Blocked, before)
				}
				if rule == nil {
					continue
				}
				if _, planned := d.files[path]; planned {
					continue
				}
				if checkPath(base, path) != nil {
					pl.noteCommands(pl.noteBlocked(src.target, path, root, name, rule, "inactive", blockedLinkMessage), before)
					continue
				}
				if info, err := os.Lstat(path); err != nil || !info.Mode().IsRegular() {
					pl.noteBlocked(src.target, path, root, name, rule, "inactive", blockedFolderMessage)
					continue
				}
				if len(left) > 0 {
					f, err := pl.s.copilotEdit(src.target, root, src.path, NativeEdit{Source: name, Before: before, After: left}, state)
					if err != nil {
						return err
					}
					out = append(out, f)
					pl.noteCommands(pl.noteBlocked(src.target, path, root, name, rule, "remove", blockedMessage), before)
					continue
				}
				data, _, mode, err := safeRead(path)
				if err != nil {
					return err
				}
				out = append(out, &filePlan{path: path, target: src.target, agent: src.agent, root: root, base: base, kind: kindFile, before: data, exists: true, mode: mode, section: digest(data), remove: true})
				pl.noteBlocked(src.target, path, root, name, rule, "remove", blockedMessage)
			}
		}
		return nil
	}
	if err := add(pl.s, ""); err != nil {
		return nil, err
	}
	for _, root := range sortedKeys(pl.source.Projects) {
		if ownConfig(root) || d.missing[root] {
			continue
		}
		if err := add(pl.s.scoped(root), root); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// blockedIn is the first rule that names a hook in a file's elements.
func blockedIn(rules []External, events map[string][]any) *External {
	for _, event := range sortedKeys(events) {
		for _, item := range events[event] {
			if _, rule := unblocked(rules, item); rule != nil {
				return rule
			}
		}
	}
	return nil
}

// noteReadOnly reports the blocked hooks of a source sync never edits.
func (pl *planner) noteReadOnly(src nativeSource, root string) {
	events := src.inline
	if src.doc != nil {
		events = src.doc.events
	}
	if rule := blockedIn(pl.source.Blocked, events); rule != nil {
		pl.noteCommands(pl.noteBlocked(src.target, src.path, root, rule.label(), rule, "inactive", blockedReadOnlyMessage), anyEvents(events))
	}
	for _, name := range src.names {
		path := filepath.Join(src.path, name)
		if rule := pl.blocksFile(src.agent, path); rule != nil {
			pl.noteBlocked(src.target, path, root, name, rule, "inactive", blockedReadOnlyMessage)
		}
	}
}

// MatchBlocked lists, for each rule, what a sync would do about it alone: the hooks it
// takes out, and with a Reason those it leaves.
func (s *Service) MatchBlocked(rules []External) ([][]Unmanaged, error) {
	s = s.memoProbe()
	out := make([][]Unmanaged, len(rules))
	for i, rule := range rules {
		if err := rule.check(fmt.Sprintf("rules[%d]", i)); err != nil {
			return nil, err
		}
		// Entries sync refuses stay out of the plan; they say nothing about what the rule names.
		source, err := s.readSource()
		if err != nil {
			return nil, err
		}
		source.Blocked = []External{rule}
		plan, err := s.previewSource(source, nil, nil)
		if err != nil {
			return nil, err
		}
		out[i] = []Unmanaged{}
		for _, c := range plan.Changes {
			if c.Blocked == nil {
				continue
			}
			u := Unmanaged{Project: c.Root, Target: c.Target, Path: c.Path, Names: sortedKeys(c.Commands), Commands: c.Commands}
			if len(u.Names) == 0 {
				u.Names = []string{c.Name}
			}
			if c.Action != "remove" {
				u.Reason = c.Message
			}
			out[i] = append(out[i], u)
		}
	}
	return out, nil
}

func (pl *planner) blocksFile(agent, path string) *External {
	for i := range pl.source.Blocked {
		rule := externalRules{pl.source.Blocked[i]}
		if rule.file(filepath.Base(path)) || agent == "copilot" && rule.copilotFile(path) {
			return &pl.source.Blocked[i]
		}
	}
	return nil
}

func anyEvents(events map[string][]any) map[string]any {
	out := make(map[string]any, len(events))
	for event, items := range events {
		out[event] = items
	}
	return out
}
