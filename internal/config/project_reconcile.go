package config

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/gitenv"
	"skillshare/internal/install"
	"skillshare/internal/projectdir"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/utils"
)

// IgnoreProjectSkills adds a batch of installed skills, and the metadata file
// that now records them, to the project .gitignore. An interrupted install
// ends without the reconcile that would add the file. A skill that teammates
// get from its files stays visible, as in the reconcile.
func IgnoreProjectSkills(projectRoot, sourcePath string, names []string) error {
	dir, prefix := ProjectGitignoreTarget(projectRoot, sourcePath)
	if dir == "" {
		return nil
	}
	return install.UpdateGitIgnoreFiles(dir, projectSkillIgnoreEntries(projectRoot, sourcePath, prefix, names))
}

func projectSkillIgnoreEntries(projectRoot, sourcePath, prefix string, names []string) []string {
	configIsLocal := ProjectConfigIsLocal(projectRoot)
	entries := make([]string, 0, len(names)+1)
	for _, name := range names {
		if configIsLocal && canBeCommitted(projectRoot, filepath.Join(sourcePath, filepath.FromSlash(name))) {
			continue
		}
		entries = append(entries, prefix+"/"+name+"/")
	}
	return append(entries, prefix+"/"+install.MetadataFileName)
}

func projectSourceLinkGitignoreEntry(projectRoot, sourcePath, linkName string) (dir, rel string) {
	dir, prefix := ProjectGitignoreTarget(projectRoot, sourcePath)
	if dir == "" || linkName == "" {
		return "", ""
	}
	if prefix == "" {
		return dir, linkName
	}
	return dir, prefix + "/" + linkName
}

// IgnoreProjectSourceLink adds a first-level project source link to the
// project's managed .gitignore block (without a trailing slash, so Git ignores
// symlinks as well as directories). Returns the updated .gitignore path, or ""
// when sourcePath lies outside projectRoot.
func IgnoreProjectSourceLink(projectRoot, sourcePath, linkName string) (string, error) {
	dir, rel := projectSourceLinkGitignoreEntry(projectRoot, sourcePath, linkName)
	if dir == "" {
		return "", nil
	}
	if utils.IsSymlinkOrJunction(filepath.Join(dir, ".gitignore")) {
		return "", fmt.Errorf("refusing to edit a linked .gitignore")
	}
	if err := install.UpdateGitIgnoreLink(dir, rel); err != nil {
		return "", err
	}
	// A more specific .gitignore can override the managed rule. Exit 1
	// means Git sees the link. Projects outside Git only need the rule.
	check := gitenv.Command("check-ignore", "-q", "--", rel)
	check.Dir = dir
	if err := check.Run(); err != nil && check.ProcessState != nil && check.ProcessState.ExitCode() == 1 {
		if gitenv.IsTracked(dir, ":(literal)"+rel) {
			return "", fmt.Errorf("%q is already tracked by Git; untrack the link with git rm --cached before committing", rel)
		}
		return "", fmt.Errorf("Git does not ignore %q; check for conflicting .gitignore rules before committing", rel)
	}
	return filepath.Join(dir, ".gitignore"), nil
}

// UnignoreProjectSourceLink removes a first-level project source link from the
// project's managed .gitignore block, unless projectCfg still declares a skill
// or tracked repository at that exact path.
func UnignoreProjectSourceLink(projectRoot, sourcePath, linkName string, projectCfg *ProjectConfig) error {
	dir, rel := projectSourceLinkGitignoreEntry(projectRoot, sourcePath, linkName)
	if dir == "" {
		return nil
	}
	if projectCfg != nil && slices.ContainsFunc(projectCfg.Skills, func(s SkillEntry) bool {
		return s.EffectiveKind() == "skill" && s.FullName() == linkName
	}) {
		return nil
	}
	if utils.IsSymlinkOrJunction(filepath.Join(dir, ".gitignore")) {
		return fmt.Errorf("refusing to edit a linked .gitignore")
	}
	_, err := install.RemoveFromGitIgnore(dir, rel)
	return err
}

