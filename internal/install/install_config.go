package install

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"skillshare/internal/audit"
	"skillshare/internal/sourcefs"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/ui"
	"skillshare/internal/utils"
	"skillshare/internal/validate"
)

// Why an installed copy stays where it is although the lockfile moved on.
var (
	errLocalChanges = errors.New("local changes since install, not moved to the locked commit; use --force to replace them")
	errOwnCommits   = errors.New("local commits, not moved to the locked commit; use --force to replace them")
)

// ErrUnrecordedFolder is why a folder stays where it is although the lockfile
// pins a skill of that name: nothing says skillshare installed it.
var ErrUnrecordedFolder = errors.New("no install record for this folder, so it may be your own and was left alone; rename it to keep it, or replace it with 'skillshare install -p --force'")

// configSkillEntry pairs a SkillEntryDTO with its parsed Source.
type configSkillEntry struct {
	dto        SkillEntryDTO
	source     *Source
	relock     bool // already installed, but at another commit than the lockfile's
	restoreGit bool
	fresh      bool // takes the place of a folder that is not a copy of the skill
	// unrecorded: a folder without a record stands there. When it holds this very
	// skill, such as one an earlier run could not record, it gets its record.
	unrecorded bool
	pinned     bool // the lockfile pins a commit, so another folder is an error
}

// optsFor stages a relock like an update, so a blocked audit keeps the
// installed copy. A fresh install has nothing to update from.
func (e configSkillEntry) optsFor(opts InstallOptions) InstallOptions {
	if e.unrecorded {
		opts.Force, opts.Update = false, false
	} else if e.relock || e.fresh {
		opts.Force, opts.Update = true, e.relock
	}
	return opts
}

// IsUnrecordedFolder reports whether destPath holds something that no install
// record accounts for, so it can be hand-written (#1586). A tracked checkout
// needs no record to say which commit it is at.
func IsUnrecordedFolder(destPath string, entry *MetadataEntry, tracked bool) bool {
	if _, err := os.Stat(destPath); err != nil || entry != nil {
		return false
	}
	return !(tracked && IsGitRepo(destPath)) && !dirIsEmpty(destPath)
}

// configSkillGroup holds config skills sharing the same CloneURL.
// The group is cloned once; each skill is then installed from the local clone.
type configSkillGroup struct {
	cloneURL string
	skills   []configSkillEntry
}

// groupConfigSkillsByRepo partitions parsed config entries by CloneURL + Branch.
// Entries that share the same git repo AND branch (2+ skills with Subdir) are grouped
// for a single clone. Entries that cannot be grouped (local path, no subdir,
// or sole skill from a repo) are returned in the singles slice.
func groupConfigSkillsByRepo(entries []configSkillEntry) (groups []configSkillGroup, singles []configSkillEntry) {
	buckets := make(map[string]*configSkillGroup)
	var order []string

	for _, e := range entries {
		if !e.source.IsGit() || e.source.Subdir == "" || e.source.HasAmbiguousWebRef() {
			singles = append(singles, e)
			continue
		}
		// Include branch in key so same repo on different branches are not grouped together
		key := e.source.CloneURL
		if e.source.Branch != "" {
			key += "\t" + e.source.Branch
		}
		// Skills of one repo installed at different times are locked apart.
		key += "\t" + e.source.Commit
		if g, ok := buckets[key]; ok {
			g.skills = append(g.skills, e)
		} else {
			buckets[key] = &configSkillGroup{
				cloneURL: e.source.CloneURL,
				skills:   []configSkillEntry{e},
			}
			order = append(order, key)
		}
	}

	for _, key := range order {
		g := buckets[key]
		if len(g.skills) < 2 {
			singles = append(singles, g.skills[0])
		} else {
			groups = append(groups, *g)
		}
	}
	return groups, singles
}

