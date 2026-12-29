package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"time"

	"skillshare/internal/config"
	"skillshare/internal/install"
	"skillshare/internal/projectdir"
	"skillshare/internal/trash"
	"skillshare/internal/ui"
)

func cmdUninstallProject(args []string, root string) error {
	start := time.Now()
	opts, showHelp, err := parseUninstallArgs(args)
	if showHelp {
		printUninstallHelp()
		return err
	}
	if err != nil {
		return err
	}

	// Auto-init and the gitignore backfill may print; runUninstallSkills
	// suppresses its own output.
	setupUI := newJSONUISuppressor(opts.jsonOutput)
	defer setupUI.Flush()
	fail := func(err error) error {
		if !opts.jsonOutput {
			return err
		}
		setupUI.Flush()
		return writeJSONError(err)
	}
	release, err := lockProjectChange(root, opts.dryRun, opts.jsonOutput)
	if err != nil {
		logUninstallOp(config.ProjectConfigPath(root), uninstallOpNames(args), 0, nil, opts.dryRun, true, start, err)
		return fail(err)
	}
	defer release()
	if err := ensureProjectConfigFor(root, opts.dryRun); err != nil {
		return fail(err)
	}

	projectCfg, loadErr := config.LoadProject(root)
	if loadErr != nil {
		return fail(fmt.Errorf("failed to load project config: %w", loadErr))
	}
	sourceDir := projectCfg.EffectiveSkillsSource(root)
	gitignoreDir, gitignorePrefix := config.ProjectGitignoreTarget(root, sourceDir)

	// Load centralized metadata store for display/reinstall hints.
	skillsStore, err := install.LoadMetadataWithMigration(sourceDir, "")
	if err != nil {
		return fail(err)
	}

	added := addUninstalledEntries(skillsStore, projectCfg, sourceDir, opts.skillNames)

	// Backward compat: ensure operational dirs are gitignored for projects created before v0.17.3.
	_ = ensureProjectGitignore(projectdir.Resolve(root), false)
	setupUI.Flush()

	targetNames := make([]string, len(projectCfg.Targets))
	for i, t := range projectCfg.Targets {
		targetNames[i] = t.Name
	}
	sort.Strings(targetNames)
	mode := &uninstallMode{
		parseOpts:           parseOptsFromProjectConfig(projectCfg),
		sourceDir:           sourceDir,
		walk:                projectSkillsWalk(root, projectCfg),
		sourceLabel:         ".skillshare/skills",
		trashDir:            trash.ProjectTrashDir(root),
		configPath:          config.ProjectConfigPath(root),
		store:               skillsStore,
		emptySourceErr:      "no skills found in project source",
		project:             true,
		added:               added,
		confirmSuffix:       " from the project",
		reinstallFlags:      " --project",
		targetNames:         targetNames,
		reportAfterFinalize: true,
		dryRunGitignore: func(*uninstallTarget) string {
			return "would update .skillshare/.gitignore"
		},
		gitignoreDir: gitignoreDir,
		gitignoreEntry: func(t *uninstallTarget) string {
			return gitignorePrefix + "/" + t.name
		},
		adoptMoved: func() error {
			return config.AdoptMovedProjectSkills(root, projectCfg, skillsStore, sourceDir)
		},
		afterRemove: func(targets []*uninstallTarget) {
			var removed, records []string
			for _, t := range targets {
				if t.declaration {
					records = append(records, t.name)
				} else {
					removed = append(removed, filepath.ToSlash(filepath.Clean(t.name)))
				}
			}
			if err := config.ForgetProjectSkills(root, projectCfg, removed, records); err != nil {
				ui.Warning("Failed to update the project config and %s: %v", install.LockFileName, err)
			}
		},
		preflight:      projectUninstallPreflight,
		bundleDeclared: bundleDeclaredForScope(root),
	}
	return runUninstallSkills(opts, mode, args, start)
}

// addUninstalledEntries records the config skills in names that were never
// installed here, as after a fresh clone, so that they can be uninstalled like
// one whose folder is gone. It returns their names.
func addUninstalledEntries(store *install.MetadataStore, cfg *config.ProjectConfig, sourceDir string, names []string) (added []string) {
	if _, err := os.Stat(sourceDir); err != nil {
		if _, err := os.Lstat(sourceDir); err == nil {
			return nil // a link to an unmounted drive, say, may still hold them
		}
	}
	for _, skill := range cfg.Skills {
		full := skill.FullName()
		if skill.EffectiveKind() != "skill" || skill.Name == "" || store.GetExact(full) != nil {
			continue
		}
		named := slices.ContainsFunc(names, func(name string) bool {
			return filepath.ToSlash(filepath.Clean(name)) == full || skill.Tracked && len(install.MatchTrackedRepos([]string{full}, name)) > 0
		})
		if !named {
			continue
		}
		if _, err := os.Lstat(filepath.Join(sourceDir, filepath.FromSlash(full))); !os.IsNotExist(err) {
			continue
		}
		group, _ := skill.EffectiveParts()
		store.Set(full, &install.MetadataEntry{Source: skill.Source, Tracked: skill.Tracked, Group: group, Branch: skill.Branch, NotInstalled: true})
		added = append(added, full)
	}
	return added
}
