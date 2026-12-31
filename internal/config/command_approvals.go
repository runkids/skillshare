package config

import (
	"slices"

	"skillshare/internal/clisource"
	"skillshare/internal/install"
)

// ForgetUnusedCommands withdraws this machine's approval of each command that
// no installed skill records any more, in sourceDir, the global source or a
// project the global config names. A project it does not name asks again, and
// so does a source that cannot be read. It only reads those sources.
func ForgetUnusedCommands(commands []string, sourceDir string) error {
	if len(commands) == 0 {
		return nil
	}
	sources := []string{sourceDir}
	if cfg, err := LoadReadOnly(); err == nil { // a project works without a global config
		sources = append(sources, cfg.EffectiveSkillsSource())
		for _, root := range cfg.ProjectRoots() {
			if project, err := LoadProject(root); err == nil {
				sources = append(sources, project.EffectiveSkillsSource(root))
			}
		}
	}
	unused := slices.Clone(commands)
	for _, source := range sources {
		if store, _, err := install.ReadMetadata(source); err == nil {
			used := store.Commands()
			unused = slices.DeleteFunc(unused, func(command string) bool { return slices.Contains(used, command) })
		}
	}
	return clisource.Forget(StateDir(), unused...)
}