// repoSourceForConfigGroup converts a subdir source into a repo-root source
// for whole-repo cloning. Similar to repoSourceForGroupedClone in search_batch.go.
func repoSourceForConfigGroup(src *Source) Source {
	repoSource := *src
	repoSource.Subdir = ""
	repoSource.Raw = repoSource.CloneURL

	if root, err := ParseSource(repoSource.CloneURL); err == nil {
		repoSource.Type = root.Type
		repoSource.Raw = root.Raw
		repoSource.Name = root.Name
	}

	return repoSource
}

// discoverConfigGroup fetches a group of skills from one repository with a
// single sparse clone naming every folder of the group, as the single-skill
// path does for one folder. Cloning the whole repository instead made two
// skills of a large repo far slower than installing each alone (#1386).
// Any sparse failure (unsupported git, links or submodules reaching outside
// the fetched folders) falls back to the whole-repo clone, so grouping never
// installs less than it did before. A missing folder is left to the
// single-skill install, which words the error.
func discoverConfigGroup(group configSkillGroup, onProgress ProgressCallback) (*DiscoveryResult, error) {
	repoSource := repoSourceForConfigGroup(group.skills[0].source)
	subdirs := make([]string, 0, len(group.skills))
	for _, e := range group.skills {
		subdirs = append(subdirs, e.source.Subdir)
	}
	if discovery, ok := discoverFolders(&repoSource, subdirs, nil, onProgress); ok {
		return discovery, nil
	}
	return DiscoverFromGitWithProgress(&repoSource, onProgress)
}

// matchDiscoveredSkillBySubdir finds a SkillInfo in the discovery result that
// matches the given subdir path.
func matchDiscoveredSkillBySubdir(discovery *DiscoveryResult, subdir string) (SkillInfo, bool) {
	for _, skill := range discovery.Skills {
		if skill.Path == subdir {
			return skill, true
		}
	}
	return SkillInfo{}, false
}

// MetadataSkillEntries lists the entries of a metadata store as config skills,
// sorted by key; it is the global-mode source of InstallContext.ConfigSkills.
// Skills an unpacked plugin bundle owns are left out: the bundle's update reinstalls them.
func MetadataSkillEntries(store *MetadataStore) []SkillEntryDTO {
	names := store.List() // sorted
	dtos := make([]SkillEntryDTO, 0, len(names))
	for _, name := range names {
		entry := store.Get(name)
		// A skill released from a local plugin has no source to install from.
		if entry == nil || entry.Bundle != "" || entry.Source == "" {
			continue
		}
		group, bareName := splitTrackedRelPath(filepath.ToSlash(KeyToRelPath(name, entry)))
		dtos = append(dtos, SkillEntryDTO{
			Name:    bareName,
			Source:  entry.Source,
			Tracked: entry.Tracked,
			Group:   group,
			Branch:  entry.Branch,
		})
	}
	return dtos
}

const MissingGitReason = "files are here, Git data (.git) is missing"

