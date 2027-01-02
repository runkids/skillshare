package sync

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofrs/flock"

	"skillshare/internal/backup"
	"skillshare/internal/config"
	"skillshare/internal/sourcewalk"
	"skillshare/internal/utils"
)

// ErrSymlinkConflict marks a symlink-mode target whose link points somewhere
// other than the source. Force replaces the link.
var ErrSymlinkConflict = errors.New("conflict")

// ErrLocalEdits marks a switch to symlink mode that stopped to keep the
// target's own edits. Force discards them.
var ErrLocalEdits = errors.New("local edits would be lost")

// SkillTarget is one target a skill sync visits.
type SkillTarget struct {
	Name   string
	Target config.TargetConfig
	Mode   string // resolved skills mode: merge, copy, or anything else for symlink
	// BackupErr is why the folder has no snapshot from before this sync. A
	// forced sync then changes nothing in it.
	BackupErr error
}

// CopyPreviews holds successful previews for compatible targets that share
// a folder. Use one per sequential run, never across concurrent workers.
type CopyPreviews map[string]SkillTargetResult

// SkillRunOptions holds what differs between skill sync callers.
type SkillRunOptions struct {
	Source         string // skills source directory
	ProjectRoot    string // "" in global mode
	IgnorePatterns []string
	DryRun         bool
	Force          bool
	CopyPreviews   CopyPreviews
	// CheckBackup mirrors whether the caller backs up skills on apply.
	CheckBackup bool
	// SourceIncomplete means a followed source link could not be read, so
	// skills are missing from the list without being removed. Nothing is
	// pruned; linking and copying still run.
	SourceIncomplete bool
	// OnProgress reports copy-mode progress; nil reports nothing.
	OnProgress func(current, total int, skill string)
}

// SkillTargetResult is the outcome of a skill sync for one target.
type SkillTargetResult struct {
	Name    string
	Mode    string
	Linked  []string // merge: linked; copy: copied
	Updated []string
	Skipped []string
	// KeptLocal are the skipped entries that are a user's folder, or a link
	// skillshare did not create, on a skill's name.
	KeptLocal []string
	Pruned    []string // nil when no prune ran or it returned nothing
	// LocalDirs are user folders a merge prune kept.
	LocalDirs  []string
	DirCreated string
	// SymlinkStatus is the target path's status before a symlink-mode sync.
	SymlinkStatus TargetStatus
	Warnings      []string // skills left out for a link that cannot be followed, an exclude that removes every included skill, prune failure, the prune's own warnings, then the kept user folders
	// UnmatchedIncludes are the include patterns that select no skill;
	// UnmatchedWarnings renders them for the CLI.
	UnmatchedIncludes []UnmatchedInclude
	Err               error // the target failed to sync; nothing else is set
	// linkWarnings are the warnings about skills left out for a link, without
	// the target name, so a preview reused for a shared folder can repeat them.
	linkWarnings []string
}

// addLinkWarnings reports the skills a copy left out for a link, and what the
// prune kept because of them.
func (res *SkillTargetResult) addLinkWarnings(warnings ...string) {
	res.linkWarnings = append(res.linkWarnings, warnings...)
	for _, w := range warnings {
		res.Warnings = append(res.Warnings, res.Name+": "+w)
	}
}

