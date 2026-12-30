package config

import (
	"fmt"
	"path"
	"path/filepath"
	"regexp"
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

// localRepoURL matches a file:// URL of this machine, which on Windows may also
// be written with two slashes (file://C:/repo). file://server/share is not one.
var localRepoURL = regexp.MustCompile(`^file://(/|[A-Za-z]:)`)

// installedFromThisMachine reports whether entry's source is an absolute path,
// which teammates are not known to have. A path written relative to the project
// or to the home folder is declared as written: it can work for them too.
func installedFromThisMachine(entry *install.MetadataEntry) bool {
	return entry.IsLocalSource() && filepath.IsAbs(entry.Source)
}

// canBeCommitted reports whether the files of the installed skill at skillPath
// can be committed to the project: a checkout with its own .git and a folder
// that really lies outside the project cannot.
func canBeCommitted(projectRoot, skillPath string) bool {
	_, inProject := pathInProject(projectRoot, skillPath)
	return inProject && !install.IsGitRepo(skillPath)
}

// CommittedInProject is install.CommittedBelow for a source folder that may lie
// outside the project, in a repository that teammates do not get with it.
func CommittedInProject(projectRoot, sourcePath string) func(name string) bool {
	if _, ok := pathInProject(projectRoot, sourcePath); !ok {
		return func(string) bool { return false }
	}
	return install.CommittedBelow(sourcePath)
}

// SharingNotes tells how teammates get the skills in names, just installed into
// the project, when config.yaml does not bring them. commit lists the folders
// whose files have to be committed; warnings are the skills that teammates do
// not get as things stand.
func SharingNotes(projectRoot string, cfg *ProjectConfig, store *install.MetadataStore, sourcePath string, names []string) (commit, warnings []string) {
	configIsLocal := ProjectConfigIsLocal(projectRoot)
	for _, name := range names {
		entry := store.GetByPath(name)
		if entry == nil || entry.Source == "" {
			continue
		}
		dir := filepath.Join(sourcePath, filepath.FromSlash(name))
		path, inProject := pathInProject(projectRoot, dir)
		at := slices.IndexFunc(cfg.Skills, func(s SkillEntry) bool {
			return s.EffectiveKind() == "skill" && s.FullName() == name
		})
		declared := !configIsLocal && at >= 0
		switch {
		case declared && localRepoURL.MatchString(entry.Source):
			warnings = append(warnings, fmt.Sprintf("config.yaml lists %s at a path of this machine, so teammates cannot install it. To share it, uninstall it and install it from a URL they can reach.", name))
		case declared && !installedFromThisMachine(entry):
			// install -p fetches it.
			if cfg.Skills[at].Source != entry.Source && cfg.Skills[at].Source == install.DeclaredSource(entry.Source) {
				warnings = append(warnings, fmt.Sprintf("config.yaml leaves out the login in the URL of %s, so teammates need their own access to that repository.", name))
			}
		case configIsLocal && entry.Tracked:
			warnings = append(warnings, name+" stays on this machine: config.yaml is not shared here, and a tracked repo cannot be committed. To share its skills, uninstall it and install it without --track.")
		case !inProject:
			warnings = append(warnings, name+" stays on this machine: its folder is outside the project, so its files cannot be committed. To share it, keep the skills folder inside the project.")
		case !canBeCommitted(projectRoot, dir):
			warnings = append(warnings, name+" stays on this machine: a folder with its own .git cannot be committed. To share it, uninstall it, install it again and commit its files.")
		case declared:
			warnings = append(warnings, fmt.Sprintf("config.yaml lists %s at a path of this machine, so teammates cannot install it. To share it, uninstall it, install it again and commit its files; teammates who edited their copy should save it before they pull.", name))
		default:
			ignored, all, rule := ignoredByGit(dir)
			if all {
				warnings = append(warnings, fmt.Sprintf("Git ignores %s, so teammates do not get it. To share it, remove the rule at %s and commit its files; teammates who edited their copy should save it before they pull.", path, rule))
				continue
			}
			if len(ignored) > 0 {
				which := ignored[0]
				if len(ignored) > 1 {
					which = fmt.Sprintf("%s and %d more", which, len(ignored)-1)
				}
				warnings = append(warnings, fmt.Sprintf("Teammates do not get all of %s: Git ignores %s by the rule at %s. Remove the rule if the skill needs it.", path, which, rule))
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

// ignoredByGit lists the files below dir, relative to it, that Git ignores.
// all reports that none is left, and rule is the "file:line" that hides the
// first. Nothing is ignored when Git cannot say, as outside a repository.
func ignoredByGit(dir string) (ignored []string, all bool, rule string) {
	dir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return nil, false, ""
	}
	list := func(args ...string) []string {
		args = append([]string{"-C", dir, "ls-files", "-z", "--others", "--exclude-standard"}, args...)
		out, _ := gitenv.Command(args...).Output()
		return slices.DeleteFunc(strings.Split(string(out), "\x00"), func(file string) bool {
			return file == "" || utils.IsOSMetadataFile(path.Base(file))
		})
	}
	if ignored = list("--ignored"); len(ignored) == 0 {
		return nil, false, ""
	}
	check := gitenv.Command("-C", dir, "check-ignore", "-v", "-z", "--stdin") // -z needs --stdin
	check.Stdin = strings.NewReader("./" + ignored[0] + "\x00")               // Git reads a leading ":" as a pattern
	if out, err := check.Output(); err == nil {
		if fields := strings.Split(string(out), "\x00"); len(fields) > 1 { // file, line, pattern, path
			rule = ruleLocation(dir, fields[0]) + ":" + fields[1]
		}
	}
	return ignored, len(list("--cached")) == 0, rule
}

// ruleLocation shows the file of an ignore rule. Git names it relative to the
// top of the repository, not to dir.
func ruleLocation(dir, file string) string {
	file = filepath.FromSlash(file)
	if !filepath.IsAbs(file) {
		if top, err := gitenv.Command("-C", dir, "rev-parse", "--show-toplevel").Output(); err == nil {
			file = filepath.Join(strings.TrimSpace(string(top)), file)
		}
	}
	return utils.FoldHomePath(file)
}