// CanRestoreGit excludes links and any existing .git, including dangling links.
func CanRestoreGit(dir string) bool {
	if !utils.IsTrackedRepoDir(filepath.Base(dir)) {
		return false
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || utils.IsLinkMode(dir, info.Mode()) {
		return false
	}
	_, err = os.Lstat(filepath.Join(dir, ".git"))
	return os.IsNotExist(err)
}

// MissingFromConfig returns the config skills InstallFromConfig would install:
// absent directories and tracked directories missing Git data.
func MissingFromConfig(ctx InstallContext) []SkillEntryDTO {
	sourcePath := ctx.SourcePath()
	var missing []SkillEntryDTO
	for _, skill := range ctx.ConfigSkills() {
		if _, bareName := skill.EffectiveParts(); strings.TrimSpace(bareName) == "" {
			continue
		}
		dir := filepath.Join(sourcePath, filepath.FromSlash(skill.FullName()))
		if _, err := os.Stat(dir); err != nil || skill.Tracked && skill.Source != "" && CanRestoreGit(dir) {
			missing = append(missing, skill)
		}
	}
	return missing
}

// maxPendingRecords bounds how many copied skills can wait for their records. A
// process that is killed leaves those unrecorded, and a rerun skips them.
const maxPendingRecords = 50

// InstallFromConfig iterates over the remote skills listed in the config
// (via ctx.ConfigSkills) and installs each one that is not already present.
// It handles both tracked repos and plain skills, delegates batch hooks
// to ctx.PostInstallSkills, and calls ctx.Reconcile when at least one skill
// was installed or found moved, so the moved skill's record follows it.
//
// The caller is responsible for UI chrome (logo, spinner, next-steps).
func InstallFromConfig(ctx InstallContext, opts InstallOptions) (ConfigInstallResult, error) {
	result := ConfigInstallResult{
		InstalledSkills: make([]string, 0),
		FailedSkills:    make([]string, 0),
		SkippedSkills:   make([]string, 0),
	}

	sourcePath := ctx.SourcePath()
	// A grouped entry installs to sourcePath/<group>/<name> without opts.Into, so
	// the skills root cannot be derived from the destination path.
	opts.SourceDir = sourcePath

	parseOpts := ParseOptions{
		GitLabHosts: ctx.GitLabHosts(),
		AzureHosts:  ctx.AzureHosts(),
		CNBHosts:    ctx.CNBHosts(),
		GiteaHosts:  ctx.GiteaHosts(),
	}
	opts.ParseOptions = parseOpts

	// ── Classify skills: tracked / plain (groupable vs singles) ──
	var tracked, plain []configSkillEntry

	// Reconcile, here or in a later command, takes a recorded skill without a
	// folder as removed. Mark those before anything is installed, so that a
	// process killed at any point leaves the rest listed.
	skills := ctx.ConfigSkills()
	handled := make(map[string]bool, len(skills)) // whether the user declined the skill
	for _, skill := range skills {
		handled[skill.FullName()] = false
	}
	if !opts.DryRun {
		if err := markNotInstalled(sourcePath, handled); err != nil {
			return result, err
		}
	}

	store := LoadMetadataOrNew(sourcePath)
	// A copy that came with the project from Git is the team's: it has no record
	// here, or one from before the last pull.
	skipCommitted := func(name string) bool {
		if opts.Committed == nil || !opts.Committed(name) {
			return false
		}
		result.Skipped++
		result.SkippedSkills = append(result.SkippedSkills, name)
		if !opts.Quiet {
			ui.StepDone(name, "skipped (its files are committed)")
		}
		return true
	}
	sources := map[string]string{}
	declined := false // the answer to the last audit question
	refused := false  // the user declined some skill
	fail := func(name string, err error) {
		if declined {
			handled[name], refused = true, true
		}
		declined = false
		// Git repeats the URL in its errors, with any token it holds.
		_, redact := RedactRepoURL(sources[name])
		if text := redact.Replace(err.Error()); text != err.Error() {
			err = errors.New(text)
		}
		if !opts.Quiet {
			ui.StepFail(name, err.Error())
		}
		result.FailedSkills = append(result.FailedSkills, name)
		result.Failures = append(result.Failures, SkillFailure{Name: name, Err: err})
	}

	skip := func(skill SkillEntryDTO, quiet bool) {
		name := skill.FullName()
		result.Skipped++
		result.SkippedSkills = append(result.SkippedSkills, name)
		if skill.Tracked {
			result.SkippedRepos++
		}
		if !quiet && !opts.Quiet {
			ui.StepDone(name, "skipped (already exists)")
		}
	}
	// A folder without a record that is not this skill stays as it is.
	failEntry := func(e configSkillEntry, err error) {
		switch {
		case !e.unrecorded || errors.Is(err, audit.ErrBlocked):
			fail(e.dto.FullName(), err)
		case e.pinned:
			fail(e.dto.FullName(), ErrUnrecordedFolder)
		default:
			skip(e.dto, false)
		}
	}

	for _, skill := range skills {
		group, bareName := skill.EffectiveParts()
		if strings.TrimSpace(bareName) == "" {
			continue
		}

		displayName := skill.FullName()
		at := displayName
		from, followed := opts.Moved[displayName]
		if followed {
			action := "moved from " + from
			if opts.DryRun { // still at its old path, with the store that says so
				at, action = from, "would move from "+from
			}
			result.MovedSkills = append(result.MovedSkills, displayName)
			if !opts.Quiet {
				ui.StepDone(displayName, action)
			}
		}
		skill.Source = withRecordedLogin(skill.Source, store.GetExact(at))
		sources[displayName] = skill.Source
		destPath := filepath.Join(sourcePath, filepath.FromSlash(at))
		locked := opts.Lock.CommitFor(displayName, skill.Source)

		// Skip existing skills unless replacement is requested and the lockfile
		// moved on (a teammate updated). Output format never grants that intent.
		relock, fresh, unrecorded, pinned := false, false, false, false
		// A dry run leaves the folder that would move away.
		vacated := opts.DryRun && !followed && slices.Contains(slices.Collect(maps.Values(opts.Moved)), displayName)
		// File sync may omit both .git and the local install record. Compare
		// against the staged checkout even with --force, never replace the folder.
		restoreGit := skill.Tracked && skill.Source != "" && !vacated && CanRestoreGit(destPath)
		if _, err := os.Stat(destPath); err == nil && !vacated && !restoreGit {
			entry := store.GetExact(at)
			pinned = (opts.Force || opts.Update) && locked != ""
			unrecorded = !skill.Tracked && !opts.DryRun && !opts.KeepUnrecorded && !(pinned && opts.Force) && !IsGitRepo(destPath) &&
				IsUnrecordedFolder(destPath, entry, false) && (opts.Committed == nil || !opts.Committed(at))
			if !unrecorded && (!pinned || InstalledCommit(destPath, entry) == locked) {
				skip(skill, followed)
				continue
			}
			if err := CheckGroup(sourcePath, group, opts.SourceFollow); err != nil {
				fail(displayName, err)
				continue
			}
			fresh = !unrecorded && IsUnrecordedFolder(destPath, entry, skill.Tracked)
			if fresh && !opts.Force {
				if skipCommitted(at) {
					continue
				}
				fail(displayName, ErrUnrecordedFolder)
				continue
			}
			// relockGitRepo checks a Git checkout, and tells edits from commits.
			if !fresh && !unrecorded && !opts.Force && !IsGitRepo(destPath) && entry.LocallyModified(destPath, opts.SourceFollow) {
				if skipCommitted(at) {
					continue
				}
				fail(displayName, errLocalChanges)
				continue
			}
			if opts.DryRun {
				if !fresh && IsGitRepo(destPath) {
					installed := ""
					if entry != nil {
						installed = entry.Commit
					}
					ownCommits, err := checkRelockGitRepo(destPath, locked, installed, opts)
					if err != nil {
						fail(displayName, err)
						continue
					}
					if ownCommits {
						if !opts.Quiet {
							ui.StepSkip(displayName, "has local commits, so moving to locked commit "+shortHash(locked)+" may be refused; --force replaces them")
						}
						continue
					}
				}
				if !opts.Quiet {
					action := "would move to locked commit "
					if fresh {
						action = "would replace this folder with locked commit "
					}
					ui.StepDone(displayName, action+shortHash(locked))
				}
				continue
			}
			if !fresh && IsGitRepo(destPath) {
				installed := ""
				if entry != nil {
					installed = entry.Commit
				}
				if err := relockGitRepo(destPath, locked, installed, opts); err != nil {
					fail(displayName, err)
					continue
				}
				if !opts.Quiet {
					ui.StepDone(displayName, "moved to locked commit "+shortHash(locked))
				}
				result.InstalledSkills = append(result.InstalledSkills, displayName)
				result.Installed++
				continue
			}
			relock = !fresh && !unrecorded
		} else if to := movedCopyOf(store, sourcePath, skill, opts.SourceFollow, locked); to != "" {
			// Reconcile moves the record to the copy; installing would duplicate it.
			result.Skipped++
			result.SkippedSkills = append(result.SkippedSkills, displayName)
			result.MovedSkills = append(result.MovedSkills, displayName)
			if !opts.Quiet {
				ui.StepDone(displayName, "moved to "+to+", record follows")
			}
			continue
		}

		e := configSkillEntry{dto: skill, relock: relock, restoreGit: restoreGit, fresh: fresh, unrecorded: unrecorded, pinned: pinned}
		if err := CheckGroup(sourcePath, group, opts.SourceFollow); err != nil {
			failEntry(e, err)
			continue
		}
		source, err := ParseSourceWithOptions(skill.Source, parseOpts)
		if err != nil {
			failEntry(e, fmt.Errorf("invalid source: %w", err))
			continue
		}
		if !skill.Tracked {
			if err := recordedSkillName(bareName, source.Name); err != nil {
				failEntry(e, fmt.Errorf("invalid name: %w", err))
				continue
			}
		}
		source.Name = bareName
		source.ApplyRecordedBranch(skill.Branch)
		source.Commit = locked
		source.Locked = locked != ""

		if skill.Tracked {
			tracked = append(tracked, e)
		} else {
			e.source = source
			plain = append(plain, e)
		}
	}

	groups, singles := groupConfigSkillsByRepo(plain)

	// ── Phase 1: tracked repos (unchanged — each does its own clone+discover) ──
	for _, e := range tracked {
		skill := e.dto
		groupDir, bareName := skill.EffectiveParts()
		displayName := skill.FullName()

		source, err := ParseSourceWithOptions(skill.Source, parseOpts)
		if err != nil {
			fail(displayName, fmt.Errorf("invalid source: %w", err))
			continue
		}
		source.Name = bareName
		source.Branch = skill.Branch
		source.Commit = opts.Lock.CommitFor(displayName, skill.Source)

		if err := CheckGroup(sourcePath, groupDir, opts.SourceFollow); err != nil {
			fail(displayName, err)
			continue
		}
		trackOpts := e.optsFor(opts)
		trackOpts.restoreGit = e.restoreGit
		installed := installTrackedFromConfig(source, sourcePath, displayName, groupDir, trackOpts)
		if installed.err != nil {
			fail(displayName, installed.err)
			continue
		}
		if opts.DryRun {
			if !opts.Quiet {
				ui.StepDone(displayName, installed.action)
			}
			continue
		}
		result.InstalledSkills = append(result.InstalledSkills, installed.skills...)
		result.Installed++
		result.InstalledRepos++
		if e.restoreGit {
			result.RestoredRepos++
		}
		result.InstalledRepoSkills += installed.skillCount
	}

	start := len(result.InstalledSkills)
	postInstall := func() {
		if names := result.InstalledSkills[start:]; len(names) > 0 {
			if err := ctx.PostInstallSkills(names); err != nil {
				ui.Warning("post-install hook failed: %v", err)
			}
			start = len(result.InstalledSkills)
		}
	}
	batch := NewMetadataBatch(sourcePath, MetadataBatchOptions{
		CatchSignals: opts.StopBatch == nil && !opts.DryRun, // a server sets it
		Stop:         opts.StopBatch,
		OnFlush:      postInstall,
	})
	defer func() { _ = batch.Close() }()
	if confirm := opts.AuditConfirm; confirm != nil {
		opts.AuditConfirm = func(gate *AuditGateResult) (bool, error) {
			ok, err := confirm(gate)
			declined = !ok && err == nil && !gate.Unanswered
			return ok, err
		}
	}
	opts = batch.InstallOptions(opts)

	// ── Phase 2: grouped plain skills (clone once per repo) ──
	for _, group := range groups {
		if batch.Halted() {
			break
		}
		discovery, cloneErr := discoverConfigGroup(group, opts.OnProgress)

		if cloneErr != nil {
			// Clone failed — mark all skills in group as failed.
			for _, e := range group.skills {
				failEntry(e, fmt.Errorf("clone failed: %w", cloneErr))
			}
			continue
		}
		batch.setDiscovery(discovery)

		var fallback []configSkillEntry
		for _, e := range group.skills {
			if batch.Halted() {
				break
			}
			groupDir, _ := e.dto.EffectiveParts()
			displayName := e.dto.FullName()
			destPath := filepath.Join(sourcePath, filepath.FromSlash(displayName))

			skill, found := matchDiscoveredSkillBySubdir(discovery, e.source.Subdir)
			if !found {
				// Can't match — fall back to Phase 3 individual install.
				fallback = append(fallback, e)
				continue
			}

			if err := CheckGroup(sourcePath, groupDir, opts.SourceFollow); err != nil {
				failEntry(e, err)
				continue
			}
			if groupDir != "" {
				if err := sourcefs.EnsureDirIn(sourcePath, groupDir, opts.DryRun, opts.SourceFollow); err != nil {
					failEntry(e, fmt.Errorf("failed to create group directory: %w", err))
					continue
				}
			}

			skillOpts := e.optsFor(opts)
			skillOpts.noBaseline = true
			_, err := InstallFromDiscovery(discovery, skill, destPath, skillOpts)
			if err != nil {
				failEntry(e, err)
				continue
			}

			if opts.DryRun {
				if !opts.Quiet {
					ui.StepDone(displayName, "would install (grouped)")
				}
				continue
			}

			if !opts.Quiet {
				ui.StepDone(displayName, "installed")
			}
			result.InstalledSkills = append(result.InstalledSkills, displayName)
			result.Installed++
			_ = batch.FlushIfFull()
		}

		batch.setDiscovery(nil) // saves: the next clone can take long, and a signal may end it
		CleanupDiscovery(discovery)
		singles = append(singles, fallback...)
	}

	// ── Phase 3: singles ──
	for _, e := range singles {
		groupDir, _ := e.dto.EffectiveParts()
		displayName := e.dto.FullName()
		destPath := filepath.Join(sourcePath, filepath.FromSlash(displayName))

		if e.source.Type != SourceTypeLocalPath {
			_ = batch.Flush()
		}
		if batch.Halted() {
			break
		}
		err := installPlainFromConfig(e.source, sourcePath, destPath, displayName, groupDir, e.optsFor(opts))
		if err != nil {
			failEntry(e, err)
			continue
		}
		if opts.DryRun {
			continue // StepDone already called inside installPlainFromConfig
		}
		result.InstalledSkills = append(result.InstalledSkills, displayName)
		result.Installed++
		_ = batch.FlushIfFull()
	}

	_ = batch.Close()
	postInstall() // what a failed save left out
	if batch.stop.saveErr != nil {
		return result, batch.Err()
	}
	stopped := batch.stop.halted

	if !opts.DryRun { // the user may have declined some
		if err := markNotInstalled(sourcePath, handled); err != nil {
			return result, err
		}
	}

	// ── Phase 4: Reconcile config after installs and moves ──
	// After an interrupt, leave it to the run that finishes. A declined skill goes
	// from the records even when nothing was installed.
	changed := result.Installed > 0 || len(result.MovedSkills) > 0 || refused && ctx.Mode() == "global"
	if changed && !opts.DryRun && !stopped {
		if err := ctx.Reconcile(); err != nil {
			return result, err
		}
	}

	if stopped {
		return result, batch.Err()
	}
	return result, nil
}

// movedCopyOf returns the source-relative path the recorded skill was moved
// to (see MetadataStore.MovedEntryKey), or "" unless exactly one copy matches.
// The record must still install what skill declares, and a copy at another
// commit than locked does not count, so the lockfile's pin is kept.
func movedCopyOf(store *MetadataStore, sourcePath string, skill SkillEntryDTO, follow *sourcewalk.Follow, locked string) string {
	displayName := skill.FullName()
	entry := store.GetByPath(displayName)
	if entry == nil || len(entry.FileHashes) == 0 || !entry.MatchesDeclaration(skill) {
		return ""
	}
	var found []string
	walkFailed := false // an unreadable directory may hide a copy
	// The walk reports paths under the resolved root, as in reconcile.
	root := utils.ResolveSymlink(sourcePath)
	_ = sourcewalk.WalkDir(root, sourcewalk.Options{Follow: follow}, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			walkFailed = true
			return nil
		}
		if !d.IsDir() || p == root {
			return nil
		}
		if utils.IsHidden(d.Name()) {
			return filepath.SkipDir
		}
		rel, relErr := filepath.Rel(root, p)
		if relErr != nil {
			return nil
		}
		// Reconcile does not look inside an installed skill or tracked checkout,
		// so a copy there could not take the record.
		if e := store.GetByPath(rel); IsTrackedCheckout(p) || e != nil && e != entry && e.Source != "" {
			return filepath.SkipDir
		}
		if d.Name() == path.Base(displayName) {
			key, hashErr := store.MovedEntryKey(root, rel, p, follow)
			if hashErr != nil {
				walkFailed = true
			}
			if key != "" && store.Entries[key] == entry {
				found = append(found, filepath.ToSlash(rel))
				return filepath.SkipDir
			}
		}
		return nil
	})
	// An unreadable source link may hide another copy.
	if len(found) != 1 || walkFailed || follow.Incomplete() || locked != "" && InstalledCommit(filepath.Join(root, filepath.FromSlash(found[0])), entry) != locked {
		return ""
	}
	return found[0]
}