// ReconcileProjectSkills scans the project source directory recursively for
// remotely-installed skills (those with install metadata or tracked repos)
// and ensures they are present in the MetadataStore.
// It also updates the project directory's .gitignore for each tracked skill
// and for the skills and agents metadata files.
// A recorded skill that the config does not declare stays out of it, unless
// restored names it or a folder it is in: see ReconcileProjectInstall.
func ReconcileProjectSkills(projectRoot string, projectCfg *ProjectConfig, store *install.MetadataStore, sourcePath string, restored ...string) error {
	var named []string
	for _, name := range recordedPaths(store) {
		if slices.ContainsFunc(restored, func(r string) bool { return name == r || strings.HasPrefix(name, r+"/") }) {
			named = append(named, name)
		}
	}
	if err := reconcileProjectFull(projectRoot, projectCfg, store, named, nil, store, sourcePath, true); err != nil {
		return err
	}
	for _, r := range restored {
		if r == "" || r == "." || r == ".." || strings.ContainsAny(r, `/\`) {
			continue
		}
		if utils.IsSymlinkOrJunction(filepath.Join(sourcePath, r)) {
			if _, err := IgnoreProjectSourceLink(projectRoot, sourcePath, r); err != nil {
				return fmt.Errorf("cannot keep the restored link out of Git: %w", err)
			}
		}
	}
	return nil
}

// ReconcileProjectInstall is ReconcileProjectSkills for a command that just
// installed skills from a source the user named. before is the store as it was
// when the command started. A config entry whose skill the command installed
// from another source, branch or mode takes the new record, so teammates
// install what this machine has (#858). Every other entry keeps what the
// config declares: a teammate may have changed it since this copy was installed.
// Nor is a skill that was installed before and is not in the config declared
// again: a teammate may have moved or removed it (UndeclaredProjectSkills). The
// exception is named, the source-relative paths of the skills the user asked to
// install, also when they were there already.
func ReconcileProjectInstall(projectRoot string, projectCfg *ProjectConfig, before, store *install.MetadataStore, sourcePath string, named ...string) error {
	return reconcileProjectFull(projectRoot, projectCfg, before, named, nil, store, sourcePath, true)
}

func recordedPaths(store *install.MetadataStore) []string {
	names := store.List()
	for i, key := range names {
		names[i] = filepath.ToSlash(install.KeyToRelPath(key, store.Get(key)))
	}
	return names
}

// ReconcileProjectSkillsFrozen is ReconcileProjectSkills for `install
// --frozen`, which must leave config.yaml and the lockfile exactly as
// committed: a copy the config no longer declares is not declared again.
func ReconcileProjectSkillsFrozen(projectRoot string, projectCfg *ProjectConfig, store *install.MetadataStore, sourcePath string) error {
	return reconcileProjectFull(projectRoot, projectCfg, store, nil, nil, store, sourcePath, false)
}

// ReconcileProjectMove is ReconcileProjectSkills after a command moved skills:
// moved maps each old source-relative path to its new one, so the config
// entry of the old path goes, and one for the new path replaces it.
func ReconcileProjectMove(projectRoot string, projectCfg *ProjectConfig, store *install.MetadataStore, sourcePath string, moved map[string]string) error {
	var named []string
	if projectCfg != nil {
		for _, s := range projectCfg.Skills {
			if dest, ok := moved[s.FullName()]; ok {
				named = append(named, dest)
			}
		}
	}
	return reconcileProjectFull(projectRoot, projectCfg, store, named, moved, store, sourcePath, true)
}

func reconcileProjectFull(projectRoot string, projectCfg *ProjectConfig, before *install.MetadataStore, named []string, moved map[string]string, store *install.MetadataStore, sourcePath string, writeManifest bool) error {
	if err := reconcileProjectSkills(projectRoot, projectCfg, before, named, moved, store, sourcePath, true, writeManifest); err != nil {
		return err
	}
	agentsSource := filepath.Join(projectdir.Resolve(projectRoot), "agents")
	if projectCfg != nil {
		agentsSource = projectCfg.EffectiveAgentsSource(projectRoot)
	}
	return ignoreProjectMetadata(projectRoot, sourcePath, agentsSource)
}

// UndeclaredProjectSkills lists the skills in sourcePath that were installed from
// a source and that the config does not declare, such as one a teammate moved or
// removed. They stay on this machine until they are uninstalled. A skill from a
// folder of this machine, or one whose files Git tracks, needs no entry.
func UndeclaredProjectSkills(projectRoot string, cfg *ProjectConfig, store *install.MetadataStore, sourcePath string) []string {
	declared := map[string]bool{}
	for _, s := range cfg.Skills {
		declared[s.FullName()] = true
	}
	committed := CommittedInProject(projectRoot, sourcePath)
	var names []string
	for _, name := range recordedPaths(store) {
		entry := store.GetExact(name)
		if entry.Source == "" || entry.Kind == "agent" || entry.Bundle != "" || declared[name] || installedFromThisMachine(entry) {
			continue
		}
		if _, err := os.Stat(filepath.Join(sourcePath, filepath.FromSlash(name))); err == nil && !committed(name) {
			names = append(names, name)
		}
	}
	return names
}

// skillOrigin is what a config entry declares about an installed skill.
type skillOrigin struct {
	source  string
	tracked bool
	branch  string
}

// followInstalledSources points config entries at the records that changed
// since before. It reports whether the config changed.
func followInstalledSources(cfg *ProjectConfig, before, store *install.MetadataStore) bool {
	changed := false
	for i := range cfg.Skills {
		skill := &cfg.Skills[i]
		now := store.GetExact(skill.FullName())
		if skill.EffectiveKind() != "skill" || now == nil || now.Source == "" || now.Kind == "agent" {
			continue
		}
		if was := before.GetExact(skill.FullName()); was != nil && now.Source == was.Source && now.Tracked == was.Tracked && now.Branch == was.Branch {
			continue
		}
		installed := skillOrigin{now.Source, now.Tracked, now.Branch}
		declared := skillOrigin{skill.Source, skill.Tracked, skill.Branch}
		if installed == declared {
			continue // also when an older release wrote it with a login: teammates may rely on that
		}
		if installed.source = install.DeclaredSource(now.Source); installed == declared {
			continue
		}
		skill.Source, skill.Tracked, skill.Branch = installed.source, installed.tracked, installed.branch
		changed = true
	}
	return changed
}

// FollowRepairedSources points config entries at the records an update
// rewrote because their source did not parse back to what was installed
// (#862): teammates install from the config, and that source fails for them.
// before is the store from before the update. An entry that no longer
// declares the old record is left alone.
func FollowRepairedSources(projectRoot string, cfg *ProjectConfig, before, store *install.MetadataStore, opts install.ParseOptions) error {
	changed := false
	for i := range cfg.Skills {
		skill := &cfg.Skills[i]
		was, now := before.GetExact(skill.FullName()), store.GetExact(skill.FullName())
		if skill.EffectiveKind() != "skill" || was == nil || now == nil || !install.SameSource(skill.Source, was.Source) || now.Source == was.Source {
			continue
		}
		if install.RecordedSourceString(was, opts) == was.Source {
			continue
		}
		skill.Source = install.DeclaredSource(now.Source)
		changed = true
	}
	if !changed {
		return nil
	}
	if err := cfg.Save(projectRoot); err != nil {
		return fmt.Errorf("failed to save project config: %w", err)
	}
	return nil
}

// ForgetProjectSkills drops the config entries and lock pins of uninstalled
// skills, so a later `install -p`, here or on a teammate's machine, does not
// bring them back. A name in removed is a skill, or a group folder with every
// skill below it. A name in records had no folder and stands for itself alone.
func ForgetProjectSkills(projectRoot string, cfg *ProjectConfig, removed, records []string) error {
	gone := func(name string) bool {
		if slices.Contains(records, name) {
			return true
		}
		for _, r := range removed {
			if name == r || strings.HasPrefix(name, r+"/") {
				return true
			}
		}
		return false
	}
	declared := len(cfg.Skills)
	cfg.Skills = slices.DeleteFunc(cfg.Skills, func(s SkillEntry) bool {
		return s.EffectiveKind() == "skill" && gone(s.FullName())
	})
	if len(cfg.Skills) != declared {
		if err := cfg.Save(projectRoot); err != nil {
			return fmt.Errorf("failed to save project config: %w", err)
		}
	}
	dir := projectdir.Resolve(projectRoot)
	lock, err := install.LoadLock(dir)
	if err != nil {
		return err
	}
	maps.DeleteFunc(lock.Skills, func(name string, _ install.LockEntry) bool { return gone(name) })
	return lock.Save(dir)
}

// ReconcileProjectBundleIgnores updates only the rules affected by a plugin write.
func ReconcileProjectBundleIgnores(projectRoot, sourcePath string, owned, released []string) error {
	if projectRoot == "" {
		return nil
	}
	dir, prefix := ProjectGitignoreTarget(projectRoot, sourcePath)
	if dir == "" {
		return nil
	}
	// Ignoring a skill that the repository already holds would hide the files
	// a later update adds to it, so teammates would get an incomplete skill.
	owned = slices.DeleteFunc(slices.Clone(owned), CommittedInProject(projectRoot, sourcePath))
	stale := make([]string, len(released))
	for i, rel := range released {
		stale[i] = prefix + "/" + rel + "/"
	}
	wanted := projectSkillIgnoreEntries(projectRoot, sourcePath, prefix, owned)
	_, err := install.RemoveFromGitIgnoreBatch(dir, stale)
	if err == nil {
		err = install.UpdateGitIgnoreFiles(dir, wanted)
	}
	if err == nil {
		return nil
	}
	for i := range wanted {
		wanted[i] = install.GitignorePathPattern(wanted[i])
	}
	for i := range stale {
		stale[i] = install.GitignorePathPattern(stale[i])
	}
	cleanup := ""
	if len(stale) > 0 {
		cleanup = " Delete these lines if present, or Git will keep ignoring those folders: " + strings.Join(stale, ", ") + "."
	}
	return fmt.Errorf("could not update the ignore rules in %s: %w. Fix the problem with that file first.%s Then check that it has these lines, which keep installed files out of Git: %s. The next skillshare install, or plugin unpack of this plugin, in this project adds any that are missing",
		filepath.Join(dir, ".gitignore"), err, cleanup, strings.Join(wanted, ", "))
}

// ignoreProjectMetadata keeps each source's .metadata.json out of Git. It
// records this machine's installs (hashes, timestamps) for folders that are
// themselves ignored; teammates share config.yaml and skills.lock.json instead.
func ignoreProjectMetadata(projectRoot string, sourcePaths ...string) error {
	for _, sourcePath := range sourcePaths {
		if _, err := os.Stat(sourcePath); os.IsNotExist(err) {
			continue
		}
		gitignoreDir, prefix := ProjectGitignoreTarget(projectRoot, sourcePath)
		if gitignoreDir == "" {
			continue
		}
		if err := install.UpdateGitIgnoreFiles(gitignoreDir, []string{prefix + "/" + install.MetadataFileName}); err != nil {
			return fmt.Errorf("failed to update .gitignore: %w", err)
		}
	}
	return nil
}

// AdoptMovedProjectSkills follows hand-moved declared skills without pruning
// records or reconciling unrelated project entries.
func AdoptMovedProjectSkills(projectRoot string, projectCfg *ProjectConfig, store *install.MetadataStore, sourcePath string) error {
	return reconcileProjectSkills(projectRoot, projectCfg, nil, nil, nil, store, sourcePath, false, true)
}

// reconcileProjectSkills with a non-nil before also runs followInstalledSources,
// and declares a skill of before again only when it is in named.
// movedByCommand holds the old paths of skills the calling command moved.
func reconcileProjectSkills(projectRoot string, projectCfg *ProjectConfig, before *install.MetadataStore, named []string, movedByCommand map[string]string, store *install.MetadataStore, sourcePath string, prune, writeManifest bool) error {
	if _, err := os.Stat(sourcePath); os.IsNotExist(err) {
		return nil
	}
	if store.ClearInstalledMarks(sourcePath) {
		if err := store.Save(sourcePath); err != nil {
			return err
		}
	}
	if !prune && !anyRecordGone(sourcePath, store) {
		return nil
	}
	// The walk below can change the store, which may be the one passed as before.
	known := map[string]bool{}
	if before != nil {
		for _, name := range recordedPaths(before) {
			known[name] = true
		}
	}
	// First, so the walk below compares records with what the config now declares.
	configChanged := before != nil && projectCfg != nil && followInstalledSources(projectCfg, before, store)

	gitignoreDir, prefix := ProjectGitignoreTarget(projectRoot, sourcePath)

	var found []string
	onFound := func(fullPath string) { found = append(found, fullPath) }

	var walk sourcewalk.Options
	if projectCfg != nil {
		targets, _ := ResolveValidProjectTargets(projectRoot, projectCfg)
		walk = SkillsWalk(projectCfg.FollowSourceLinks, sourcePath, targets)
	}
	// The manifest, not the metadata, says what each skill installs; a record
	// it no longer declares that way must not follow a copy.
	declared := map[string]install.SkillEntryDTO{}
	if projectCfg != nil {
		for _, skill := range ProjectSkillEntries(projectCfg.Skills) {
			declared[skill.FullName()] = skill
		}
	}
	canMove := func(key string) bool {
		entry := store.Get(key)
		skill, ok := declared[filepath.ToSlash(install.KeyToRelPath(key, entry))]
		if !ok {
			return installedFromThisMachine(entry)
		}
		return entry.MatchesDeclaration(skill)
	}
	result, err := reconcileSkillsWalk(sourcePath, walk, store, onFound, canMove)
	if err != nil {
		return fmt.Errorf("failed to scan project skills: %w", err)
	}
	if !prune {
		// A stale record can trigger the walk without any skill having moved.
		if len(result.moved) == 0 {
			if result.changed {
				return store.Save(sourcePath)
			}
			return nil
		}
		found = slices.Collect(maps.Values(result.moved))
	}

	// Config entries go only for skills that were installed here and are now
	// gone or moved. An entry with no record is one this machine has not
	// installed yet (a fresh clone), and stays for `install -p`.
	gone := map[string]bool{}
	willBeDeclared := map[string]bool{} // new places of declared skills; the entry follows below
	for _, moves := range []map[string]string{movedByCommand, result.moved} {
		for old, dest := range moves {
			gone[old] = true
			if _, ok := declared[old]; ok {
				willBeDeclared[dest] = true
			}
		}
	}
	if prune && !result.incomplete {
		// A record the config no longer lists must not declare the skill again.
		keepNotInstalled(store, result.live, func(rel string) bool { _, ok := declared[rel]; return ok })
		keepBelowUnavailableFolders(sourcePath, store, result.live)
		for _, key := range store.List() {
			if !result.live[key] {
				gone[filepath.ToSlash(install.KeyToRelPath(key, store.Get(key)))] = true
			}
		}
		if pruneStaleEntries(store, result.live) {
			result.changed = true
		}
	}

	// Teammates get these skills from their files in Git, not from config.yaml.
	// An entry or ignore rule that is already there stays: once such a skill is
	// committed, a pull writes over the copy a teammate has installed.
	committed := CommittedInProject(projectRoot, sourcePath)
	sharedByFiles := func(name string) bool {
		entry := store.GetByPath(name)
		if _, ok := declared[name]; ok || willBeDeclared[name] || entry == nil || entry.Source == "" {
			return false
		}
		return canBeCommitted(projectRoot, filepath.Join(sourcePath, filepath.FromSlash(name))) &&
			(installedFromThisMachine(entry) || committed(name))
	}

	// A moved skill's old ignore rule would keep ignoring whatever lands there.
	if gitignoreDir != "" && len(result.moved) > 0 {
		ignored := map[string]string{}
		for old, dest := range result.moved {
			ignored[prefix+"/"+old] = prefix + "/" + dest
		}
		if err := install.MoveGitIgnoreEntries(gitignoreDir, ignored); err != nil {
			return fmt.Errorf("failed to update .gitignore: %w", err)
		}
	}

	if gitignoreDir != "" {
		configIsLocal := ProjectConfigIsLocal(projectRoot)
		var ignore []string
		for _, name := range found {
			if sharedByFiles(name) || configIsLocal && canBeCommitted(projectRoot, filepath.Join(sourcePath, filepath.FromSlash(name))) {
				continue
			}
			ignore = append(ignore, prefix+"/"+name)
		}
		if len(ignore) > 0 {
			if err := install.UpdateGitIgnoreBatch(gitignoreDir, ignore); err != nil {
				return fmt.Errorf("failed to update .gitignore: %w", err)
			}
		}
	}

	if result.changed {
		if err := store.Save(sourcePath); err != nil {
			return err
		}
	}

	if projectCfg != nil {
		if prune {
			wanted := slices.AppendSeq(slices.Clone(named), maps.Values(result.moved))
			undeclared := func(name string) bool {
				return known[name] && !slices.Contains(wanted, name) || sharedByFiles(name)
			}
			configChanged = reconcileProjectConfigSkills(projectCfg, store, gone, undeclared) || configChanged
		} else {
			kept := projectCfg.Skills[:0]
			for _, skill := range projectCfg.Skills {
				if dest, ok := result.moved[skill.FullName()]; ok {
					configChanged = true
					// Keep an existing destination declaration, as full reconcile does.
					if _, exists := declared[dest]; exists {
						continue
					}
					skill.Name = skillBaseName(dest)
					skill.Group = store.Get(dest).Group
				}
				kept = append(kept, skill)
			}
			projectCfg.Skills = kept
		}
	}
	if configChanged && writeManifest {
		if err := projectCfg.Save(projectRoot); err != nil {
			return fmt.Errorf("failed to save project config after reconcile: %w", err)
		}
	}

	if projectCfg != nil && writeManifest {
		// The pin must follow first, or WriteProjectLock pins the local commit.
		if len(result.moved) > 0 {
			if err := install.MoveLockPins(projectdir.Resolve(projectRoot), result.moved); err != nil {
				return fmt.Errorf("failed to write %s: %w", install.LockFileName, err)
			}
		}
		if prune {
			if err := writeProjectLock(projectRoot, projectCfg, store, sourcePath, nil, gone); err != nil {
				return fmt.Errorf("failed to write %s: %w", install.LockFileName, err)
			}
		}
	}

	return nil
}

// WriteProjectLock pins remote skills that have no pin yet and drops pins for
// skills that left the config. It never moves an existing pin: a copy that is
// merely behind (a teammate updated, this machine has not run `install -p`)
// must not drag the lockfile back. Moving a pin is TrackProjectLock's job.
// Agents have their own lockfile: see ProjectAgents.
func WriteProjectLock(projectRoot string, cfg *ProjectConfig, store *install.MetadataStore, sourcePath string) error {
	return writeProjectLock(projectRoot, cfg, store, sourcePath, nil, nil)
}

// TrackProjectLock snapshots the commit of every remote skill and returns a
// function to call once the command is done. Skills whose commit changed in
// between were moved by this command (update, forced reinstall), so their pins
// follow; every other pin stays as it is, and so does one that another command
// wrote in between. The returned function takes the config as it is by then: a
// skill missing from it loses its pin.
func TrackProjectLock(projectRoot string, cfg *ProjectConfig, sourcePath string) func(*ProjectConfig) error {
	before := &lockSnapshot{commits: projectSkillCommits(cfg, install.LoadMetadataOrNew(sourcePath), sourcePath)}
	if lock, err := install.LoadLock(projectdir.Resolve(projectRoot)); err == nil { // the write reports it
		before.pins = lock.Skills
	}
	return func(cfg *ProjectConfig) error {
		return writeProjectLock(projectRoot, cfg, install.LoadMetadataOrNew(sourcePath), sourcePath, before, nil)
	}
}

// lockSnapshot is what TrackProjectLock found when the command started.
type lockSnapshot struct {
	commits map[string]string // skill -> installed commit
	pins    map[string]install.LockEntry
}

func projectSkillCommits(cfg *ProjectConfig, store *install.MetadataStore, sourcePath string) map[string]string {
	commits := make(map[string]string, len(cfg.Skills))
	for _, s := range cfg.Skills {
		name := s.FullName()
		commits[name] = install.InstalledCommit(filepath.Join(sourcePath, filepath.FromSlash(name)), store.GetExact(name))
	}
	return commits
}

// writeProjectLock needs gone, the skills that left this machine, only with a
// local config, which cannot tell them from the skills of a teammate.
func writeProjectLock(projectRoot string, cfg *ProjectConfig, store *install.MetadataStore, sourcePath string, before *lockSnapshot, gone map[string]bool) error {
	dir := projectdir.Resolve(projectRoot)
	old, err := install.LoadLock(dir)
	if err != nil {
		return err
	}
	now := projectSkillCommits(cfg, store, sourcePath)
	lock := &install.Lock{Skills: map[string]install.LockEntry{}}
	if ProjectConfigIsLocal(projectRoot) {
		// The other pins belong to skills in a teammate's config.yaml.
		// ForgetProjectSkills drops the pin of one that is uninstalled.
		maps.Copy(lock.Skills, old.Skills)
		maps.DeleteFunc(lock.Skills, func(name string, _ install.LockEntry) bool { return gone[name] })
	}
	for _, s := range cfg.Skills {
		name := s.FullName()
		commit := now[name]
		prev, pinned := old.Skills[name]
		pinned = pinned && install.SameSource(prev.Source, s.Source)
		moved := before != nil && before.commits[name] != commit && before.pins[name] == prev
		// Keep the pin unless this command moved the skill. An unknown commit
		// (not installed here, or a source without one) never replaces a pin.
		if pinned && (!moved || commit == "") {
			prev.Source = s.Source // without a login that was taken out of the config
			lock.Skills[name] = prev
			continue
		}
		if commit == "" {
			delete(lock.Skills, name)
			continue
		}
		pin := install.LockEntry{Source: s.Source, Commit: commit}
		if entry := store.GetExact(name); entry != nil {
			pin.TreeHash = entry.TreeHash
		}
		lock.Skills[name] = pin
	}
	return lock.Save(dir)
}

// reconcileProjectConfigSkills syncs MetadataStore entries into ProjectConfig.Skills
// so the declarative skill list in config.yaml stays in sync with installed skills.
// gone holds the paths of skills that were removed or moved away; a skill that
// undeclared reports is not added.
// Returns true if ProjectConfig.Skills was modified.
func reconcileProjectConfigSkills(cfg *ProjectConfig, store *install.MetadataStore, gone map[string]bool, undeclared func(name string) bool) bool {
	existing := make(map[string]int, len(cfg.Skills))
	for i, s := range cfg.Skills {
		existing[s.FullName()] = i
	}

	changed := false

	// Add entries present in store but missing from config.
	for _, name := range store.List() {
		entry := store.Get(name)
		if entry == nil || entry.Source == "" {
			continue
		}
		// An unpacked plugin's skills are declared by its bundles: entry.
		if entry.Kind == "agent" || entry.Bundle != "" {
			continue
		}
		if _, ok := existing[name]; ok || undeclared(name) {
			continue
		}
		cfg.Skills = append(cfg.Skills, SkillEntry{
			Name:    skillBaseName(name),
			Source:  install.DeclaredSource(entry.Source),
			Tracked: entry.Tracked,
			Group:   entry.Group,
			Branch:  entry.Branch,
		})
		changed = true
	}

	// Drop the entries of skills that are gone, unless a record took the path.
	kept := len(cfg.Skills)
	cfg.Skills = slices.DeleteFunc(cfg.Skills, func(s SkillEntry) bool {
		return s.EffectiveKind() == "skill" && gone[s.FullName()] && !storeHasSource(store, s.FullName())
	})

	return changed || len(cfg.Skills) != kept
}

func skillBaseName(fullPath string) string {
	if idx := strings.LastIndex(fullPath, "/"); idx >= 0 {
		return fullPath[idx+1:]
	}
	return fullPath
}

func storeHasSource(store *install.MetadataStore, name string) bool {
	e := store.Get(name)
	return e != nil && e.Source != ""
}

// ProjectSkillEntries lists a project's config skills as install entries, the
// project counterpart of install.MetadataSkillEntries.
func ProjectSkillEntries(skills []SkillEntry) []install.SkillEntryDTO {
	dtos := make([]install.SkillEntryDTO, 0, len(skills))
	for _, s := range skills {
		dtos = append(dtos, install.SkillEntryDTO{Name: s.Name, Source: s.Source, Tracked: s.Tracked, Group: s.Group, Branch: s.Branch})
	}
	return dtos
}
