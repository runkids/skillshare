package main

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"skillshare/internal/plugin"
	"skillshare/internal/ui"
)

func pluginChoose(title string, items []checklistItemData, multiple bool, kinds ...string) ([]int, error) {
	kind := "plugin"
	if len(kinds) > 0 {
		kind = kinds[0]
	}
	selected, err := runChecklistTUI(checklistConfig{title: title, items: items, singleSelect: !multiple, itemName: kind})
	if err == nil && len(selected) == 0 {
		return nil, errMCPCancelled
	}
	return selected, err
}

func runPluginManager(s *plugin.Service) error {
	for {
		if err := executePlugin(s, pluginOptions{request: plugin.Request{Action: "list"}, noTUI: true}); err != nil {
			return err
		}
		actions := []string{"add", "import", "unimport", "inspect", "sync", "check", "update", "enable", "disable", "remove"}
		labels := []string{"Add a plugin", "Import an existing install", "Uninstall a local import", "Inspect a plugin", "Sync / retry pending operations", "Check for source updates", "Update a plugin", "Include a target in sync", "Exclude a target from sync", "Remove a plugin"}
		items := make([]checklistItemData, len(actions))
		for i, label := range labels {
			items[i] = checklistItemData{label: label}
		}
		selected, err := pluginChoose("Plugins · Esc to close", items, false, "action")
		if err != nil {
			return err
		}
		action := actions[selected[0]]
		if err := pluginWizard(s, pluginOptions{request: plugin.Request{Action: action, HerdrAuto: action == "add"}}); err != nil {
			if err == errMCPCancelled {
				continue
			}
			fmt.Println(err)
		}
	}
}

// pluginNpmTargets asks which Pi or Oh My Pi targets install an npm package. The package is
// downloaded when it is added, by Pi itself or by Skillshare for OMP, so there is nothing to
// choose from a source first.
func pluginNpmTargets(s *plugin.Service, r *plugin.Request) error {
	if len(r.Targets) > 0 {
		return nil
	}
	targets := []string{}
	items := []checklistItemData{}
	for _, definition := range s.TargetDefinitions() {
		if definition.Npm && slices.Contains(definition.Operations, "add") && (s.ProjectRoot == "" || definition.Project) {
			targets = append(targets, definition.Target)
			items = append(items, checklistItemData{label: definition.Label})
		}
	}
	if len(items) == 0 {
		return fmt.Errorf("no Pi or Oh My Pi target in this scope can install npm packages")
	}
	idx, err := runChecklistTUI(checklistConfig{title: "2/3 · Which targets should install this package?", items: items, itemName: "target"})
	if err != nil {
		return err
	}
	if len(idx) == 0 {
		return errMCPCancelled
	}
	for _, i := range idx {
		r.Targets = append(r.Targets, targets[i])
	}
	return nil
}

// pluginNotAddable says why the picker opens although --plugin was given.
func pluginNotAddable(name string, candidates []plugin.Candidate) string {
	for _, c := range candidates {
		if c.Name == name {
			return fmt.Sprintf("plugin %q cannot be added: %s", name, c.Problem)
		}
	}
	return fmt.Sprintf("plugin %q not found in source", name)
}

func pluginWizard(s *plugin.Service, o pluginOptions) error {
	return s.WithDiscoveryCache(func() error { return pluginWizardAction(s, o) })
}