// trackedInstallOutcome captures the result of a single tracked-repo install
// within the config loop.
type trackedInstallOutcome struct {
	err        error    // why the install failed; the caller reports it
	action     string   // only meaningful on dry-run
	skills     []string // skills names to record
	skillCount int      // skills discovered in the repo
}

// installTrackedFromConfig installs a single tracked repo from config and
// returns a summary used by the caller loop.
func installTrackedFromConfig(
	source *Source,
	sourcePath string,
	displayName string,
	groupDir string,
	opts InstallOptions,
) trackedInstallOutcome {
	trackOpts := opts
	trackOpts.Name = source.Name // keep the name recorded in config
	if groupDir != "" {
		trackOpts.Into = groupDir
	}

	trackedResult, err := InstallTrackedRepo(source, sourcePath, trackOpts)
	if err != nil {
		return trackedInstallOutcome{err: err}
	}

	if opts.DryRun {
		return trackedInstallOutcome{action: trackedResult.Action}
	}

	if !opts.Quiet {
		ui.StepDone(displayName, fmt.Sprintf("installed (tracked, %d skills)", trackedResult.SkillCount))
	}

	skills := trackedResult.Skills
	if len(skills) == 0 {
		skills = []string{displayName}
	}
	return trackedInstallOutcome{skills: skills, skillCount: trackedResult.SkillCount}
}