// Keep the manifest read, copies and orphan cleanup in one transaction across
// processes. A source link is replaced, so key that case by its own location.
// Where the lock cannot be created, as in a sandbox that only allows writes
// below the project, the sync goes on and the returned warning says so.
func lockCopyTarget(path, source string) (unlock func(), warning string, err error) {
	dir := filepath.Join(config.StateDir(), "sync")
	if !filepath.IsAbs(dir) {
		return func() {}, copyNotLocked(errors.New("the state directory is not an absolute path")), nil
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return func() {}, copyNotLocked(err), nil
	}
	path = filepath.Clean(ResolveTargetRoot(path, source))
	key := filepath.Join(sourcewalk.Canonical(filepath.Dir(path)), filepath.Base(path))
	lock := flock.New(filepath.Join(dir, fmt.Sprintf("%x.lock", sha256.Sum256([]byte(skillPathKey(key))))))
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	ok, err := lock.TryLockContext(ctx, 50*time.Millisecond)
	if !ok || err != nil {
		_ = lock.Close()
		if err != nil && ctx.Err() == nil {
			return func() {}, copyNotLocked(err), nil
		}
		return nil, "", fmt.Errorf("lock copy target %s: %w", path, ctx.Err())
	}
	return func() { _ = lock.Close() }, "", nil
}

func copyNotLocked(err error) string {
	return fmt.Sprintf("this copy is not protected from another sync that runs at the same time: %v", err)
}

