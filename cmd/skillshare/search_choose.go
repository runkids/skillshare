package main

import (
	"os"
	"path/filepath"
	"strings"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/search"
	"skillshare/internal/ui"
)

// askWhichSkills is a variable so tests can answer without a terminal.
var askWhichSkills = promptSkillSelection

// severalSkillsError is returned for a search result that names no skill while
// its source holds several, so the user has to choose. Whoever handles it cleans
// up the discovery.
type severalSkillsError struct{ discovery *install.DiscoveryResult }

func (e *severalSkillsError) Error() string {
	return "the source has " + plural(len(e.discovery.Skills), "skill")
}

// asksWhichSkills reports whether a result can lead to a question: it names no
// skill and stands for a whole repository or ZIP. A folder is one skill with
// everything in it, which update keeps too. A branch in a web URL can look like
// a folder when its name has a "/", so the remote is asked first.
func asksWhichSkills(source *install.Source, skill string) bool {
	if skill != "" {
		return false
	}
	_ = (&install.RemoteRefs{}).Resolve(source) // the install reports the error
	return !source.HasSubdir() && (source.IsGit() || source.Type == install.SourceTypeArchive)
}

// occupied reports whether the folder of a search result is taken. One skill
// chosen from the source earlier does not count: the others can still be added.
func occupied(result search.SearchResult, source *install.Source, skillsDir string) bool {
	if _, err := os.Stat(filepath.Join(skillsDir, result.Name)); err != nil {
		return false
	}
	if !asksWhichSkills(source, result.Skill) {
		return true
	}
	entry := install.LoadMetadataOrNew(skillsDir).GetExact(result.Name)
	if entry == nil {
		return true
	}
	if source.Type == install.SourceTypeArchive {
		// A ZIP has no repository URL; its record names the member after "#".
		zip, _, _ := strings.Cut(entry.Source, "#")
		from, _, _ := strings.Cut(source.Raw, "#")
		return zip != from
	}
	part := entry.Subdir != "" || entry.Layout == install.LayoutSkillFile
	return !part || entry.RepoURL != source.CloneURL
}

// installChosenSkills asks which skills of a search result's source to install,
// installs those and records them. projectRT is nil in global mode.
func installChosenSkills(discovery *install.DiscoveryResult, cfg *config.Config, projectRT *projectRuntime, opts install.InstallOptions, summary *installLogSummary) error {
	defer install.CleanupDiscovery(discovery)
	ui.StepDone("Source", sourceLabel(discovery.Source.Raw))
	ui.StepEnd("Found", plural(len(discovery.Skills), "skill"))
	for _, w := range discovery.Warnings {
		ui.Warning("%s", w)
	}

	opts.OnProgress = nil // it draws on a display that is gone
	batch, err := askAndInstallSkills(discovery.Skills, discovery, cfg, opts, summary)
	if batch == nil {
		return err
	}
	stopErr := err
	command, modeFlag := "skillshare install "+shellArg(discovery.Source.Raw), " -g"
	if projectRT != nil {
		modeFlag = " -p"
	}
	if len(batch.FailedSkills)+len(batch.SkippedSkills) > 0 {
		ui.Note("Options named above, such as -s or --force, belong to: " + command + modeFlag)
	}
	if n := len(discovery.Agents); n > 0 && stopErr == nil {
		ui.Note("The source also has " + plural(n, "agent") + ". To add: " + command + " --kind agent" + modeFlag)
	}
	err = firstError(stopErr, allSkillsFailedError(len(batch.InstalledSkills)+len(batch.SkippedSkills), batch.Failures))
	if projectRT != nil {
		named := summary.namedPaths("")
		if rErr := reconcileProjectInstalledSkills(projectRT, named...); rErr != nil {
			return firstError(err, rErr)
		}
		noteHowSkillsAreShared(projectRT, named)
		return err
	}
	store, _ := install.LoadMetadataWithMigration(cfg.EffectiveSkillsSource(), "")
	if store == nil {
		store = install.NewMetadataStore()
	}
	if rErr := config.ReconcileGlobalSkills(cfg, store); rErr != nil {
		ui.Warning("Failed to reconcile global skills config: %v", rErr)
	}
	return err
}