// recordedSkillName accepts an interior dot only when replaying the name the
// source itself supplied. Check all other characters, length and prefix just
// as for an explicit name; never rewrite the actual destination.
func recordedSkillName(name, sourceName string) error {
	// Newer Windows versions allow extensions on device names. Check the
	// stem separately so the recorded name also works on older versions.
	stem, _, dotted := strings.Cut(name, ".")
	if name == sourceName && dotted && !strings.HasSuffix(name, ".") &&
		!strings.Contains(name, "..") && filepath.IsLocal(stem) && filepath.IsLocal(name) {
		return validate.SkillName(strings.ReplaceAll(name, ".", "-"))
	}
	return validate.SkillName(name)
}

// installPlainFromConfig installs a single non-tracked skill from config.
// It returns why the install failed; the caller reports it.
func installPlainFromConfig(
	source *Source,
	sourcePath string,
	destPath string,
	displayName string,
	groupDir string,
	opts InstallOptions,
) error {
	if err := CheckGroup(sourcePath, groupDir, opts.SourceFollow); err != nil {
		return err
	}
	if groupDir != "" {
		if err := sourcefs.EnsureDirIn(sourcePath, groupDir, opts.DryRun, opts.SourceFollow); err != nil {
			return fmt.Errorf("failed to create group directory: %w", err)
		}
	}

	result, err := Install(source, destPath, opts)
	if err != nil {
		return err
	}

	if opts.DryRun {
		if !opts.Quiet {
			ui.StepDone(displayName, result.Action)
		}
		return nil
	}

	if !opts.Quiet {
		ui.StepDone(displayName, "installed")
	}
	return nil
}