func pluginWizardAction(s *plugin.Service, o pluginOptions) error {
	ctx := context.Background()
	r := o.request
	switch r.Action {
	case "add":
		if r.Source == "" {
			v, err := promptMCPText("1/3 · Paste a GitHub repository, local plugin directory, or npm:<package> for Pi or Oh My Pi", "")
			if err != nil {
				return err
			}
			r.Source = v
		}
		if strings.HasPrefix(r.Source, "npm:") {
			if err := pluginNpmTargets(s, &r); err != nil {
				return err
			}
			break
		}
		if err := s.ValidateTargets(r); err != nil {
			return err
		}
		d, err := s.Discover(ctx, r.Source, r.SourceRef, r.Entry)
		if err != nil {
			return err
		}
		candidates := []plugin.Candidate{}
		for _, c := range d.Candidates {
			if c.Problem == "" {
				candidates = append(candidates, c)
			}
		}
		if len(candidates) == 0 {
			return fmt.Errorf("no locally packaged plugins in this source; install external catalog entries with their native client and import them")
		}
		var chosen *plugin.Candidate
		for _, c := range candidates {
			if c.Name == r.Plugin {
				cc := c
				chosen = &cc
			}
		}
		if chosen == nil {
			if r.Plugin != "" {
				ui.Warning("%s", pluginNotAddable(r.Plugin, d.Candidates))
			}
			choices := candidates
			if len(r.Targets) > 0 {
				if choices = s.Addable(candidates, r.Targets); len(choices) == 0 {
					// The preview says why the chosen one is blocked.
					ui.Warning("%s", s.NoneAddable(r.Targets))
					choices = candidates
				}
			}
			items := []checklistItemData{}
			for _, c := range choices {
				desc := c.Description + " · " + strings.Join(c.Components, ", ")
				if folder := c.TargetInfo["claude"].GitSubdir; folder != nil {
					desc = folder.String()
				}
				items = append(items, checklistItemData{label: c.Name, desc: desc})
			}
			idx, err := pluginChoose("Choose a plugin", items, false)
			if err != nil {
				return err
			}
			chosen = &choices[idx[0]]
		}
		r.Plugin = chosen.Name
		if len(r.Targets) == 0 {
			items := []checklistItemData{}
			targets := []string{}
			for _, definition := range s.TargetDefinitions() {
				target := definition.Target
				if !slices.Contains(chosen.Targets, target) || !slices.Contains(definition.Operations, "add") {
					continue
				}
				if s.ProjectRoot != "" && !plugin.ProjectSupported(target) {
					continue
				}
				targets = append(targets, target)
				items = append(items, checklistItemData{label: definition.Label, desc: strings.Join(chosen.TargetInfo[target].Components, ", ")})
			}
			if len(items) == 0 {
				return fmt.Errorf("no compatible native clients in this scope")
			}
			// Confirming with nothing selected adds the plugin to Skillshare without installing it.
			idx, err := runChecklistTUI(checklistConfig{title: "2/3 · Which tools should receive this plugin? (none: add to Skillshare only)", items: items, itemName: "target"})
			if err != nil {
				return err
			}
			if idx == nil {
				return errMCPCancelled
			}
			for _, i := range idx {
				r.Targets = append(r.Targets, targets[i])
			}
		}
	case "import":
		inventory, err := s.Inventory(ctx)
		if err != nil {
			return err
		}
		type selection struct{ target, id, name string }
		choices := []selection{}
		items := []checklistItemData{}
		for _, h := range inventory.Hosts {
			supported := false
			for _, definition := range inventory.TargetDefinitions {
				if definition.Target == h.Target && slices.Contains(definition.Operations, "import") {
					supported = true
				}
			}
			if !supported || h.Error != "" {
				continue
			}
			if r.From != "" && r.From != h.Target {
				continue
			}
			for _, i := range h.Installed {
				if i.Filtered {
					continue
				}
				if r.Plugin != "" && r.Plugin != i.ID {
					continue
				}
				names := []string{r.Name}
				if r.Name == "" {
					for name, p := range inventory.Packages {
						if b, ok := p.Bindings[h.Target]; ok && b.ID == "" && !b.Cleanup {
							names = append(names, name)
						}
					}
					slices.Sort(names)
				}
				for _, name := range names {
					label := i.ID
					if name != "" {
						label = name + " ← " + i.ID
					}
					choices = append(choices, selection{h.Target, i.ID, name})
					items = append(items, checklistItemData{label: label, desc: h.Target + " · " + i.Version})
				}
			}
		}
		if len(items) == 0 {
			return fmt.Errorf("no native installations found in this scope; check that the client is installed and signed in")
		}
		idx, err := pluginChoose("Import without reinstalling", items, false)
		if err != nil {
			return err
		}
		r.From = choices[idx[0]].target
		r.Plugin = choices[idx[0]].id
		r.Name = choices[idx[0]].name
	default:
		if r.Name == "" && !r.All && r.Action != "sync" && r.Action != "check" {
			packages, err := s.BoundPackagesFor(ctx, r)
			if err != nil {
				return err
			}
			names := []string{}
			for name := range packages {
				names = append(names, name)
			}
			slices.Sort(names)
			if len(names) == 0 {
				return fmt.Errorf("no managed plugins; add or import one first")
			}
			items := make([]checklistItemData, len(names))
			for i, name := range names {
				items[i] = checklistItemData{label: name}
			}
			idx, err := pluginChoose("Choose a plugin", items, false)
			if err != nil {
				return err
			}
			r.Name = names[idx[0]]
		}
	}
	o.request = r
	if len(r.Targets) == 0 && !r.All && (r.Action == "enable" || r.Action == "disable" || r.Action == "update" || r.Action == "remove" || r.Action == "unimport") {
		var importedTargets []string
		if r.Action == "unimport" {
			var err error
			importedTargets, err = s.UnimportTargets(r.Name)
			if err != nil {
				return err
			}
		}
		packages, err := s.BoundPackagesFor(ctx, r)
		if err != nil {
			return err
		}
		targets := []string{}
		items := []checklistItemData{}
		definitions := s.TargetDefinitions()
		if r.Action == "remove" {
			for _, target := range slices.Sorted(maps.Keys(packages[r.Name].Bindings)) {
				if !slices.ContainsFunc(definitions, func(d plugin.TargetDefinition) bool { return d.Target == target }) {
					definitions = append(definitions, plugin.TargetDefinition{Target: target, Label: target + " (account removed)", Operations: []string{"remove"}})
				}
			}
		}
		for _, definition := range definitions {
			target := definition.Target
			action := r.Action
			if action == "unimport" {
				action = "remove"
			}
			if !slices.Contains(definition.Operations, action) {
				continue
			}
			if b, ok := packages[r.Name].Bindings[target]; ok {
				if r.Action == "unimport" && !slices.Contains(importedTargets, target) {
					continue
				}
				targets = append(targets, target)
				items = append(items, checklistItemData{label: definition.Label, desc: b.ID})
			}
		}
		if len(items) == 0 {
			return fmt.Errorf("no managed targets support %s; inspect plugin capabilities and use the native client", r.Action)
		}
		selected, err := pluginChoose("Which targets?", items, true, "target")
		if err != nil {
			return err
		}
		for _, i := range selected {
			r.Targets = append(r.Targets, targets[i])
		}
		o.request = r
	}
	o.noTUI = true
	if r.Action == "inspect" || r.Action == "check" {
		return executePlugin(s, o)
	}
	if r.Action == "sync" || r.Action == "update" {
		// The plan below lists each native install, and nothing applies until it is confirmed.
		r.AcceptNative = true
		o.request = r
	}
	p, err := s.Preview(ctx, r)
	if err != nil {
		return err
	}
	printPluginPlan(p)
	if p.Blocked {
		return fmt.Errorf("resolve blocked targets before continuing")
	}
	if len(p.Changes) == 0 {
		return nil
	}
	_, err = pluginChoose("3/3 · Apply these changes?", []checklistItemData{{label: "Apply", desc: "Use native plugin management; login and hook trust remain in each Agent"}}, false)
	if err != nil {
		return err
	}
	o.revision = p.Revision
	return executePlugin(s, o)
}