// SyncSkillTarget links, copies, or symlinks skills into one target, then
// prunes orphans left by earlier syncs. It prints nothing and writes no oplog.
func SyncSkillTarget(t SkillTarget, skills []DiscoveredSkill, opts SkillRunOptions) SkillTargetResult {
	res := SkillTargetResult{Name: t.Name, Mode: t.Mode}
	sc := t.Target.SkillsConfig()
	if opts.DryRun && opts.Force && opts.CheckBackup && sc.IsEnabled() && t.BackupErr == nil {
		t.BackupErr = backup.CheckReadable(ResolveTargetRoot(sc.Path, opts.Source))
	}
	if opts.Force && t.BackupErr != nil {
		res.Err = errNoBackup(t.BackupErr)
		return res
	}
	if sc.IsEnabled() {
		if res.Err = checkSourceApart(sc.Path, opts.Source, t.Mode != "merge" && t.Mode != "copy"); res.Err != nil {
			return res
		}
	}

	if t.Mode == "copy" && sc.IsEnabled() && !opts.DryRun {
		unlock, warning, err := lockCopyTarget(sc.Path, opts.Source)
		if err != nil {
			res.Err = err
			return res
		}
		defer unlock()
		if warning != "" {
			res.Warnings = append(res.Warnings, res.Name+": "+warning)
		}
	}

	for _, skill := range skills {
		if skill.Disabled {
			continue
		}
		if warning := targetRestrictionWarning(skill.Targets); warning != "" {
			res.Warnings = append(res.Warnings, skill.RelPath+"/SKILL.md: "+warning)
		}
	}

	// A second copy sees the first writer's manifest. Force deliberately
	// rewrites even up-to-date copies, so it still runs for every target.
	if opts.DryRun && !opts.Force && sc.IsEnabled() && t.Mode == "copy" && len(sc.SharedTargets) > 1 && opts.CopyPreviews != nil {
		folder := sourcewalk.Canonical(sc.Path)
		if ClassifyTargetRoot(sc.Path, opts.Source) == TargetRootSourceLink {
			// Each source link is replaced by its own real directory.
			path := filepath.Clean(sc.Path)
			folder = filepath.Join(sourcewalk.Canonical(filepath.Dir(path)), filepath.Base(path))
		}
		if first, ok := opts.CopyPreviews[folder]; ok {
			res.Skipped = append(res.Skipped, first.Skipped...)
			res.Skipped = append(res.Skipped, first.Linked...)
			res.Skipped = append(res.Skipped, first.Updated...)
			res.KeptLocal = first.KeptLocal
			res.UnmatchedIncludes = first.UnmatchedIncludes
			res.addLinkWarnings(first.linkWarnings...)
			if !opts.SourceIncomplete {
				res.warnExcludedAll(sc, skills)
			}
			if len(res.KeptLocal) > 0 {
				res.Warnings = append(res.Warnings, fmt.Sprintf("%s: %s", t.Name, keptLocalWarning(res.KeptLocal)))
			}
			return res
		}
		defer func() {
			if res.Err == nil {
				opts.CopyPreviews[folder] = res
			}
		}()
	}

	// Conversion replaces the source link with an empty directory. Looking
	// through it during preview would classify and prune the source itself.
	if opts.DryRun && (t.Mode == "copy" || t.Mode == "merge") &&
		ClassifyTargetRoot(sc.Path, opts.Source) == TargetRootSourceLink {
		fmt.Fprintf(DiagOutput, "[dry-run] Would convert from symlink mode to %s mode: %s\n", t.Mode, sc.Path)
		resolution, err := ResolveTargetSkillsForTarget(t.Name, sc, skills)
		if err != nil {
			res.Err = err
			return res
		}
		printResolutionSummary(resolution)
		var links []string
		for i, resolved := range resolution.Skills {
			dest := filepath.Join(sc.Path, resolved.TargetName)
			if t.Mode == "copy" {
				if opts.OnProgress != nil {
					opts.OnProgress(i+1, len(resolution.Skills), resolved.TargetName)
				}
				// Copying reads the source, so a skill it cannot read fails here too.
				_, err := DirChecksumWithIgnore(resolved.Skill.SourcePath, opts.IgnorePatterns)
				if IsLinkError(err) {
					links = append(links, linkWarning(resolved.TargetName, err))
					continue
				}
				if err != nil {
					res.Err = fmt.Errorf("failed to checksum source skill %s: %w", resolved.TargetName, err)
					return res
				}
				fmt.Fprintf(DiagOutput, "[dry-run] Would copy: %s -> %s\n", resolved.Skill.SourcePath, dest)
			} else {
				fmt.Fprintf(DiagOutput, "[dry-run] Would create link: %s -> %s\n", dest, resolved.Skill.SourcePath)
			}
			res.Linked = append(res.Linked, resolved.TargetName)
		}
		res.addLinkWarnings(links...)
		if !opts.SourceIncomplete {
			res.UnmatchedIncludes = resolution.UnmatchedIncludes
			res.warnExcludedAll(sc, skills)
		}
		return res
	}

	switch t.Mode {
	case "merge":
		result, err := SyncTargetMergeWithSkillsOptions(t.Name, t.Target, skills, opts.Source, opts.DryRun, opts.Force, opts.ProjectRoot, MergeOptions{IgnorePatterns: opts.IgnorePatterns})
		if err != nil {
			res.Err = err
			return res
		}
		res.Linked, res.Updated, res.Skipped, res.DirCreated = result.Linked, result.Updated, result.Skipped, result.DirCreated
		res.KeptLocal = result.Skipped // merge skips only entries skillshare did not create
		// A partial source may hold what the filter names, so only a full one reports unmatched patterns.
		if opts.SourceIncomplete {
			break
		}
		res.UnmatchedIncludes = result.UnmatchedIncludes
		res.warnExcludedAll(sc, skills)
		prune, err := PruneOrphanLinksWithSkills(PruneOptions{
			SharedTargets: sc.SharedTargets,
			Agent:         sc.Agent,
			ProjectScope:  sc.ProjectScope,
			TargetPath:    sc.Path, SourcePath: opts.Source, Skills: skills,
			Include: sc.Include, Exclude: sc.Exclude, TargetNaming: sc.TargetNaming, TargetName: t.Name,
			DryRun: opts.DryRun, Force: opts.Force,
		})
		res.addPrune(prune, err)
		if prune != nil {
			res.LocalDirs = prune.LocalDirs
		}

	case "copy":
		result, err := SyncTargetCopyWithSkillsOptions(t.Name, t.Target, skills, opts.Source, opts.DryRun, opts.Force, opts.OnProgress, CopyOptions{IgnorePatterns: opts.IgnorePatterns})
		if err != nil {
			res.Err = err
			return res
		}
		res.Linked, res.Updated, res.Skipped, res.DirCreated = result.Copied, result.Updated, result.Skipped, result.DirCreated
		res.KeptLocal = result.KeptLocal
		res.addLinkWarnings(result.Warnings...)
		// A partial source may hold what the filter names, so only a full one reports unmatched patterns.
		if opts.SourceIncomplete {
			break
		}
		res.UnmatchedIncludes = result.UnmatchedIncludes
		res.warnExcludedAll(sc, skills)
		// A skill left out may have been moved or renamed, so an orphan may be its
		// only copy, even when an entry it replaced already has its new name.
		hold := len(result.Warnings) > 0
		prune, err := pruneOrphanCopiesWithConfig(t.Name, sc, skills, opts.Source, true, hold, opts.Force, opts.DryRun)
		res.addPrune(prune, err)
		if prune != nil && len(prune.Held) > 0 {
			res.addLinkWarnings("not pruned, may be the old copy of a skill left out for its link: " + strings.Join(prune.Held, ", "))
		}

	default:
		res.SymlinkStatus = CheckStatus(sc.Path, opts.Source)
		// A symlink pointing elsewhere is replaced only with force.
		if res.SymlinkStatus == StatusConflict {
			if goesThrough(opts.Source, sc.Path) {
				res.Err = sameFolderError(sc.Path, opts.Source)
				return res
			}
			if !opts.Force {
				link, err := utils.ResolveLinkTarget(sc.Path)
				if err != nil {
					link = "(unable to resolve target)"
				}
				res.Err = fmt.Errorf("%w - symlink points to %s (use --force to override)", ErrSymlinkConflict, link)
				return res
			}
			if !opts.DryRun {
				os.Remove(sc.Path)
			}
		}
		res.Err = SyncTarget(t.Target, opts)
	}
	if len(res.KeptLocal) > 0 {
		res.Warnings = append(res.Warnings, fmt.Sprintf("%s: %s", res.Name, keptLocalWarning(res.KeptLocal)))
	}
	if warning := variantRemovalWarning(t.Name, sc, skills, res.Pruned, opts.DryRun); warning != "" {
		res.Warnings = append(res.Warnings, warning)
	}
	return res
}

