package main

import (
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/install"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/ui"
	"skillshare/internal/update"
)

// setUpCLISkills offers a source to the selected skills that a CLI on this
// machine provides but that have no record, asking once per CLI. The update
// that follows then treats them like any other skill. It reports whether the
// install records changed. A CLI that fails goes to uc.setUpErr, its names leave
// uc.opts, and the rest still update.
func setUpCLISkills(uc *updateContext, store *install.MetadataStore, walk sourcewalk.Options) (changed bool, warnings []string, err error) {
	found, err := update.FindCLISkills(uc.sourcePath, store, walk)
	if err != nil {
		return false, nil, nil // the update reports an unreadable source itself
	}
	var order []string
	groups := map[string][]update.CLISkill{}
	for _, skill := range found {
		if !uc.opts.selects(skill.Path) {
			continue
		}
		id := skill.Provider.ID
		if len(groups[id]) == 0 {
			order = append(order, id)
		}
		groups[id] = append(groups[id], skill)
	}
	ask := !uc.opts.jsonOutput && canAsk()
	failed := map[string]bool{} // skills by path
	for _, id := range order {
		skills := groups[id]
		provider := skills[0].Provider
		names := make([]string, len(skills))
		for i, skill := range skills {
			names[i] = skill.Path
		}
		list := strings.Join(names, ", ")
		if uc.opts.dryRun || !ask {
			warnings = append(warnings, fmt.Sprintf("%s: provided by %s, but not set up to update; run 'skillshare update %s' in a terminal to set it up", list, provider.Label, suggestedName(uc.sourcePath, names[0], uc.follow)))
			continue
		}
		label, from := "Command", provider.Command
		if provider.Repo != "" {
			label, from = "Source", "github.com/"+provider.Repo
		}
		fmt.Println()
		width := ui.RowWidth("Skills", label)
		ui.Row(ui.MarkNone, "Skills", list, width)
		ui.Row(ui.MarkNone, label, from, width)
		if provider.Command != "" {
			ui.Note("The command runs on this computer with a temporary home folder.")
		}
		ok, err := askConfirm(fmt.Sprintf("%s provides these. Replace your copy and keep it updated? The current copy goes to the trash.", provider.Label), false)
		if errors.Is(err, ui.ErrCancelled) || err == nil && !ok {
			ui.Cancelled("changed")
			continue
		}
		if err != nil {
			return changed, warnings, err
		}
		opts := uc.makeInstallOpts()
		opts.Reinstall, opts.UpdateAll = false, false
		if provider.Command != "" {
			if err := opts.Commands.Approve(provider.Command); err != nil {
				return changed, warnings, err
			}
		}
		for _, skill := range skills {
			spinner := ui.StartSpinner("Updating " + skill.Path + "...")
			result, err := update.ReplaceSkill(skill.Path, skill.Source(), skillTrashDir(uc.projectRoot), opts)
			spinner.Stop()
			if err != nil {
				printUpdateRow(ui.MarkFail, skill.Path, err.Error(), 0)
				printCommandFailed(skill.Path, skill.Source(), err)
				uc.setUpErr = errors.Join(uc.setUpErr, fmt.Errorf("could not set up %s: %w", skill.Path, err))
				failed[skill.Path] = true
				if asCommandError(err) != nil {
					for _, other := range skills { // they come from the same run
						failed[other.Path] = true
					}
					break
				}
				continue
			}
			changed = true
			printUpdateRow(ui.MarkOK, skill.Path, "now updates from "+provider.Label, 0)
			renderInstallWarningsWithResult("", result.Warnings, uc.opts.auditVerbose, result)
		}
	}
	if changed && uc.reconcile != nil {
		err = uc.reconcile()
	}
	uc.opts.names = slices.DeleteFunc(uc.opts.names, func(typed string) bool {
		for rel := range failed {
			if namesSkill(typed, rel) {
				return true
			}
		}
		return false
	})
	if err == nil && !uc.opts.all && len(uc.opts.names) == 0 && len(uc.opts.groups) == 0 {
		err = uc.setUpErr // nothing else was asked for
	}
	return changed, warnings, err
}

// namesSkill reports whether typed is the skill at rel, by path or by folder
// name. ./name is only the one at the top of the source.
func namesSkill(typed, rel string) bool {
	name, atRoot := install.ExplicitRootName(typed)
	return name == rel || !atRoot && name == path.Base(rel)
}

// selects reports whether the command line names the skill at rel.
func (o *updateOptions) selects(rel string) bool {
	if o.all {
		return true
	}
	for _, name := range o.names {
		if namesSkill(name, rel) {
			return true
		}
		name, atRoot := install.ExplicitRootName(name)
		if strings.HasPrefix(rel, name+"/") || !atRoot && isGlobPattern(name) && matchGlob(name, path.Base(rel)) {
			return true
		}
	}
	for _, group := range o.groups {
		if strings.HasPrefix(rel, strings.TrimSuffix(filepath.ToSlash(group), "/")+"/") {
			return true
		}
	}
	return false
}
