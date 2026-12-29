package config

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/gitenv"
	"skillshare/internal/install"
	"skillshare/internal/projectdir"
	"skillshare/internal/utils"
)

// A project shares an installed skill in one of two ways: config.yaml declares
// it and `install -p` fetches it, with its files ignored by Git, or its files
// are committed like those of a skill written by hand. The first needs a
// config.yaml that teammates get and a source that they can reach.

// ProjectConfigIsLocal reports whether config.yaml stays on this machine, as
// `init -p --config local` sets up.
func ProjectConfigIsLocal(projectRoot string) bool {
	local, err := install.GitignoreContains(filepath.Join(projectdir.Resolve(projectRoot), ".gitignore"), projectdir.ConfigFileName)
	return err == nil && local
}

// installedFromThisMachine reports whether entry's source is an absolute path,
// which teammates are not known to have. A path written relative to the project
// or to the home folder is declared as written: it can work for them too.
func installedFromThisMachine(entry *install.MetadataEntry) bool {
	return entry.IsLocalSource() && filepath.IsAbs(entry.Source)
}

// canBeCommitted reports whether the files of the installed skill at skillPath
// can be committed: a link and a checkout with its own .git cannot.
func canBeCommitted(skillPath string) bool {
	return !install.IsGitRepo(skillPath) && !utils.IsSymlinkOrJunction(skillPath)
}

// SharingNotes tells how teammates get the skills in names, just installed into
// the project, when config.yaml does not bring them. commit lists the folders
// whose files have to be committed; warnings are the skills that teammates do
// not get as things stand.
func SharingNotes(projectRoot string, cfg *ProjectConfig, store *install.MetadataStore, sourcePath string, names []string) (commit, warnings []string) {
	configIsLocal := ProjectConfigIsLocal(projectRoot)
	committed := install.CommittedBelow(sourcePath)
	for _, name := range names {
		entry := store.GetByPath(name)
		if entry == nil || entry.Source == "" {
			continue
		}
		dir := filepath.Join(sourcePath, filepath.FromSlash(name))
		declared := slices.ContainsFunc(cfg.Skills, func(s SkillEntry) bool {
			return s.EffectiveKind() == "skill" && s.FullName() == name
		})
		switch {
		case declared && !configIsLocal && !installedFromThisMachine(entry):
			// install -p fetches it.
		case configIsLocal && entry.Tracked:
			warnings = append(warnings, name+" stays on this machine: config.yaml is not shared here, and a tracked repo cannot be committed. Install it without --track to share its skills.")
		case !canBeCommitted(dir):
			warnings = append(warnings, name+" stays on this machine: a folder with its own .git cannot be committed. To share it, install it from its repository URL.")
		case declared && !configIsLocal:
			warnings = append(warnings, fmt.Sprintf("config.yaml lists %s at a path of this machine, so teammates cannot install it. To share it, uninstall it, install it again and commit its files; teammates who edited their copy should save it before they pull.", name))
		default:
			path, ok := pathInProject(projectRoot, dir)
			if !ok {
				continue
			}
			if rule := gitIgnoreRule(dir); rule != "" && !committed(name) {
				warnings = append(warnings, fmt.Sprintf("Git ignores %s, so teammates do not get it. To share it, remove the rule at %s and commit its files; teammates who edited their copy should save it before they pull.", path, rule))
				continue
			}
			commit = append(commit, path)
		}
	}
	return commit, warnings
}

// CommitNote says which folders of SharingNotes to commit, or "" for none.
func CommitNote(commit []string) string {
	if len(commit) == 0 {
		return ""
	}
	return "Teammates get the files from Git, so commit " + strings.Join(commit, ", ")
}

// pathInProject returns where dir really is, relative to the project: Git does
// not take a path below a link. ok is false for a folder outside the project.
func pathInProject(projectRoot, dir string) (path string, ok bool) {
	root, err := filepath.EvalSymlinks(projectRoot)
	if err != nil {
		return "", false
	}
	if dir, err = filepath.EvalSymlinks(dir); err != nil {
		return "", false
	}
	rel, err := filepath.Rel(root, dir)
	return filepath.ToSlash(rel), err == nil && filepath.IsLocal(rel)
}

// gitIgnoreRule returns "file:line" of the rule that makes Git ignore dir, or ""
// when Git does not ignore it or cannot say, as outside a repository.
func gitIgnoreRule(dir string) string {
	dir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return ""
	}
	parent := filepath.Dir(dir)
	check := gitenv.Command("-C", parent, "check-ignore", "-v", "-z", "--stdin") // -z needs --stdin
	check.Stdin = strings.NewReader(filepath.Base(dir) + "\x00")
	out, err := check.Output()
	fields := strings.Split(string(out), "\x00") // file, line, pattern, path
	if err != nil || len(fields) < 3 || strings.HasPrefix(fields[2], "!") {
		return ""
	}
	file := filepath.FromSlash(fields[0])
	if !filepath.IsAbs(file) {
		// Relative to the top of the repository, not to parent.
		top, err := gitenv.Command("-C", parent, "rev-parse", "--show-toplevel").Output()
		if err != nil {
			return ""
		}
		file = filepath.Join(strings.TrimSpace(string(top)), file)
	}
	return utils.FoldHomePath(file) + ":" + fields[1]
}