// SourceLinkWarnings returns one warning per first-level source link the walk
// did not follow. With pruneSkipped, a warning for an unavailable link also
// says that target entries were kept.
func SourceLinkWarnings(walk sourcewalk.Options, pruneSkipped bool) []string {
	var warnings []string
	for _, s := range walk.Follow.Skipped() {
		w := s.String()
		if pruneSkipped && s.Unavailable {
			w += "; kept existing target entries, nothing pruned this run"
		}
		warnings = append(warnings, w)
	}
	return warnings
}

// UnmatchedWarnings renders the unmatched include patterns, one line each, named by target.
func (res SkillTargetResult) UnmatchedWarnings() []string {
	warnings := make([]string, 0, len(res.UnmatchedIncludes))
	for _, u := range res.UnmatchedIncludes {
		warnings = append(warnings, fmt.Sprintf("%s: %s", res.Name, u.Warning()))
	}
	return warnings
}

// warnExcludedAll reports a target whose exclude removes every skill its
// include selects. Callers skip it for a partial source, which may hold an
// included skill the exclude does not name.
func (res *SkillTargetResult) warnExcludedAll(sc config.ResourceTargetConfig, skills []DiscoveredSkill) {
	if skillsExcludeEveryInclude(skills, sc.Include, sc.Exclude) {
		res.Warnings = append(res.Warnings, fmt.Sprintf("%s: %s", res.Name, skillsExcludedWarning))
	}
}

// addPrune records a prune's removals and reports its failure and warnings.
func (res *SkillTargetResult) addPrune(prune *PruneResult, err error) {
	if err != nil {
		res.Warnings = append(res.Warnings, fmt.Sprintf("%s: prune failed: %v", res.Name, err))
	}
	if prune != nil {
		res.Pruned = prune.Removed
		res.Warnings = append(res.Warnings, prune.Warnings...)
	}
}
